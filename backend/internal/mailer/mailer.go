// Package mailer sends plain-text e-mails: SMTP (net/smtp, implicit TLS on
// port 465, STARTTLS otherwise when the server offers it) or LogMailer (writes
// the message to the log; used when SMTP_HOST is empty and in tests).
package mailer

import (
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"sync"
	"time"
)

// Mailer sends one plain-text e-mail.
type Mailer interface {
	Send(to, subject, textBody string) error
}

// Config holds the SMTP settings (SMTP_HOST, SMTP_PORT, SMTP_USER, SMTP_PASS, SMTP_FROM).
type Config struct {
	Host, Port, User, Pass, From string
}

// New returns an SMTP mailer for cfg, or a LogMailer when cfg.Host is empty.
func New(cfg Config) Mailer {
	if strings.TrimSpace(cfg.Host) == "" {
		return LogMailer{}
	}
	if cfg.Port == "" {
		cfg.Port = "587"
	}
	if cfg.From == "" {
		cfg.From = cfg.User
	}
	return &SMTPMailer{Cfg: cfg, Timeout: 15 * time.Second}
}

// OrLog returns m, or a LogMailer when m is nil.
func OrLog(m Mailer) Mailer {
	if m == nil {
		return LogMailer{}
	}
	return m
}

// LogMailer writes the e-mail to the standard logger (dev / no SMTP).
type LogMailer struct{}

// Send logs the message and never fails.
func (LogMailer) Send(to, subject, textBody string) error {
	log.Printf("[mail] to=%s subject=%q\n%s", to, subject, textBody)
	return nil
}

// SMTPMailer sends through an SMTP server. Port 465 uses implicit TLS; any
// other port uses STARTTLS when the server advertises it (required when
// credentials are configured, so passwords never travel in clear text).
type SMTPMailer struct {
	Cfg     Config
	Timeout time.Duration
}

// Send delivers the message.
func (m *SMTPMailer) Send(to, subject, textBody string) error {
	from, err := mail.ParseAddress(m.Cfg.From)
	if err != nil {
		return fmt.Errorf("mailer: invalid SMTP_FROM: %w", err)
	}
	rcpt, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("mailer: invalid recipient: %w", err)
	}
	addr := net.JoinHostPort(m.Cfg.Host, m.Cfg.Port)
	tlsCfg := &tls.Config{ServerName: m.Cfg.Host, MinVersion: tls.VersionTLS12}
	dialer := &net.Dialer{Timeout: m.Timeout}

	var conn net.Conn
	if m.Cfg.Port == "465" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, tlsCfg)
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("mailer: dial %s: %w", addr, err)
	}
	if m.Timeout > 0 {
		_ = conn.SetDeadline(time.Now().Add(4 * m.Timeout))
	}
	c, err := smtp.NewClient(conn, m.Cfg.Host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("mailer: smtp client: %w", err)
	}
	defer c.Close()
	if m.Cfg.Port != "465" {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(tlsCfg); err != nil {
				return fmt.Errorf("mailer: starttls: %w", err)
			}
		} else if m.Cfg.User != "" {
			return errors.New("mailer: server does not support STARTTLS; refusing to send credentials in clear text")
		}
	}
	if m.Cfg.User != "" {
		if err := c.Auth(smtp.PlainAuth("", m.Cfg.User, m.Cfg.Pass, m.Cfg.Host)); err != nil {
			return fmt.Errorf("mailer: auth: %w", err)
		}
	}
	if err := c.Mail(from.Address); err != nil {
		return fmt.Errorf("mailer: MAIL FROM: %w", err)
	}
	if err := c.Rcpt(rcpt.Address); err != nil {
		return fmt.Errorf("mailer: RCPT TO: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("mailer: DATA: %w", err)
	}
	if _, err := w.Write(BuildMessage(from.String(), rcpt.String(), subject, textBody, time.Now())); err != nil {
		return fmt.Errorf("mailer: write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("mailer: send: %w", err)
	}
	return c.Quit()
}

// BuildMessage renders an RFC 5322 UTF-8 plain-text message (base64 body,
// RFC 2047 encoded subject).
func BuildMessage(from, to, subject, body string, at time.Time) []byte {
	var b strings.Builder
	h := func(k, v string) { b.WriteString(k + ": " + v + "\r\n") }
	h("From", from)
	h("To", to)
	h("Subject", mime.QEncoding.Encode("utf-8", sanitizeHeader(subject)))
	h("Date", at.Format(time.RFC1123Z))
	h("MIME-Version", "1.0")
	h("Content-Type", `text/plain; charset="utf-8"`)
	h("Content-Transfer-Encoding", "base64")
	b.WriteString("\r\n")
	enc := base64.StdEncoding.EncodeToString([]byte(strings.ReplaceAll(body, "\n", "\r\n")))
	for len(enc) > 76 {
		b.WriteString(enc[:76] + "\r\n")
		enc = enc[76:]
	}
	b.WriteString(enc + "\r\n")
	return []byte(b.String())
}

func sanitizeHeader(s string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
}

// Message is an e-mail recorded by Recorder.
type Message struct{ To, Subject, Body string }

// Recorder is an in-memory Mailer for tests.
type Recorder struct {
	mu   sync.Mutex
	Sent []Message
	Err  error // returned by Send when set
}

// Send records the message.
func (r *Recorder) Send(to, subject, textBody string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return r.Err
	}
	r.Sent = append(r.Sent, Message{to, subject, textBody})
	return nil
}

// Last returns the last message sent to `to` (ok=false when none).
func (r *Recorder) Last(to string) (Message, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.Sent) - 1; i >= 0; i-- {
		if r.Sent[i].To == to {
			return r.Sent[i], true
		}
	}
	return Message{}, false
}
