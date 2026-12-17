package auth

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// CodePurpose keeps signup, recovery and signed-in verification independent.
type CodePurpose string

const (
	RegistrationCode CodePurpose = "registration"
	ResetCode        CodePurpose = "reset"
	EmailCode        CodePurpose = "email"
	DeletionCode     CodePurpose = "delete"
)

// AccountCode binds a challenge to the original address and intended operation.
type AccountCode struct {
	Purpose                     CodePurpose
	Email, OwnerID              string
	TokenHash, MAC, SessionHash []byte
	Attempts                    int
	ExpiresAt                   time.Time
}

// AccountCodeStore consumes codes and password grants under a database lock.
type AccountCodeStore interface {
	RestoreSession(context.Context, Session, string, time.Time) error
	ReserveAccountSend(context.Context, CodePurpose, string, []byte, time.Time, time.Duration) error
	SaveAccountCode(context.Context, AccountCode) (bool, error)
	ConsumeAccountCode(context.Context, AccountCode, []byte, time.Time) error
	CheckResetGrant(context.Context, []byte, time.Time) error
	ReplacePassword(context.Context, []byte, string, time.Time) error
}

// StartReset returns the same challenge shape for unknown and unverified addresses.
func (s *Service) StartReset(ctx context.Context, email, ip string) (Challenge, error) {
	email = normalizeEmail(email)
	if !validEmail(email) {
		return Challenge{}, &ValidationError{Fields: map[string][]string{"email": {"must be a valid email address"}}}
	}
	return s.startAccountCode(ctx, AccountCode{Purpose: ResetCode, Email: email}, ip)
}

// StartEmailVerification only accepts the trusted identity from the current session.
func (s *Service) StartEmailVerification(ctx context.Context, user User, ip string) (Challenge, error) {
	if user.ID == "" || user.EmailVerified {
		return Challenge{}, ErrCodeExpired
	}
	return s.startAccountCode(ctx, AccountCode{Purpose: EmailCode, Email: user.Email, OwnerID: user.ID}, ip)
}

func (s *Service) startAccountCode(ctx context.Context, p AccountCode, ip string) (Challenge, error) {
	if s.mail == nil {
		return Challenge{}, ErrMailUnavailable
	}
	if err := s.repository.ReserveAccountSend(ctx, p.Purpose, p.Email, hashToken(ip), s.now(), resendInterval); err != nil {
		return Challenge{}, err
	}
	token, digest, code, err := s.newCode()
	if err != nil {
		return Challenge{}, err
	}
	p.TokenHash = digest
	p.MAC = codeMAC(token, string(p.Purpose)+":"+code)
	p.Attempts = codeAttempts
	p.ExpiresAt = s.now().Add(codeLifetime)
	saved, err := s.repository.SaveAccountCode(ctx, p)
	if err != nil {
		return Challenge{}, err
	}
	if p.Purpose != ResetCode {
		if !saved {
			return Challenge{}, ErrCodeExpired
		}
		if err := s.mail.SendCode(ctx, p.Email, code, p.Purpose); err != nil {
			return Challenge{}, ErrMailUnavailable
		}
	} else if saved {
		// Never expose SMTP latency or delivery failures on the anonymous endpoint.
		// Sends are bounded by the shared per-IP, address and mailbox quotas.
		go func() {
			delivery, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if err := s.mail.SendCode(delivery, p.Email, code, p.Purpose); err != nil {
				slog.Warn("password reset email delivery failed")
			}
		}()
	}
	return Challenge{Token: token, ResendAfter: int(resendInterval.Seconds()), ExpiresIn: int(codeLifetime.Seconds())}, nil
}

// VerifyReset exchanges the code for a one-time grant, never a login session.
func (s *Service) VerifyReset(ctx context.Context, token, code string) (string, error) {
	grant, digest, err := newToken(s.random)
	if err != nil {
		return "", err
	}
	if err = s.consumeCode(ctx, ResetCode, "", token, code, digest); err != nil {
		// Missing (including decoy), exhausted and expired challenges look alike.
		if errors.Is(err, ErrCodeExpired) {
			return "", ErrCodeInvalid
		}
		return "", err
	}
	return grant, nil
}

// VerifyEmail marks only the signed-in owner's existing address as verified.
func (s *Service) VerifyEmail(ctx context.Context, owner, token, code string) error {
	if owner == "" {
		return ErrUnauthenticated
	}
	return s.consumeCode(ctx, EmailCode, owner, token, code, nil)
}

func (s *Service) consumeCode(ctx context.Context, purpose CodePurpose, owner, token, code string, grant []byte) error {
	if len(token) != 43 || !sixDigits.MatchString(code) {
		return ErrCodeInvalid
	}
	p := AccountCode{Purpose: purpose, OwnerID: owner, TokenHash: hashToken(token), MAC: codeMAC(token, string(purpose)+":"+code)}
	return s.repository.ConsumeAccountCode(ctx, p, grant, s.now())
}

// FinishReset checks the grant before expensive hashing and again inside the transaction.
func (s *Service) FinishReset(ctx context.Context, grant, password string) error {
	if !validPassword(password) {
		return &ValidationError{Fields: map[string][]string{"password": {"must contain between 8 and 128 characters"}}}
	}
	if len(grant) != 43 {
		return ErrCodeExpired
	}
	digest := hashToken(grant)
	if err := s.repository.CheckResetGrant(ctx, digest, s.now()); err != nil {
		return err
	}
	hash, err := s.passwords.Hash(password)
	if err != nil {
		return err
	}
	return s.repository.ReplacePassword(ctx, digest, hash, s.now())
}
