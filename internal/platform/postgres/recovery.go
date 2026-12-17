package postgres

import (
	"context"
	"crypto/hmac"
	"errors"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/auth"
	"github.com/jackc/pgx/v5"
)

// SaveAccountCode rotates the previous code only for eligible addresses.
func (r *AuthRepository) SaveAccountCode(ctx context.Context, p auth.AccountCode) (bool, error) {
	result, err := r.pool.Exec(ctx, `INSERT INTO account_codes(user_id,purpose,email,token_hash,code_mac,attempts_left,expires_at,session_hash)
 SELECT id,$1,email,$2,$3,$4,$5,$8 FROM users WHERE email=$6 AND
 (($1='reset' AND email_verified_at IS NOT NULL) OR
 ($1='email' AND id=NULLIF($7,'')::uuid AND email_verified_at IS NULL AND delete_at IS NULL) OR
 ($1='delete' AND id=NULLIF($7,'')::uuid AND email_verified_at IS NOT NULL AND delete_at IS NULL
 AND EXISTS (SELECT 1 FROM sessions WHERE token_hash=$8 AND user_id=users.id AND expires_at>now())))
 ON CONFLICT(user_id,purpose) DO UPDATE SET session_hash=excluded.session_hash,email=excluded.email,token_hash=excluded.token_hash,
 code_mac=excluded.code_mac,attempts_left=excluded.attempts_left,expires_at=excluded.expires_at`,
		p.Purpose, p.TokenHash, p.MAC, p.Attempts, p.ExpiresAt, p.Email, p.OwnerID, p.SessionHash)
	return result.RowsAffected() == 1, err
}

// ConsumeAccountCode serializes guesses and turns a correct code into exactly one action.
func (r *AuthRepository) ConsumeAccountCode(ctx context.Context, p auth.AccountCode, grant []byte, now time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var mac []byte
	var attempts int
	var owner, email string
	err = tx.QueryRow(ctx, `SELECT user_id,email,code_mac,attempts_left FROM account_codes
 WHERE token_hash=$1 AND purpose=$2 AND code_mac IS NOT NULL AND expires_at>$3 AND attempts_left>0
 AND ($2='reset' OR user_id=NULLIF($4,'')::uuid) AND session_hash IS NOT DISTINCT FROM $5 FOR UPDATE`, p.TokenHash, p.Purpose, now, p.OwnerID, p.SessionHash).Scan(&owner, &email, &mac, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ErrCodeExpired
	}
	if err != nil {
		return err
	}
	if !hmac.Equal(mac, p.MAC) {
		if _, err = tx.Exec(ctx, "UPDATE account_codes SET attempts_left=attempts_left-1 WHERE token_hash=$1", p.TokenHash); err != nil {
			return err
		}
		if err = tx.Commit(ctx); err != nil {
			return err
		}
		if attempts == 1 {
			return auth.ErrCodeExpired
		}
		return auth.ErrCodeInvalid
	}
	if p.Purpose == auth.DeletionCode {
		err = scheduleDeletion(ctx, tx, owner, email, p.SessionHash, now)
	} else if p.Purpose == auth.ResetCode {
		// Rotate the token. The grant inherits the original ten-minute deadline.
		_, err = tx.Exec(ctx, "UPDATE account_codes SET token_hash=$2,code_mac=NULL WHERE token_hash=$1", p.TokenHash, grant)
	} else {
		result, e := tx.Exec(ctx, "UPDATE users SET email_verified_at=$3,updated_at=$3 WHERE id=$1 AND email=$2 AND email_verified_at IS NULL", owner, email, now)
		if e != nil {
			return e
		}
		if result.RowsAffected() != 1 {
			return auth.ErrCodeExpired
		}
		_, err = tx.Exec(ctx, "DELETE FROM account_codes WHERE token_hash=$1", p.TokenHash)
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

const activeGrant = "purpose='reset' AND token_hash=$1 AND code_mac IS NULL AND expires_at>$2"

// CheckResetGrant cheaply rejects unauthenticated hashing requests.
func (r *AuthRepository) CheckResetGrant(ctx context.Context, digest []byte, now time.Time) error {
	var ok bool
	err := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM account_codes WHERE "+activeGrant+")", digest, now).Scan(&ok)
	if err == nil && !ok {
		return auth.ErrCodeExpired
	}
	return err
}

// ReplacePassword consumes the grant and revokes all sessions in one transaction.
func (r *AuthRepository) ReplacePassword(ctx context.Context, digest []byte, hash string, now time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var owner, email string
	err = tx.QueryRow(ctx, "DELETE FROM account_codes WHERE "+activeGrant+" RETURNING user_id,email", digest, now).Scan(&owner, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ErrCodeExpired
	}
	if err != nil {
		return err
	}
	result, err := tx.Exec(ctx, `UPDATE users SET password_hash=$3,updated_at=$4
 WHERE id=$1 AND email=$2 AND email_verified_at IS NOT NULL`, owner, email, hash, now)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return auth.ErrCodeExpired
	}
	if _, err = tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", owner); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
