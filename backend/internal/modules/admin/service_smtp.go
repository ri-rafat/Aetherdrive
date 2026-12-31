// Admin service, SMTP test send: pure Go net/smtp + crypto/tls (zero
// external dependencies). 10s dial timeout, real handshake + send.
package admin

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/store"
)

const smtpTimeout = 10 * time.Second

// TestSMTP dials the saved SMTP configuration and sends a test mail to
// toEmail, returning a short success note or the exact actionable error.
func (s *Service) TestSMTP(ctx context.Context, actor *authctx.User, toEmail string) error {
	to := strings.TrimSpace(toEmail)
	if to == "" {
		return apierr.BadRequest("bad_request", "to_email is required")
	}
	if _, err := mail.ParseAddress(to); err != nil {
		return apierr.BadRequest("bad_request", "to_email is not a valid email address")
	}
	host, _ := s.settings.Setting(ctx, store.KeySMTPHost)
	if strings.TrimSpace(host) == "" {
		return apierr.BadRequest("bad_request", "smtp_host is not configured — save a host first")
	}
	portStr, _ := s.settings.Setting(ctx, store.KeySMTPPort)
	port := portStr
	if port == "" {
		port = "587"
	}
	enc, _ := s.settings.Setting(ctx, store.KeySMTPEncryption)
	fromAddr, _ := s.settings.Setting(ctx, store.KeySMTPFromAddress)
	fromName, _ := s.settings.Setting(ctx, store.KeySMTPFromName)
	authRequired, _ := s.settings.BoolSetting(ctx, store.KeySMTPAuthRequired)
	username, _ := s.settings.Setting(ctx, store.KeySMTPUsername)
	password, _ := s.settings.Setting(ctx, store.KeySMTPPassword)
	if fromAddr == "" {
		fromAddr = "postmaster@" + host
	}

	addr := net.JoinHostPort(host, port)
	conn, err := net.DialTimeout("tcp", addr, smtpTimeout)
	if err != nil {
		return fmt.Errorf("cannot connect to %s: %v", addr, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(smtpTimeout))

	smtpConn, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("SMTP handshake failed with %s: %v", host, err)
	}
	defer smtpConn.Close()

	if enc == "starttls" {
		if err := smtpConn.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return fmt.Errorf("STARTTLS failed: %v", err)
		}
	}

	if enc == "tls" || (authRequired && (enc == "starttls" || enc == "none")) {
		if username != "" && password != "" {
			auth := smtp.PlainAuth("", username, password, host)
			if err := smtpConn.Auth(auth); err != nil {
				return fmt.Errorf("SMTP authentication failed: %v", err)
			}
		} else if authRequired {
			return fmt.Errorf("smtp_auth_required is on but smtp_username/smtp_password are not set")
		}
	}

	body := buildTestBody(to, fromName)
	toHeader := []string{to}
	if err := smtpConn.Mail(fromAddr); err != nil {
		return fmt.Errorf("MAIL FROM rejected: %v", err)
	}
	if err := smtpConn.Rcpt(toHeader[0]); err != nil {
		return fmt.Errorf("RCPT TO rejected: %v", err)
	}
	w, err := smtpConn.Data()
	if err != nil {
		return fmt.Errorf("DATA failed: %v", err)
	}
	if _, err := w.Write([]byte(body)); err != nil {
		return fmt.Errorf("message write failed: %v", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("message end failed: %v", err)
	}
	if err := smtpConn.Quit(); err != nil {
		// Cosmetic: the message was already queued.
		_ = err
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.smtp_test_send", to, "")
	return nil
}

func buildTestBody(to, fromName string) string {
	if fromName == "" {
		fromName = "AetherDrive"
	}
	var b strings.Builder
	b.WriteString("From: " + fromName + " <noreply@aetherdrive.local>\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: AetherDrive SMTP test\r\n")
	b.WriteString("Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("\r\n")
	b.WriteString("This is a test message from AetherDrive. If you received it, your SMTP server configuration works.\r\n")
	return b.String()
}
