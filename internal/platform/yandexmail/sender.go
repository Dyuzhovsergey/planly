// Package yandexmail sends Planly codes via Yandex Mail over implicit TLS.
package yandexmail

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/auth"
)

// Sender connects only to Yandex with a dedicated application password.
type Sender struct {
	address, password, host, endpoint string
	roots                             *tls.Config
}

// New validates the sender before any network calls.
func New(address, password string) (*Sender, error) {
	a, err := mail.ParseAddress(address)
	if err != nil || a.Address != address || !strings.HasSuffix(address, "@yandex.ru") || password == "" {
		return nil, errors.New("configure PLANLY_YANDEX_EMAIL (@yandex.ru) and PLANLY_YANDEX_APP_PASSWORD together")
	}
	return &Sender{address: address, password: password, host: "smtp.yandex.ru", endpoint: "smtp.yandex.ru:465", roots: &tls.Config{MinVersion: tls.VersionTLS12}}, nil
}

// SendCode bounds the entire SMTP exchange, including the TLS handshake.
func (s *Sender) SendCode(ctx context.Context, to, code string, purpose auth.CodePurpose) error {
	subject := ""
	switch purpose {
	case auth.RegistrationCode:
		subject = "подтверждение регистрации"
	case auth.ResetCode:
		subject = "сброс пароля"
	case auth.DeletionCode:
		subject = "подтверждение удаления аккаунта"
	case auth.EmailCode:
		subject = "подтверждение почты"
	default:
		return errors.New("unknown code purpose")
	}
	addr, err := mail.ParseAddress(to)
	if err != nil || addr.Address != to || strings.ContainsAny(to, "\r\n") {
		return errors.New("invalid recipient")
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	dialer := tls.Dialer{Config: s.roots}
	conn, err := dialer.DialContext(ctx, "tcp", s.endpoint)
	if err != nil {
		return err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err = client.Auth(smtp.PlainAuth("", s.address, s.password, s.host)); err != nil {
		return err
	}
	if err = client.Mail(s.address); err != nil {
		return err
	}
	if err = client.Rcpt(to); err != nil {
		return err
	}
	data, err := client.Data()
	if err != nil {
		return err
	}
	body := "Planly — " + subject + "\r\nВаш код — " + code + "\r\n\r\nВведите его в течение 10 минут. Никому не сообщайте код.\r\nЕсли вы не запрашивали код, проигнорируйте это письмо."
	encoded := base64.StdEncoding.EncodeToString([]byte(body))
	_, err = fmt.Fprintf(data, "From: Planly <%s>\r\nTo: <%s>\r\nDate: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n", s.address, to, time.Now().Format(time.RFC1123Z), mime.BEncoding.Encode("UTF-8", "Planly — "+subject))
	if err != nil {
		return err
	}
	for len(encoded) > 0 {
		n := min(len(encoded), 76)
		if _, err = fmt.Fprint(data, encoded[:n], "\r\n"); err != nil {
			return err
		}
		encoded = encoded[n:]
	}
	if err = data.Close(); err != nil {
		return err
	}
	// DATA has been accepted even if the peer disconnects before QUIT.
	_ = client.Quit()
	return nil
}
