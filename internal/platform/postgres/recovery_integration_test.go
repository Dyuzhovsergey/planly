package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/auth"
)

type recoveryInbox chan string

func (i recoveryInbox) SendCode(_ context.Context, _ string, code string, purpose auth.CodePurpose) error {
	i <- string(purpose) + ":" + code
	return nil
}
func (i recoveryInbox) receive(t *testing.T, purpose auth.CodePurpose) string {
	t.Helper()
	select {
	case message := <-i:
		code, ok := strings.CutPrefix(message, string(purpose)+":")
		if !ok || len(code) != 6 {
			t.Fatal("unexpected mail purpose or length")
		}
		return code
	case <-time.After(2 * time.Second):
		t.Fatal("missing mail")
		return ""
	}
}

func TestAccountRecovery(t *testing.T) {
	url := os.Getenv("PLANLY_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("test database required")
	}
	ctx := context.Background()
	pool, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	r := NewAuthRepository(pool)
	inbox := make(recoveryInbox, 10)
	s, err := auth.NewServiceWithMail(r, inbox)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("recover%d", time.Now().UnixNano())
	email := name + "@example.com"
	exec := func(query string, args ...any) {
		t.Helper()
		if _, e := pool.Exec(ctx, query, args...); e != nil {
			t.Fatal(e)
		}
	}
	defer exec("DELETE FROM users WHERE email=$1", email)
	defer exec("DELETE FROM registration_sends WHERE email_hash IN (sha256(convert_to('email:'||$1,'UTF8')),sha256(convert_to('reset:'||$1,'UTF8')))", email)
	delay := func() {
		exec("UPDATE registration_sends SET sent_at=now()-interval '61 seconds' WHERE email_hash=sha256(convert_to('reset:'||$1,'UTF8'))", email)
	}
	start := func() auth.Challenge {
		t.Helper()
		c, e := s.StartReset(ctx, strings.ToUpper(email), name)
		if e != nil || len(c.Token) != 43 || c.ExpiresIn != 600 || c.ResendAfter != 60 {
			t.Fatalf("challenge: %v", e)
		}
		return c
	}
	unknown := start()
	if _, err = s.VerifyReset(ctx, unknown.Token, "000000"); !errors.Is(err, auth.ErrCodeInvalid) {
		t.Fatal(err)
	}
	delay()
	var signup registrationInbox
	reg, _ := auth.NewServiceWithMail(r, &signup)
	result, err := signup.register(ctx, reg, auth.RegisterInput{Username: name, Email: email, Password: "old-password", TimeZone: "UTC"})
	if err != nil || !result.User.EmailVerified {
		t.Fatalf("signup: %v", err)
	}
	defer exec("DELETE FROM registration_sends WHERE email_hash=sha256(convert_to($1,'UTF8'))", email)
	exec("UPDATE users SET email_verified_at=NULL WHERE email=$1", email)
	old, err := s.Authenticate(ctx, result.SessionToken)
	if err != nil || old.User.EmailVerified {
		t.Fatal("legacy user must retain access")
	}
	unverified := start()
	if _, err = s.VerifyReset(ctx, unverified.Token, "000000"); !errors.Is(err, auth.ErrCodeInvalid) {
		t.Fatal(err)
	}
	c, err := s.StartEmailVerification(ctx, old.User, name)
	if err != nil {
		t.Fatal(err)
	}
	code := inbox.receive(t, auth.EmailCode)
	if _, err = s.VerifyReset(ctx, c.Token, code); !errors.Is(err, auth.ErrCodeInvalid) {
		t.Fatal("accepted profile code for reset")
	}
	if err = s.VerifyEmail(ctx, "00000000-0000-0000-0000-000000000001", c.Token, code); !errors.Is(err, auth.ErrCodeExpired) {
		t.Fatal("wrong owner")
	}
	if err = s.VerifyEmail(ctx, old.User.ID, c.Token, code); err != nil {
		t.Fatal(err)
	}
	if err = s.VerifyEmail(ctx, old.User.ID, c.Token, code); !errors.Is(err, auth.ErrCodeExpired) {
		t.Fatal("replayed profile code")
	}
	second, err := s.Login(ctx, auth.LoginInput{Username: name, Password: "old-password"})
	if err != nil || !second.User.EmailVerified {
		t.Fatal("verified flag missing")
	}
	delay()
	c = start()
	code = inbox.receive(t, auth.ResetCode)
	if _, err = s.StartReset(ctx, email, name); !errors.Is(err, auth.ErrSendLimited) {
		t.Fatal("cooldown ignored")
	}
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for range 5 {
		if _, err = s.VerifyReset(ctx, c.Token, wrong); !errors.Is(err, auth.ErrCodeInvalid) {
			t.Fatal(err)
		}
	}
	if _, err = s.VerifyReset(ctx, c.Token, code); !errors.Is(err, auth.ErrCodeInvalid) {
		t.Fatal("attempt limit ignored")
	}
	delay()
	c = start()
	code = inbox.receive(t, auth.ResetCode)
	exec("UPDATE account_codes SET expires_at=now() WHERE email=$1", email)
	if _, err = s.VerifyReset(ctx, c.Token, code); !errors.Is(err, auth.ErrCodeInvalid) {
		t.Fatal("expired code accepted")
	}
	delay()
	c = start()
	code = inbox.receive(t, auth.ResetCode)
	if err = s.FinishReset(ctx, c.Token, "new-password"); !errors.Is(err, auth.ErrCodeExpired) {
		t.Fatal("challenge is not a grant")
	}
	grant, err := s.VerifyReset(ctx, c.Token, code)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.VerifyReset(ctx, c.Token, code); !errors.Is(err, auth.ErrCodeInvalid) {
		t.Fatal("code replay")
	}
	var validation *auth.ValidationError
	if err = s.FinishReset(ctx, grant, "short"); !errors.As(err, &validation) {
		t.Fatal("password policy missing")
	}
	user, err := r.FindUserByUsername(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- s.FinishReset(ctx, grant, "new-password") }()
	}
	a, b := <-results, <-results
	if !((a == nil && errors.Is(b, auth.ErrCodeExpired)) || (b == nil && errors.Is(a, auth.ErrCodeExpired))) {
		t.Fatalf("double submit %v %v", a, b)
	}
	for _, token := range []string{result.SessionToken, second.SessionToken} {
		if _, err = s.Authenticate(ctx, token); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Fatal("session survived reset")
		}
	}
	if err = r.CreateSession(ctx, auth.Session{UserID: user.ID}, user.PasswordHash); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatal("stale login accepted", err)
	}
	if _, err = s.Login(ctx, auth.LoginInput{Username: name, Password: "old-password"}); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatal("old password accepted")
	}
	if _, err = s.Login(ctx, auth.LoginInput{Username: name, Password: "new-password"}); err != nil {
		t.Fatal(err)
	}
	if len(inbox) != 0 {
		t.Fatal("sent mail to an ineligible address")
	}
}
