package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/auth"
)

type recoveryService struct {
	fakeAuthService
	owner auth.User
}

func (s *recoveryService) StartEmailVerification(_ context.Context, user auth.User, _ string) (auth.Challenge, error) {
	s.owner = user
	return auth.Challenge{Token: "profile"}, nil
}
func (s *recoveryService) StartReset(_ context.Context, _ string, _ string) (auth.Challenge, error) {
	return auth.Challenge{Token: "reset"}, nil
}

func TestRecoveryRoutes(t *testing.T) {
	s := &recoveryService{}
	s.identity = auth.SessionIdentity{User: testAuthResult().User, CSRFToken: "csrf"}
	router := newTestAuthRouter(s, false)
	request := func(path, body, origin, csrf string, cookie bool, want int) {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/v1/"+path, strings.NewReader(body))
		if cookie {
			req.AddCookie(&http.Cookie{Name: localSessionCookie, Value: "session"})
		}
		req.Header.Set("Origin", origin)
		req.Header.Set("X-CSRF-Token", csrf)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != want || len(w.Result().Cookies()) != 0 {
			t.Errorf("%s returned %d, want %d without cookies", path, w.Code, want)
		}
		if want == 202 && w.Header().Get("Cache-Control") != "no-store" {
			t.Error("challenge must not be cached")
		}
	}
	for _, path := range []string{"auth/password-reset/start", "auth/password-reset/verify", "auth/password-reset/finish", "me/email-verification/start", "me/email-verification/verify", "me/deletion/start", "me/deletion/confirm"} {
		request(path, "{}", "https://wrong.example", "csrf", true, 403)
		request(path, `{"userId":"someone-else"}`, testOrigin, "csrf", true, 400)
		if strings.HasPrefix(path, "me/") {
			request(path, "{}", testOrigin, "csrf", false, 401)
			request(path, "{}", testOrigin, "", true, 403)
		}
	}
	request("me/email-verification/start", `{"email":"other@example.com"}`, testOrigin, "csrf", true, 400)
	request("me/email-verification/start", "{}", testOrigin, "csrf", true, 202)
	if s.owner != s.identity.User {
		t.Fatal("untrusted owner")
	}
	request("auth/password-reset/start", `{"email":"user@example.com"}`, testOrigin, "", false, 202)
}

func (s *recoveryService) StartDeletion(_ context.Context, i auth.SessionIdentity, password, _ string) (auth.Challenge, error) {
	if i.User.ID != s.identity.User.ID || password != "test-password" {
		return auth.Challenge{}, auth.ErrInvalidCredentials
	}
	return auth.Challenge{Token: "delete"}, nil
}
func (s *recoveryService) ConfirmDeletion(_ context.Context, i auth.SessionIdentity, token, code string) (time.Time, error) {
	if i.User.ID != s.identity.User.ID || token != "delete" || code != "001234" {
		return time.Time{}, auth.ErrCodeInvalid
	}
	return time.Unix(1800000000, 123456000).UTC(), nil
}

func TestDeletionHTTP(t *testing.T) {
	s := &recoveryService{}
	s.identity = auth.SessionIdentity{User: testAuthResult().User, CSRFToken: "csrf"}
	router := newTestAuthRouter(s, false)
	post := func(path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/v1/"+path, strings.NewReader(body))
		req.Header.Set("Origin", testOrigin)
		req.Header.Set("X-CSRF-Token", "csrf")
		req.AddCookie(&http.Cookie{Name: localSessionCookie, Value: "session"})
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		return w
	}
	post("me/deletion/start", `{"password":"wrong"}`, 422)
	post("me/deletion/start", `{"password":"test-password"}`, 202)
	w := post("me/deletion/confirm", `{"token":"delete","code":"001234"}`, 200)
	cookies := w.Result().Cookies()
	deadline := time.Unix(1800000000, 123456000).UTC()
	stamp := deadline.Format(time.RFC3339Nano)
	if len(cookies) != 1 || cookies[0].MaxAge >= 0 || !strings.Contains(w.Body.String(), stamp) {
		t.Fatal("missing deadline or session not cleared")
	}
	s.loginErr = &auth.DeletionPending{Deadline: deadline}
	w = post("auth/login", `{"username":"test","password":"test-password"}`, 409)
	if len(w.Result().Cookies()) != 0 || !strings.Contains(w.Body.String(), "account_pending_deletion") || !strings.Contains(w.Body.String(), stamp) {
		t.Fatal(w.Body.String())
	}
	s.loginErr = nil
	s.result = testAuthResult()
	post("auth/login", `{"username":"test","password":"test-password","restoreBefore":"`+stamp+`"}`, 200)
	if s.loggedIn.RestoreBefore == nil || !s.loggedIn.RestoreBefore.Equal(deadline) {
		t.Fatal("restoration deadline lost")
	}
}
