package reminders

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const googleTokenURL = "https://oauth2.googleapis.com/token"
const firebaseScope = "https://www.googleapis.com/auth/firebase.messaging"

// FCM sends reminders over the HTTP v1 API using short-lived credentials.
type FCM struct {
	client   *http.Client
	tokenURL string
	sendURL  string
	email    string
	key      *rsa.PrivateKey

	mu        sync.Mutex
	token     string
	expiresAt time.Time
}

// NewFCM loads the deployment's Firebase service account from a private file.
func NewFCM(path string) (*FCM, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open FCM credentials: %w", err)
	}
	defer file.Close()
	var config struct {
		Type       string `json:"type"`
		Project    string `json:"project_id"`
		Email      string `json:"client_email"`
		PrivateKey string `json:"private_key"`
	}
	if err := json.NewDecoder(io.LimitReader(file, 64<<10)).Decode(&config); err != nil {
		return nil, errors.New("invalid Firebase service account JSON")
	}
	block, _ := pem.Decode([]byte(config.PrivateKey))
	if config.Type != "service_account" || config.Email == "" || config.Project == "" || block == nil {
		return nil, errors.New("incomplete Firebase service account")
	}
	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("invalid Firebase service account key")
	}
	key, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("Firebase service account requires an RSA key")
	}
	return &FCM{
		client:   &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		tokenURL: googleTokenURL,
		sendURL:  "https://fcm.googleapis.com/v1/projects/" + url.PathEscape(config.Project) + "/messages:send",
		email:    config.Email,
		key:      key,
	}, nil
}

func (f *FCM) accessToken(ctx context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	if f.token != "" && now.Add(time.Minute).Before(f.expiresAt) {
		return f.token, nil
	}

	claims, err := json.Marshal(map[string]any{
		"iss": f.email, "aud": f.tokenURL, "scope": firebaseScope,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	})
	if err != nil {
		return "", err
	}
	encode := base64.RawURLEncoding.EncodeToString
	unsigned := encode([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + encode(claims)
	hash := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, hash[:])
	if err != nil {
		return "", err
	}
	form := url.Values{
		"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
		"assertion":  {unsigned + "." + encode(sig)},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := f.client.Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("FCM authorization returned HTTP %d", response.StatusCode)
	}
	var token struct {
		Value     string `json:"access_token"`
		ExpiresIn int    `json:"expires_in"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&token) != nil || token.Value == "" || token.ExpiresIn <= 0 {
		return "", errors.New("invalid FCM authorization response")
	}
	f.token = token.Value
	f.expiresAt = now.Add(time.Duration(token.ExpiresIn) * time.Second)
	return f.token, nil
}

func (f *FCM) Send(ctx context.Context, device Device, notice Notice) error {
	token, err := f.accessToken(ctx)
	if err != nil {
		return err
	}
	ttl := int(time.Until(notice.ExpiresAt).Seconds())
	if ttl < 1 {
		return nil
	}
	body, err := json.Marshal(map[string]any{"message": map[string]any{
		"token": device.Token,
		"data": map[string]string{
			"key": notice.Key, "owner": device.Owner, "title": notice.Title, "body": notice.Body,
			"date": notice.Date, "expiresAt": strconv.FormatInt(notice.ExpiresAt.Unix(), 10),
		},
		"android": map[string]string{"priority": "HIGH", "ttl": strconv.Itoa(ttl) + "s"},
	}})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.sendURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	response, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusOK {
		return nil
	}
	if response.StatusCode == http.StatusUnauthorized {
		f.mu.Lock()
		if f.token == token {
			f.token = ""
		}
		f.mu.Unlock()
	}
	var failure struct {
		Error struct {
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&failure) == nil {
		for _, detail := range failure.Error.Details {
			if detail.ErrorCode == "UNREGISTERED" {
				return ErrUnregistered
			}
		}
	}
	return fmt.Errorf("FCM send returned HTTP %d", response.StatusCode)
}
