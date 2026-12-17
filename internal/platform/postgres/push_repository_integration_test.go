package postgres

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/reminders"
)

func TestPushRegistrationAndClaimIntegration(t *testing.T) {
	url := os.Getenv("PLANLY_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("PLANLY_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	label := fmt.Sprintf("push-%d", time.Now().UnixNano())
	owner := insertTaskTestUser(t, ctx, pool, label+"@example.com")
	defer pool.Exec(ctx, "DELETE FROM users WHERE id=$1", owner)
	session := sha256.Sum256([]byte(label))
	if _, err := pool.Exec(ctx, `INSERT INTO sessions(token_hash,user_id,csrf_token_hash,expires_at)
		VALUES($1,$2,$1,now()+interval '1 hour')`, session[:], owner); err != nil {
		t.Fatal(err)
	}
	store := NewPushRepository(pool)
	if err := store.Register(ctx, session[:], label); err != nil {
		t.Fatal(err)
	}
	devices, err := store.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var device reminders.Device
	for _, item := range devices {
		if item.Token == label {
			device = item
		}
	}
	if device.Owner != owner {
		t.Fatalf("registered owner = %q", device.Owner)
	}
	now := time.Now()
	notice := reminders.Notice{Key: "test-due"}
	assertClaim := func(expected bool) {
		t.Helper()
		value, err := store.Claim(ctx, device, notice, now)
		if err != nil || value != expected {
			t.Fatalf("claim = %t, %v; want %t", value, err, expected)
		}
	}
	assertClaim(true)
	assertClaim(false)
	if err := store.Complete(ctx, device, notice); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	assertClaim(false)
	if _, err := pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash=$1`, session[:]); err != nil {
		t.Fatal(err)
	}
	assertClaim(false)
}
