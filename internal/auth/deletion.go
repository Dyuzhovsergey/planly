package auth

import (
	"context"
	"errors"
	"time"
)

// DeletionGracePeriod is an elapsed duration, independent of DST or the device's zone.
const DeletionGracePeriod = 30 * 24 * time.Hour

var ErrEmailUnverified = errors.New("verified email required")

// DeletionPending is only returned after successful password verification.
type DeletionPending struct{ Deadline time.Time }

func (e *DeletionPending) Error() string { return "account scheduled for deletion" }

// StartDeletion checks the password again even when the caller has a valid session.
func (s *Service) StartDeletion(ctx context.Context, identity SessionIdentity, password, ip string) (Challenge, error) {
	user, err := s.repository.FindUserByUsername(ctx, identity.User.Username)
	if errors.Is(err, ErrNotFound) {
		return Challenge{}, ErrUnauthenticated
	}
	if err != nil {
		return Challenge{}, err
	}
	if user.ID != identity.User.ID || user.DeleteAt != nil || len(identity.TokenHash) == 0 {
		return Challenge{}, ErrUnauthenticated
	}
	if !user.EmailVerified {
		return Challenge{}, ErrEmailUnverified
	}
	valid, err := s.passwords.Verify(password, user.PasswordHash)
	if err != nil {
		return Challenge{}, err
	}
	if !valid {
		return Challenge{}, ErrInvalidCredentials
	}
	return s.startAccountCode(ctx, AccountCode{Purpose: DeletionCode, OwnerID: user.ID, Email: user.Email, SessionHash: identity.TokenHash}, ip)
}

// ConfirmDeletion binds the proof to both the account and the requesting session.
func (s *Service) ConfirmDeletion(ctx context.Context, identity SessionIdentity, token, code string) (time.Time, error) {
	if identity.User.ID == "" || len(identity.TokenHash) == 0 {
		return time.Time{}, ErrUnauthenticated
	}
	if len(token) != 43 || !sixDigits.MatchString(code) {
		return time.Time{}, ErrCodeInvalid
	}
	now := s.now().UTC().Truncate(time.Microsecond)
	p := AccountCode{Purpose: DeletionCode, OwnerID: identity.User.ID, SessionHash: identity.TokenHash,
		TokenHash: hashToken(token), MAC: codeMAC(token, string(DeletionCode)+":"+code)}
	if err := s.repository.ConsumeAccountCode(ctx, p, nil, now); err != nil {
		return time.Time{}, err
	}
	return now.Add(DeletionGracePeriod), nil
}
