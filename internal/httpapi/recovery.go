package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/auth"
)

// AccountCodeService separates anonymous recovery from signed-in verification.
type AccountCodeService interface {
	StartDeletion(context.Context, auth.SessionIdentity, string, string) (auth.Challenge, error)
	ConfirmDeletion(context.Context, auth.SessionIdentity, string, string) (time.Time, error)
	StartReset(context.Context, string, string) (auth.Challenge, error)
	VerifyReset(context.Context, string, string) (string, error)
	FinishReset(context.Context, string, string) error
	StartEmailVerification(context.Context, auth.User, string) (auth.Challenge, error)
	VerifyEmail(context.Context, string, string, string) error
}

type accountProof struct {
	Token string `json:"token"`
	Code  string `json:"code"`
}

func (h *authHandler) accountCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	read := func(body any) bool {
		if decodeJSON(w, r, body) != nil {
			writeProblem(w, 400, "invalid_request")
			return false
		}
		return true
	}
	ctx := r.Context()
	var challenge auth.Challenge
	var err error
	switch r.URL.Path {
	case "/api/v1/auth/password-reset/start":
		var body struct {
			Email string `json:"email"`
		}
		if !read(&body) {
			return
		}
		challenge, err = h.service.StartReset(ctx, body.Email, h.registrationIP(r))
	case "/api/v1/auth/password-reset/verify":
		var body accountProof
		if !read(&body) {
			return
		}
		var grant string
		grant, err = h.service.VerifyReset(ctx, body.Token, body.Code)
		if err == nil {
			writeJSON(w, http.StatusOK, map[string]string{"grant": grant})
			return
		}
	case "/api/v1/auth/password-reset/finish":
		var body struct {
			Grant    string `json:"grant"`
			Password string `json:"password"`
		}
		if !read(&body) {
			return
		}
		err = h.service.FinishReset(ctx, body.Grant, body.Password)
		if err == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	case "/api/v1/me/deletion/start", "/api/v1/me/deletion/confirm":
		identity, ok := sessionIdentityFromContext(ctx)
		if !ok {
			h.writeAuthError(w, auth.ErrUnauthenticated)
			return
		}
		if r.URL.Path == "/api/v1/me/deletion/start" {
			var body struct {
				Password string `json:"password"`
			}
			if !read(&body) {
				return
			}
			challenge, err = h.service.StartDeletion(ctx, identity, body.Password, h.registrationIP(r))
			if errors.Is(err, auth.ErrInvalidCredentials) {
				writeProblem(w, http.StatusUnprocessableEntity, "incorrect_password")
				return
			}
		} else {
			var body accountProof
			if !read(&body) {
				return
			}
			var deadline time.Time
			deadline, err = h.service.ConfirmDeletion(ctx, identity, body.Token, body.Code)
			if err == nil {
				h.clearSessionCookie(w)
				writeJSON(w, http.StatusOK, map[string]time.Time{"deleteAt": deadline})
				return
			}
		}
	case "/api/v1/me/email-verification/start", "/api/v1/me/email-verification/verify":
		identity, ok := sessionIdentityFromContext(ctx)
		if !ok {
			h.writeAuthError(w, auth.ErrUnauthenticated)
			return
		}
		if r.URL.Path == "/api/v1/me/email-verification/start" {
			if !read(&struct{}{}) {
				return
			}
			challenge, err = h.service.StartEmailVerification(ctx, identity.User, h.registrationIP(r))
		} else {
			var body accountProof
			if !read(&body) {
				return
			}
			err = h.service.VerifyEmail(ctx, identity.User.ID, body.Token, body.Code)
			if err == nil {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, challenge)
}
