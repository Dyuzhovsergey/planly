package postgres

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/auth"
	"github.com/jackc/pgx/v5"
)

// ReserveSend checks the sliding windows atomically across API replicas. No lock is held during SMTP.
func (r *AuthRepository) ReserveSend(ctx context.Context, username, email string, ip []byte, now time.Time, cooldown time.Duration) error {
	return r.reserveMail(ctx, username, email, ip, now, cooldown, true)
}

// ReserveAccountSend shares the mailbox and IP budget, with separate cooldowns per purpose.
func (r *AuthRepository) ReserveAccountSend(ctx context.Context, purpose auth.CodePurpose, email string, ip []byte, now time.Time, cooldown time.Duration) error {
	return r.reserveMail(ctx, "", string(purpose)+":"+email, ip, now, cooldown, false)
}

func (r *AuthRepository) reserveMail(ctx context.Context, username, email string, ip []byte, now time.Time, cooldown time.Duration, signup bool) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// The entire ledger is bounded to 250 rows per day for the small personal mailbox.
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(724165017)"); err != nil {
		return err
	}
	digest := sha256.Sum256([]byte(email))
	var limited bool
	err = tx.QueryRow(ctx, `SELECT
 count(*) FILTER(WHERE email_hash=$1 AND sent_at>$3) > 0 OR
 count(*) FILTER(WHERE email_hash=$1 AND sent_at>$4) >= 5 OR
 count(*) FILTER(WHERE ip_hash=$2 AND sent_at>$4) >= 20 OR
 count(*) >= 250 FROM registration_sends WHERE sent_at>$5`,
		digest[:], ip, now.Add(-cooldown), now.Add(-time.Hour), now.Add(-24*time.Hour)).Scan(&limited)
	if err != nil {
		return err
	}
	if limited {
		return auth.ErrSendLimited
	}
	if signup {
		var takenName, takenEmail bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE username=$1), EXISTS(SELECT 1 FROM users WHERE email=$2)`, username, email).Scan(&takenName, &takenEmail)
		if err != nil {
			return err
		}
		if takenName {
			return auth.ErrUsernameTaken
		}
		if takenEmail {
			return auth.ErrEmailTaken
		}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO registration_sends(email_hash,ip_hash,sent_at) VALUES($1,$2,$3)`, digest[:], ip, now); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// SavePending replaces the previous challenge only after the new mail is accepted.
func (r *AuthRepository) SavePending(ctx context.Context, p auth.PendingRegistration) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO pending_registrations
 (email,username,password_hash,time_zone,token_hash,code_mac,attempts_left,expires_at,discard_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
 ON CONFLICT(email) DO UPDATE SET
 username=excluded.username,password_hash=excluded.password_hash,time_zone=excluded.time_zone,
 token_hash=excluded.token_hash,code_mac=excluded.code_mac,attempts_left=excluded.attempts_left,
 expires_at=excluded.expires_at,discard_at=excluded.discard_at`, p.Email, p.Username, p.PasswordHash, p.TimeZone, p.TokenHash, p.CodeMAC, p.Attempts, p.ExpiresAt, p.DiscardAt)
	return err
}

// FindPending retrieves the original form for a resend without asking for the password again.
func (r *AuthRepository) FindPending(ctx context.Context, digest []byte, now time.Time) (auth.CreateUserParams, error) {
	var p auth.CreateUserParams
	err := r.pool.QueryRow(ctx, `SELECT username,email,password_hash,time_zone FROM pending_registrations WHERE token_hash=$1 AND discard_at>$2`, digest, now).Scan(&p.Username, &p.Email, &p.PasswordHash, &p.TimeZone)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, auth.ErrRegistrationGone
	}
	return p, err
}

// CompleteRegistration serializes attempts, including simultaneous submissions of a correct code.
func (r *AuthRepository) CompleteRegistration(ctx context.Context, tokenHash, mac []byte, s auth.Session) (auth.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return auth.User{}, err
	}
	defer tx.Rollback(ctx)
	var p auth.PendingRegistration
	err = tx.QueryRow(ctx, `SELECT username,email,password_hash,time_zone,code_mac,attempts_left,expires_at
 FROM pending_registrations WHERE token_hash=$1 AND discard_at>$2 FOR UPDATE`, tokenHash, s.CreatedAt).Scan(&p.Username, &p.Email, &p.PasswordHash, &p.TimeZone, &p.CodeMAC, &p.Attempts, &p.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.User{}, auth.ErrRegistrationGone
	}
	if err != nil {
		return auth.User{}, err
	}
	if p.Attempts == 0 || !p.ExpiresAt.After(s.CreatedAt) {
		return auth.User{}, auth.ErrCodeExpired
	}
	if !hmac.Equal(mac, p.CodeMAC) {
		if _, err = tx.Exec(ctx, "UPDATE pending_registrations SET attempts_left=attempts_left-1 WHERE token_hash=$1", tokenHash); err != nil {
			return auth.User{}, err
		}
		if err = tx.Commit(ctx); err != nil {
			return auth.User{}, err
		}
		if p.Attempts == 1 {
			return auth.User{}, auth.ErrCodeExpired
		}
		return auth.User{}, auth.ErrCodeInvalid
	}
	if _, err = tx.Exec(ctx, "DELETE FROM pending_registrations WHERE token_hash=$1", tokenHash); err != nil {
		return auth.User{}, err
	}
	user, err := insertUserAndSession(ctx, tx, p.CreateUserParams, s, &s.CreatedAt)
	if err != nil {
		return auth.User{}, err
	}
	return user, tx.Commit(ctx)
}

// PurgeRegistrations removes abandoned forms even when there are no new signups.
func (r *AuthRepository) PurgeRegistrations(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `WITH expired AS (DELETE FROM pending_registrations WHERE discard_at<=now()),
 expired_codes AS (DELETE FROM account_codes WHERE expires_at<=now())
 DELETE FROM registration_sends WHERE sent_at<=now()-interval '24 hours'`)
	return err
}
