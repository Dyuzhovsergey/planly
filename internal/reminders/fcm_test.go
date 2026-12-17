package reminders

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFCMSendsDataAndReusesAuthorization(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var tokenRequests, sends int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			tokenRequests++
			if err := r.ParseForm(); err != nil || len(strings.Split(r.Form.Get("assertion"), ".")) != 3 {
				t.Errorf("missing OAuth assertion: %v", err)
			}
			_, _ = w.Write([]byte(`{"access_token":"fake-token","expires_in":3600}`))
			return
		}
		sends++
		if r.Header.Get("Authorization") != "Bearer fake-token" {
			t.Error("missing access token")
		}
		var payload struct {
			Message struct {
				Token   string
				Data    map[string]string
				Android map[string]string
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil ||
			payload.Message.Token != "test-device" || payload.Message.Data["key"] != "delivery" ||
			payload.Message.Data["owner"] != "owner" || payload.Message.Android["ttl"] == "" {
			t.Errorf("unexpected payload: %+v, %v", payload, err)
		}
		if sends == 2 {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"details":[{"errorCode":"UNREGISTERED"}]}}`))
		}
	}))
	defer s.Close()
	sender := FCM{client: s.Client(), tokenURL: s.URL + "/token", sendURL: s.URL + "/send", key: key, email: "local@example.test"}
	device := Device{Token: "test-device", Owner: "owner"}
	notice := Notice{Key: "delivery", ExpiresAt: time.Now().Add(time.Minute)}
	if err := sender.Send(context.Background(), device, notice); err != nil {
		t.Fatal(err)
	}
	if err := sender.Send(context.Background(), device, notice); !errors.Is(err, ErrUnregistered) {
		t.Fatalf("unregistered error = %v", err)
	}
	if tokenRequests != 1 || sends != 2 {
		t.Fatalf("authorization calls = %d, sends = %d", tokenRequests, sends)
	}
}
