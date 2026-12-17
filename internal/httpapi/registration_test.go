package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Dyuzhovsergey/planly/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

type testInbox chan string

func (i testInbox) SendCode(_ context.Context, _ string, code string, _ auth.CodePurpose) error {
	i <- code
	return nil
}
func (i testInbox) verifyBody(t *testing.T, body []byte) string {
	t.Helper()
	var c auth.Challenge
	if err := json.Unmarshal(body, &c); err != nil || c.Token == "" || c.ResendAfter != 60 || c.ExpiresIn != 600 {
		t.Fatal("missing challenge")
	}
	select {
	case code := <-i:
		return fmt.Sprintf(`{"token":%q,"code":%q}`, c.Token, code)
	default:
		t.Fatal("no verification mail delivered")
		return ""
	}
}

func TestRegistrationGuards(t *testing.T) {
	router := newTestAuthRouter(&fakeAuthService{}, false)
	for _, path := range []string{"", "/start", "/verify", "/resend"} {
		req := httptest.NewRequest("POST", "/api/v1/auth/register"+path, strings.NewReader("{}"))
		req.Header.Set("Origin", "https://untrusted.example")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code < 400 || len(w.Result().Cookies()) != 0 {
			t.Errorf("%s accepted", path)
		}
	}
	req := httptest.NewRequest("POST", "/api/v1/auth/register/start", nil)
	req.RemoteAddr = "192.0.2.1:8888"
	req.Header.Set("X-Forwarded-For", "192.0.2.2, 192.0.2.3, 192.0.2.4")
	if (&authHandler{}).registrationIP(req) != "192.0.2.1" || (&authHandler{behindCaddy: true}).registrationIP(req) != "192.0.2.3" {
		t.Error("wrong proxy trust")
	}
}

func cleanupRegistrationSends(t *testing.T, pool *pgxpool.Pool, names []string) {
	t.Helper()
	for _, name := range names {
		if _, err := pool.Exec(context.Background(), "DELETE FROM registration_sends WHERE email_hash=sha256(convert_to($1,'UTF8'))", name+"@example.com"); err != nil {
			t.Error(err)
		}
	}
}
