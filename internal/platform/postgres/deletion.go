package postgres

import (
	"context"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/auth"
	"github.com/jackc/pgx/v5"
)

// The challenge row is locked by ConsumeAccountCode. Removing sessions also
// removes their push devices and outstanding deletion proofs.
func scheduleDeletion(ctx context.Context, tx pgx.Tx, owner, email string, session []byte, now time.Time) error {
	result, err := tx.Exec(ctx, `UPDATE users SET delete_at=$2,updated_at=$3
 WHERE id=$1 AND email=$4 AND email_verified_at IS NOT NULL AND delete_at IS NULL
 AND EXISTS (SELECT 1 FROM sessions WHERE user_id=$1 AND token_hash=$5 AND expires_at>clock_timestamp())`,
		owner, now.Add(auth.DeletionGracePeriod), now, email, session)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return auth.ErrCodeExpired
	}
	for _, query := range []string{
		"DELETE FROM oauth_authorization_requests WHERE user_id=$1",
		"DELETE FROM oauth_grants WHERE user_id=$1",
		"DELETE FROM account_codes WHERE user_id=$1",
		"DELETE FROM sessions WHERE user_id=$1",
	} {
		if _, err = tx.Exec(ctx, query, owner); err != nil {
			return err
		}
	}
	return nil
}

// RestoreSession cancels only the deletion the user actually saw and creates
// a fresh session in the same statement. Previous grants stay revoked.
func (r *AuthRepository) RestoreSession(ctx context.Context, s auth.Session, expectedHash string, deadline time.Time) error {
	result, err := r.pool.Exec(ctx, `WITH restored AS (
 UPDATE users SET delete_at=NULL, updated_at=$4
 WHERE id=$2 AND password_hash=$6 AND delete_at=$7 AND delete_at>clock_timestamp()
 RETURNING id)
 INSERT INTO sessions(token_hash,user_id,csrf_token_hash,created_at,expires_at)
 SELECT $1,id,$3,$4,$5 FROM restored`, s.TokenHash, s.UserID, s.CSRFTokenHash, s.CreatedAt, s.ExpiresAt, expectedHash, deadline)
	if err == nil && result.RowsAffected() == 0 {
		return auth.ErrInvalidCredentials
	}
	return err
}

// PurgeDeletedAccounts uses the database clock and existing owner foreign keys.
func (r *AuthRepository) PurgeDeletedAccounts(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, "DELETE FROM users WHERE delete_at <= now()")
	return err
}
