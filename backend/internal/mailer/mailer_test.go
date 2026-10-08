package mailer

import (
	"bufio"
	"encoding/base64"
	"net"
	"strings"
	"testing"
	"time"
)

func TestNewSelectsImplementation(t *testing.T) {
	if _, ok := New(Config{}).(LogMailer); !ok {
		t.Fatal("empty host must give LogMailer")
	}
	m, ok := New(Config{Host: "smtp.example.com", User: "u@example.com"}).(*SMTPMailer)
	if !ok || m.Cfg.Port != "587" || m.Cfg.From != "u@example.com" {
		t.Fatalf("got %#v", m)
	}
	if _, ok := OrLog(nil).(LogMailer); !ok {
		t.Fatal("OrLog(nil) must be LogMailer")
	}
	if err := (LogMailer{}).Send("a@b.ro", "s", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestBuildMessage(t *testing.T) {
	raw := string(BuildMessage("SeVinde <no-reply@sevinde.ro>", "<ioana@sevinde.ro>", "Codul tău: 123456\r\nBcc: x@y.z",
		"Bună!\nCodul: 123456", time.Date(2026, 10, 8, 12, 0, 0, 0, time.UTC)))
	head, body, ok := strings.Cut(raw, "\r\n\r\n")
	if !ok {
		t.Fatal("no header/body separator")
	}
	if strings.Contains(head, "\r\nBcc:") {
		t.Fatal("header injection")
	}
	for _, want := range []string{"From: SeVinde <no-reply@sevinde.ro>", "To: <ioana@sevinde.ro>", "Subject: =?utf-8?q?", "Content-Type: text/plain; charset=\"utf-8\""} {
		if !strings.Contains(head, want) {
			t.Errorf("missing %q in\n%s", want, head)
		}
	}
	dec, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(strings.TrimSpace(body), "\r\n", ""))
	if err != nil || string(dec) != "Bună!\r\nCodul: 123456" {
		t.Fatalf("body %q err %v", dec, err)
	}
}

// fakeSMTP is a minimal SMTP server (no TLS, no auth) recording one DATA payload.
func fakeSMTP(t *testing.T) (addr string, got chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	got = make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		w := func(s string) { conn.Write([]byte(s + "\r\n")) }
		w("220 fake ESMTP")
		var data strings.Builder
		inData := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					inData = false
					w("250 queued")
					got <- data.String()
					continue
				}
				data.WriteString(line)
				continue
			}
			cmd := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				w("250-fake\r\n250 8BITMIME")
			case strings.HasPrefix(cmd, "DATA"):
				inData = true
				w("354 go ahead")
			case strings.HasPrefix(cmd, "QUIT"):
				w("221 bye")
				return
			default:
				w("250 ok")
			}
		}
	}()
	return ln.Addr().String(), got
}

func TestSMTPMailerSend(t *testing.T) {
	addr, got := fakeSMTP(t)
	host, port, _ := net.SplitHostPort(addr)
	m := New(Config{Host: host, Port: port, From: "SeVinde <no-reply@sevinde.ro>"})
	if err := m.Send("ioana@sevinde.ro", "Salut", "Text"); err != nil {
		t.Fatal(err)
	}
	select {
	case data := <-got:
		if !strings.Contains(data, "To: <ioana@sevinde.ro>") || !strings.Contains(data, "Subject: Salut") {
			t.Fatalf("data = %q", data)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no message received")
	}
}

func TestSMTPMailerRefusesPlainAuth(t *testing.T) {
	addr, _ := fakeSMTP(t)
	host, port, _ := net.SplitHostPort(addr)
	m := New(Config{Host: host, Port: port, User: "u", Pass: "p", From: "no-reply@sevinde.ro"})
	if err := m.Send("ioana@sevinde.ro", "s", "b"); err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("err = %v", err)
	}
}

func TestRecorder(t *testing.T) {
	r := &Recorder{}
	_ = r.Send("a@b.ro", "1", "x")
	_ = r.Send("a@b.ro", "2", "y")
	if m, ok := r.Last("a@b.ro"); !ok || m.Subject != "2" {
		t.Fatalf("last = %+v", m)
	}
	if _, ok := r.Last("c@d.ro"); ok {
		t.Fatal("unexpected message")
	}
}
