package httpapi

import (
	"context"
	"net/http"
	"strings"
	"unicode"
)

type PushRegistrations interface {
	Register(context.Context, []byte, string) error
	Unregister(context.Context, []byte) error
}

type pushHandler struct{ registrations PushRegistrations }

func (h pushHandler) device(w http.ResponseWriter, r *http.Request) {
	identity, _ := sessionIdentityFromContext(r.Context())
	var err error
	if r.Method == http.MethodPut {
		var body struct {
			Token string `json:"token"`
		}
		if decodeJSON(w, r, &body) != nil || len(body.Token) < 1 || len(body.Token) > 2048 ||
			strings.ContainsFunc(body.Token, func(c rune) bool { return unicode.IsSpace(c) || unicode.IsControl(c) }) {
			writeProblem(w, http.StatusBadRequest, "invalid_request")
			return
		}
		err = h.registrations.Register(r.Context(), identity.TokenHash, body.Token)
	} else {
		err = h.registrations.Unregister(r.Context(), identity.TokenHash)
	}
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
