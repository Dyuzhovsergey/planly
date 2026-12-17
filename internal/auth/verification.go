package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"
)

// Registration errors are intentionally independent of the SMTP provider.
var (
	ErrMailUnavailable  = errors.New("verification mail unavailable")
	ErrSendLimited      = errors.New("registration send limit reached")
	ErrCodeInvalid      = errors.New("incorrect verification code")
	ErrCodeExpired      = errors.New("expired or exhausted verification code")
	ErrRegistrationGone = errors.New("registration no longer available")
)

const (
	codeLifetime         = 10 * time.Minute
	resendInterval       = time.Minute
	registrationLifetime = 30 * time.Minute
	codeAttempts         = 5
)

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

// CodeSender delivers a purpose-specific code to a validated address.
type CodeSender interface {
	SendCode(context.Context, string, string, CodePurpose) error
}

// Challenge is returned only to the client that requested a code.
type Challenge struct {
	Token       string `json:"token"`
	ResendAfter int    `json:"resendAfter"`
	ExpiresIn   int    `json:"expiresIn"`
}

// PendingRegistration contains no plaintext credentials.
type PendingRegistration struct {
	CreateUserParams
	TokenHash, CodeMAC   []byte
	Attempts             int
	ExpiresAt, DiscardAt time.Time
}

// RegistrationStore persists throttling across restarts and consumes a code atomically.
type RegistrationStore interface {
	ReserveSend(context.Context, string, string, []byte, time.Time, time.Duration) error
	SavePending(context.Context, PendingRegistration) error
	FindPending(context.Context, []byte, time.Time) (CreateUserParams, error)
	CompleteRegistration(context.Context, []byte, []byte, Session) (User, error)
}

// StartRegistration validates and rate-limits before performing a costly password hash.
func (s *Service) StartRegistration(ctx context.Context, input RegisterInput, ip string) (Challenge, error) {
	p := CreateUserParams{Username: normalizeUsername(input.Username), Email: normalizeEmail(input.Email), TimeZone: strings.TrimSpace(input.TimeZone)}
	if err := validateRegistration(p.Username, p.Email, input.Password, p.TimeZone); err != nil {
		return Challenge{}, err
	}
	return s.sendChallenge(ctx, p, input.Password, ip)
}

// ResendRegistration uses the original pending details and rotates the token and code.
func (s *Service) ResendRegistration(ctx context.Context, token, ip string) (Challenge, error) {
	if len(token) != 43 {
		return Challenge{}, ErrRegistrationGone
	}
	p, err := s.repository.FindPending(ctx, hashToken(token), s.now())
	if err != nil {
		return Challenge{}, err
	}
	return s.sendChallenge(ctx, p, "", ip)
}

func (s *Service) sendChallenge(ctx context.Context, p CreateUserParams, password, ip string) (Challenge, error) {
	if s.mail == nil {
		return Challenge{}, ErrMailUnavailable
	}
	if err := s.repository.ReserveSend(ctx, p.Username, p.Email, hashToken(ip), s.now(), resendInterval); err != nil {
		return Challenge{}, err
	}
	if p.PasswordHash == "" {
		hash, err := s.passwords.Hash(password)
		if err != nil {
			return Challenge{}, err
		}
		p.PasswordHash = hash
	}
	token, digest, code, err := s.newCode()
	if err != nil {
		return Challenge{}, err
	}
	if err := s.mail.SendCode(ctx, p.Email, code, RegistrationCode); err != nil {
		return Challenge{}, ErrMailUnavailable
	}
	now := s.now()
	pending := PendingRegistration{CreateUserParams: p, TokenHash: digest, CodeMAC: codeMAC(token, code), Attempts: codeAttempts, ExpiresAt: now.Add(codeLifetime), DiscardAt: now.Add(registrationLifetime)}
	if err := s.repository.SavePending(ctx, pending); err != nil {
		return Challenge{}, err
	}
	return Challenge{Token: token, ResendAfter: int(resendInterval.Seconds()), ExpiresIn: int(codeLifetime.Seconds())}, nil
}

func (s *Service) newCode() (string, []byte, string, error) {
	token, digest, err := newToken(s.random)
	if err != nil {
		return "", nil, "", err
	}
	n, err := rand.Int(s.random, big.NewInt(1000000))
	if err != nil {
		return "", nil, "", err
	}
	return token, digest, fmt.Sprintf("%06d", n.Int64()), nil
}

// The 256-bit key lives only on the client. A database dump alone cannot test six-digit guesses.
func codeMAC(token, code string) []byte {
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte("planly.registration.v1:" + code))
	return mac.Sum(nil)
}

// VerifyRegistration opens the first session only if the matching code is consumed.
func (s *Service) VerifyRegistration(ctx context.Context, token, code string) (AuthResult, error) {
	if len(token) != 43 || !sixDigits.MatchString(code) {
		return AuthResult{}, ErrCodeInvalid
	}
	session, sessionToken, csrf, err := s.createSession("")
	if err != nil {
		return AuthResult{}, err
	}
	user, err := s.repository.CompleteRegistration(ctx, hashToken(token), codeMAC(token, code), session)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{User: user, SessionToken: sessionToken, CSRFToken: csrf, SessionExpiresAt: session.ExpiresAt}, nil
}
