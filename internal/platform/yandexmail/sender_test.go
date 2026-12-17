package yandexmail

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http/httptest"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/auth"
)

func TestSender(t *testing.T) {
	for _, address := range []string{"bad", "name@example.com", "a@yandex.ru\r\nBcc: other@yandex.ru"} {
		if _, err := New(address, "test"); err == nil {
			t.Error("accepted invalid sender")
		}
	}
	sender, err := New("planly-test@yandex.ru", "test-only")
	if err != nil {
		t.Fatal(err)
	}
	if err = sender.SendCode(context.Background(), "a@example.com\r\nBcc: b@example.com", "012345", auth.RegistrationCode); err == nil {
		t.Fatal("header injection accepted")
	}
	// Reuse the standard library's local test certificate, with certificate validation enabled.
	server := httptest.NewTLSServer(nil)
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	l, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: server.TLS.Certificates, MinVersion: tls.VersionTLS12})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	sender.endpoint = l.Addr().String()
	sender.host = "127.0.0.1"
	sender.roots.RootCAs = roots
	for purpose, subject := range map[auth.CodePurpose]string{
		auth.DeletionCode:     "подтверждение удаления аккаунта",
		auth.RegistrationCode: "подтверждение регистрации",
		auth.ResetCode:        "сброс пароля",
		auth.EmailCode:        "подтверждение почты",
	} {
		done := make(chan error, 1)
		go func() { done <- acceptMail(l, subject) }()
		if err = sender.SendCode(context.Background(), "person@example.com", "012345", purpose); err != nil {
			t.Fatal(err)
		}
		if err = <-done; err != nil {
			t.Fatal(err)
		}
	}
}

func acceptMail(l net.Listener, expected string) error {
	c, err := l.Accept()
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	r := textproto.NewReader(bufio.NewReader(c))
	fmt.Fprint(c, "220 localhost ready\r\n")
	for _, step := range []struct{ prefix, reply string }{
		{"EHLO ", "250-localhost\r\n250 AUTH PLAIN"},
		{"AUTH PLAIN ", "235 OK"},
		{"MAIL FROM:<planly-test@yandex.ru>", "250 OK"},
		{"RCPT TO:<person@example.com>", "250 OK"},
		{"DATA", "354 send data"},
	} {
		line, err := r.ReadLine()
		if err != nil || !strings.HasPrefix(line, step.prefix) {
			return fmt.Errorf("expected %s: %v", step.prefix, err)
		}
		fmt.Fprint(c, step.reply+"\r\n")
	}
	msg, err := mail.ReadMessage(r.DotReader())
	if err != nil {
		return err
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil || subject != "Planly — "+expected {
		return fmt.Errorf("incorrect mail subject for %s", expected)
	}
	body, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, msg.Body))
	if err != nil || !strings.Contains(string(body), expected) || !strings.Contains(string(body), "012345") || !strings.Contains(string(body), "10 минут") || strings.Contains(string(body), "test-only") {
		return fmt.Errorf("invalid email body: %v", err)
	}
	fmt.Fprint(c, "250 accepted\r\n")
	if line, err := r.ReadLine(); err != nil || line != "QUIT" {
		return fmt.Errorf("expected QUIT: %v", err)
	}
	_, err = fmt.Fprint(c, "221 bye\r\n")
	return err
}
