// Package mailer is the shared pure-Go SMTP sender (net/smtp + crypto/tls,
// zero external dependencies) used by password-recovery emails. It reads the
// admin SMTP settings through store.Store and mirrors the exact transport
// semantics of the admin SMTP test endpoint.
package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"aetherdrive/internal/pkg/store"
)

const dialTimeout = 10 * time.Second

// Config is the resolved SMTP transport configuration.
type Config struct {
	Enabled      bool
	Host         string
	Port         string
	Encryption   string // none | starttls | tls
	FromAddress  string
	FromName     string
	AuthRequired bool
	Username     string
	Password     string
}

// Load resolves the SMTP configuration from the settings store.
func Load(ctx context.Context, st *store.Store) Config {
	if st == nil {
		return Config{}
	}
	enabled, _ := st.BoolSetting(ctx, store.KeySMTPEnabled)
	host, _ := st.Setting(ctx, store.KeySMTPHost)
	port, _ := st.Setting(ctx, store.KeySMTPPort)
	enc, _ := st.Setting(ctx, store.KeySMTPEncryption)
	fromAddr, _ := st.Setting(ctx, store.KeySMTPFromAddress)
	fromName, _ := st.Setting(ctx, store.KeySMTPFromName)
	authReq, _ := st.BoolSetting(ctx, store.KeySMTPAuthRequired)
	user, _ := st.Setting(ctx, store.KeySMTPUsername)
	pass, _ := st.Setting(ctx, store.KeySMTPPassword)
	host = strings.TrimSpace(host)
	if port == "" {
		port = "587"
	}
	if fromAddr == "" && host != "" {
		fromAddr = "postmaster@" + host
	}
	if enc == "" {
		enc = "starttls"
	}
	return Config{
		Enabled: enabled && host != "", Host: host, Port: port, Encryption: enc,
		FromAddress: fromAddr, FromName: fromName, AuthRequired: authReq,
		Username: user, Password: pass,
	}
}

// Send delivers one plain-text message. Returns a descriptive error.
func Send(cfg Config, to, subject, body string) error {
	if cfg.Host == "" {
		return fmt.Errorf("smtp host is not configured")
	}
	to = strings.TrimSpace(to)
	if to == "" {
		return fmt.Errorf("recipient address is empty")
	}
	addr := net.JoinHostPort(cfg.Host, cfg.Port)
	conn, err := net.DialTimeout("tcp", addr, dialTimeout)
	if err != nil {
		return fmt.Errorf("cannot connect to %s: %v", addr, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(dialTimeout))

	c, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		return fmt.Errorf("SMTP handshake failed with %s: %v", cfg.Host, err)
	}
	defer c.Close()
	if cfg.Encryption == "starttls" {
		if err := c.StartTLS(&tls.Config{ServerName: cfg.Host}); err != nil {
			return fmt.Errorf("STARTTLS failed: %v", err)
		}
	}
	if cfg.AuthRequired && cfg.Username != "" && cfg.Password != "" {
		if err := c.Auth(smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)); err != nil {
			return fmt.Errorf("SMTP authentication failed: %v", err)
		}
	}
	if err := c.Mail(cfg.FromAddress); err != nil {
		return fmt.Errorf("MAIL FROM rejected: %v", err)
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("RCPT TO rejected: %v", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("DATA failed: %v", err)
	}
	if _, err := w.Write([]byte(BuildMessage(cfg.FromName, cfg.FromAddress, to, subject, body))); err != nil {
		return fmt.Errorf("message write failed: %v", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("message end failed: %v", err)
	}
	_ = c.Quit() // message already queued at this point
	return nil
}

// BuildMessage renders an RFC 5322 plain-text message.
func BuildMessage(fromName, fromAddr, to, subject, body string) string {
	if fromName == "" {
		fromName = "AetherDrive"
	}
	var b strings.Builder
	b.WriteString("From: " + fromName + " <" + fromAddr + ">\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: " + subject + "\r\n")
	b.WriteString("Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("\r\n")
	b.WriteString(strings.ReplaceAll(body, "\n", "\r\n"))
	b.WriteString("\r\n")
	return b.String()
}
