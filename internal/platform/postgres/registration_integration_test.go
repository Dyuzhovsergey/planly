package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/auth"
)

type registrationInbox struct {
	code string
	fail bool
}

func (i *registrationInbox) SendCode(_ context.Context, _ string, code string, _ auth.CodePurpose) error {
	if i.fail {
		return errors.New("SMTP failure")
	}
	i.code = code
	return nil
}
func (i *registrationInbox) register(ctx context.Context, s *auth.Service, input auth.RegisterInput) (auth.AuthResult, error) {
	c, err := s.StartRegistration(ctx, input, input.Username)
	if err != nil {
		return auth.AuthResult{}, err
	}
	return s.VerifyRegistration(ctx, c.Token, i.code)
}

func TestRegistrationLifecycle(t *testing.T) {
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
	var inbox registrationInbox
	s, err := auth.NewServiceWithMail(r, &inbox)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("verify%d", time.Now().UnixNano())
	email := name + "@example.com"
	input := auth.RegisterInput{Username: name, Email: email, Password: "verification test", TimeZone: "UTC"}
	defer pool.Exec(ctx, "DELETE FROM registration_sends WHERE email_hash=sha256(convert_to($1,'UTF8'))", email)
	defer pool.Exec(ctx, "DELETE FROM users WHERE email=$1", email)
	defer pool.Exec(ctx, "DELETE FROM pending_registrations WHERE email=$1", email)
	delay := func() {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE registration_sends SET sent_at=now()-interval '61 seconds' WHERE email_hash=sha256(convert_to($1,'UTF8'))`, email); err != nil {
			t.Fatal(err)
		}
	}
	inbox.fail = true
	if _, err = s.StartRegistration(ctx, input, name); !errors.Is(err, auth.ErrMailUnavailable) {
		t.Fatalf("delivery failure: %v", err)
	}
	delay()
	inbox.fail = false
	c, err := s.StartRegistration(ctx, input, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.FindUserByUsername(ctx, name); !errors.Is(err, auth.ErrNotFound) {
		t.Fatal("unconfirmed user created")
	}
	if _, err = s.ResendRegistration(ctx, c.Token, name); !errors.Is(err, auth.ErrSendLimited) {
		t.Fatalf("cooldown: %v", err)
	}
	wrong := "000000"
	if inbox.code == wrong {
		wrong = "000001"
	}
	for i := 1; i <= 5; i++ {
		want := auth.ErrCodeInvalid
		if i == 5 {
			want = auth.ErrCodeExpired
		}
		if _, err = s.VerifyRegistration(ctx, c.Token, wrong); !errors.Is(err, want) {
			t.Fatalf("try %d: %v", i, err)
		}
	}
	if _, err = s.VerifyRegistration(ctx, c.Token, inbox.code); !errors.Is(err, auth.ErrCodeExpired) {
		t.Fatalf("attempts bypassed: %v", err)
	}
	delay()
	oldCode := inbox.code
	next, err := s.ResendRegistration(ctx, c.Token, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.VerifyRegistration(ctx, c.Token, oldCode); !errors.Is(err, auth.ErrRegistrationGone) {
		t.Fatalf("old token: %v", err)
	}
	if _, err = pool.Exec(ctx, "UPDATE pending_registrations SET expires_at=now() WHERE email=$1", email); err != nil {
		t.Fatal(err)
	}
	if _, err = s.VerifyRegistration(ctx, next.Token, inbox.code); !errors.Is(err, auth.ErrCodeExpired) {
		t.Fatalf("expiry: %v", err)
	}
	delay()
	last, err := s.ResendRegistration(ctx, next.Token, name)
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { _, e := s.VerifyRegistration(ctx, last.Token, inbox.code); results <- e }()
	}
	a, b := <-results, <-results
	if (a != nil || !errors.Is(b, auth.ErrRegistrationGone)) && (b != nil || !errors.Is(a, auth.ErrRegistrationGone)) {
		t.Fatalf("double submission: %v %v", a, b)
	}
	var count int
	if err = pool.QueryRow(ctx, "SELECT count(*) FROM users u JOIN sessions s ON s.user_id=u.id WHERE u.email=$1 AND u.email_verified_at IS NOT NULL", email).Scan(&count); err != nil || count != 1 {
		t.Fatalf("verified sessions: %d, %v", count, err)
	}
	if _, err = s.Login(ctx, auth.LoginInput{Username: name, Password: input.Password}); err != nil {
		t.Fatal(err)
	}
	// Accounts created before migration 017 have no verification timestamp.
	if _, err = pool.Exec(ctx, "UPDATE users SET email_verified_at=NULL WHERE email=$1", email); err != nil {
		t.Fatal(err)
	}
	offline, err := auth.NewService(r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = offline.Login(ctx, auth.LoginInput{Username: name, Password: input.Password}); err != nil {
		t.Fatalf("legacy login without mail: %v", err)
	}
	if _, err = offline.StartRegistration(ctx, input, name); !errors.Is(err, auth.ErrMailUnavailable) {
		t.Fatalf("unconfigured registration: %v", err)
	}

}

func TestRegistrationSendLimits(t *testing.T) {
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
	now := time.Now()
	name := fmt.Sprintf("limit%d", now.UnixNano())
	ip := []byte(name)
	defer pool.Exec(ctx, "DELETE FROM registration_sends WHERE ip_hash=$1", ip)
	for i := range 20 {
		email := fmt.Sprintf("%s%d@example.com", name, i/5)
		if err = r.ReserveSend(ctx, name, email, ip, now, time.Minute); err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		now = now.Add(61 * time.Second)
		if i == 4 && !errors.Is(r.ReserveSend(ctx, name, email, ip, now, time.Minute), auth.ErrSendLimited) {
			t.Fatal("email quota ignored")
		}
	}
	if !errors.Is(r.ReserveSend(ctx, name, name+"@example.com", ip, now, time.Minute), auth.ErrSendLimited) {
		t.Fatal("IP quota ignored")
	}
}
