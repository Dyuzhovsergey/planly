package httpapi

import (
	"net"
	"net/http"
	"strings"

	"github.com/Dyuzhovsergey/planly/internal/auth"
)

func (h *authHandler) registrationIP(r *http.Request) string {
	// The server stack is Caddy -> nginx -> API. Caddy sanitizes XFF and nginx appends its peer.
	if h.behindCaddy {
		hops := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if len(hops) >= 2 {
			if ip := net.ParseIP(strings.TrimSpace(hops[len(hops)-2])); ip != nil {
				return ip.String()
			}
		}
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

func (h *authHandler) register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	var challenge auth.Challenge
	var err error
	switch r.URL.Path {
	case "/api/v1/auth/register/start":
		var body registerRequest
		if decodeJSON(w, r, &body) != nil {
			writeProblem(w, 400, "invalid_request")
			return
		}
		challenge, err = h.service.StartRegistration(r.Context(), auth.RegisterInput{Username: body.Username, Email: body.Email, Password: body.Password, TimeZone: body.TimeZone}, h.registrationIP(r))
	case "/api/v1/auth/register/resend":
		var body struct {
			Token string `json:"token"`
		}
		if decodeJSON(w, r, &body) != nil {
			writeProblem(w, 400, "invalid_request")
			return
		}
		challenge, err = h.service.ResendRegistration(r.Context(), body.Token, h.registrationIP(r))
	case "/api/v1/auth/register/verify":
		var body struct {
			Token string `json:"token"`
			Code  string `json:"code"`
		}
		if decodeJSON(w, r, &body) != nil {
			writeProblem(w, 400, "invalid_request")
			return
		}
		result, err := h.service.VerifyRegistration(r.Context(), body.Token, body.Code)
		if err != nil {
			h.writeAuthError(w, err)
			return
		}
		h.setSessionCookie(w, result)
		writeJSON(w, http.StatusCreated, makeAuthResponse(result))
		return
	}
	if err != nil {
		h.writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, challenge)
}
