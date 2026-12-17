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

func TestAccountDeletion(t *testing.T) {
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
	repo := NewAuthRepository(pool)
	inbox := make(recoveryInbox, 4)
	s, err := auth.NewServiceWithMail(repo, inbox)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	assertCount := func(query string, arg any, want int) {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, query, arg).Scan(&n); err != nil || n != want {
			t.Fatalf("%s: count %d want %d, err %v", query, n, want, err)
		}
	}
	name := fmt.Sprintf("del%d", time.Now().UnixNano())
	email := name + "@example.com"
	login := auth.LoginInput{Username: name, Password: "example-password"}
	var signup registrationInbox
	reg, err := auth.NewServiceWithMail(repo, &signup)
	if err != nil {
		t.Fatal(err)
	}
	result, err := signup.register(ctx, reg, auth.RegisterInput{Username: name, Email: email, Password: login.Password, TimeZone: "UTC"})
	if err != nil {
		t.Fatal(err)
	}
	id := result.User.ID
	defer exec("DELETE FROM users WHERE id=$1", id)
	defer exec("DELETE FROM registration_sends WHERE email_hash IN(sha256(convert_to($1,'UTF8')),sha256(convert_to('delete:'||$1,'UTF8')))", email)
	other := name + "x"
	exec("INSERT INTO users(username,email,password_hash,time_zone) SELECT $2,$2||'@example.com',password_hash,time_zone FROM users WHERE id=$1", id, other)
	defer exec("DELETE FROM users WHERE username=$1", other)
	exec("INSERT INTO notes(user_id,title,kind) SELECT id,'Keep','text' FROM users WHERE id=$1 OR username=$2", id, other)
	exec("INSERT INTO tasks(user_id,title,scheduled_date) VALUES($1,'Keep',current_date)", id)
	identity := func(token string) auth.SessionIdentity {
		t.Helper()
		i, err := s.Authenticate(ctx, token)
		if err != nil {
			t.Fatal(err)
		}
		return i
	}
	first := identity(result.SessionToken)
	second, err := s.Login(ctx, login)
	if err != nil {
		t.Fatal(err)
	}
	another := identity(second.SessionToken)
	exec("INSERT INTO push_devices(token,session_hash) VALUES ($1,$2)", name, another.TokenHash)
	exec("INSERT INTO oauth_grants(user_id,client_id,scope,created_at,expires_at) VALUES ($1,'test','planly:voice:create',now(),now()+interval '1 day')", id)
	if _, err := s.StartDeletion(ctx, first, "wrong", name); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatal(err)
	}
	exec("UPDATE users SET email_verified_at=NULL WHERE id=$1", id)
	if _, err := s.StartDeletion(ctx, first, login.Password, name); !errors.Is(err, auth.ErrEmailUnverified) {
		t.Fatal(err)
	}
	exec("UPDATE users SET email_verified_at=now() WHERE id=$1", id)
	if len(inbox) != 0 {
		t.Fatal("unexpected code")
	}
	challenge, err := s.StartDeletion(ctx, first, login.Password, name)
	if err != nil {
		t.Fatal(err)
	}
	code := inbox.receive(t, auth.DeletionCode)
	if _, err := s.ConfirmDeletion(ctx, another, challenge.Token, code); !errors.Is(err, auth.ErrCodeExpired) {
		t.Fatal(err)
	}
	wrong := "000000"
	if wrong == code {
		wrong = "111111"
	}
	if _, err := s.ConfirmDeletion(ctx, first, challenge.Token, wrong); !errors.Is(err, auth.ErrCodeInvalid) {
		t.Fatal(err)
	}
	identity(result.SessionToken)
	before := time.Now().Truncate(time.Microsecond)
	deadline, err := s.ConfirmDeletion(ctx, first, challenge.Token, code)
	if err != nil || deadline.Before(before.Add(auth.DeletionGracePeriod)) || deadline.After(time.Now().Add(auth.DeletionGracePeriod)) {
		t.Fatalf("deadline: %v %v", deadline, err)
	}
	if _, err := s.ConfirmDeletion(ctx, first, challenge.Token, code); !errors.Is(err, auth.ErrCodeExpired) {
		t.Fatal(err)
	}
	for _, token := range []string{result.SessionToken, second.SessionToken} {
		if _, err := s.Authenticate(ctx, token); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Fatal(err)
		}
	}
	assertCount("SELECT count(*) FROM push_devices WHERE token=$1", name, 0)
	assertCount("SELECT count(*) FROM oauth_grants WHERE user_id=$1", id, 0)
	if err := repo.PurgeDeletedAccounts(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Login(ctx, auth.LoginInput{Username: name, Password: "wrong"}); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatal(err)
	}
	var pending *auth.DeletionPending
	if _, err := s.Login(ctx, login); !errors.As(err, &pending) || !pending.Deadline.Equal(deadline) {
		t.Fatal(err)
	}
	stale := deadline.Add(-time.Second)
	login.RestoreBefore = &stale
	if _, err := s.Login(ctx, login); !errors.As(err, &pending) {
		t.Fatal(err)
	}
	assertCount("SELECT count(*) FROM sessions WHERE user_id=$1", id, 0)
	login.RestoreBefore = &deadline
	restored, err := s.Login(ctx, login)
	if err != nil {
		t.Fatal(err)
	}
	restoredIdentity := identity(restored.SessionToken)
	assertCount("SELECT count(*) FROM notes WHERE user_id=$1", id, 1)
	assertCount("SELECT count(*) FROM tasks WHERE user_id=$1", id, 1)
	exec("UPDATE registration_sends SET sent_at=now()-interval '61 seconds' WHERE email_hash=sha256(convert_to('delete:'||$1,'UTF8'))", email)
	challenge, err = s.StartDeletion(ctx, restoredIdentity, login.Password, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfirmDeletion(ctx, restoredIdentity, challenge.Token, inbox.receive(t, auth.DeletionCode)); err != nil {
		t.Fatal(err)
	}
	past := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	exec("UPDATE users SET delete_at=$2 WHERE id=$1", id, past)
	login.RestoreBefore = &past
	if _, err := s.Login(ctx, login); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatal(err)
	}
	if err := repo.PurgeDeletedAccounts(ctx); err != nil {
		t.Fatal(err)
	}
	assertCount("SELECT count(*) FROM users WHERE id=$1", id, 0)
	assertCount("SELECT count(*) FROM notes WHERE user_id=$1", id, 0)
	assertCount("SELECT count(*) FROM tasks WHERE user_id=$1", id, 0)
	assertCount("SELECT count(*) FROM notes JOIN users ON user_id=users.id WHERE username=$1", other, 1)
}
