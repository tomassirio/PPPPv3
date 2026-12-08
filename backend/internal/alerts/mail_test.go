package alerts

import (
	"io"
	"mime/quotedprintable"
	"net"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

func TestMessage(t *testing.T) {
	at := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	body := "You have 1 unread alert on PPPPv3:\n\n- ANA: ¿revancha a las 9? 😢\n"
	m := string(message("PPPPv3 <pppp-v3@tomassir.io>", "ana@x.io\r\nBcc: evil@x.io", "PPPPv3: 1 unread\nalert", body, at))
	head, enc, ok := strings.Cut(m, "\r\n\r\n")
	if !ok {
		t.Fatalf("no blank line after the headers:\n%s", m)
	}
	for _, want := range []string{
		"From: PPPPv3 <pppp-v3@tomassir.io>\r\n",
		"To: ana@x.ioBcc: evil@x.io\r\n", // CR/LF stripped: still one header
		"Subject: PPPPv3: 1 unreadalert\r\n",
		"Date: Tue, 08 Dec 2026 21:00:00 +0000\r\n",
		"Content-Type: text/plain; charset=utf-8\r\n",
	} {
		if !strings.Contains(head+"\r\n", want) {
			t.Errorf("headers lack %q:\n%s", want, head)
		}
	}
	if strings.Contains(head, "\nBcc:") {
		t.Fatal("header injection")
	}
	got, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(enc)))
	if err != nil || string(got) != strings.ReplaceAll(body, "\n", "\r\n") {
		t.Fatalf("body = %q %v", got, err)
	}
}

// fakeSMTP answers like a relay that offers no STARTTLS.
func fakeSMTP(t *testing.T) (host, port string) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		tp := textproto.NewConn(c)
		_ = tp.PrintfLine("220 fake ESMTP")
		for {
			line, err := tp.ReadLine()
			if err != nil {
				return
			}
			switch {
			case strings.HasPrefix(line, "EHLO"):
				_ = tp.PrintfLine("250-fake\r\n250 8BITMIME")
			case line == "QUIT":
				_ = tp.PrintfLine("221 bye")
				return
			default:
				_ = tp.PrintfLine("502 no")
			}
		}
	}()
	host, port, _ = net.SplitHostPort(ln.Addr().String())
	return host, port
}

func TestCheck(t *testing.T) {
	host, port := fakeSMTP(t)
	m := Mailer{On: true, Host: host, Port: port, Username: "u", Password: "p", From: "PPPPv3 <a@x.io>"}
	if err := m.Check(); err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("no STARTTLS: %v", err)
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	_, closed, _ := net.SplitHostPort(ln.Addr().String())
	ln.Close()
	m.Port = closed
	if err := m.Check(); err == nil {
		t.Fatal("a closed port connected")
	}
	if err := m.Send("ana@x.io", "s", "b"); err == nil {
		t.Fatal("sent through a closed port")
	}
	m.On = false // off: logged, never dialled
	if err := m.Send("ana@x.io", "s", "b"); err != nil {
		t.Fatalf("mail off: %v", err)
	}
}
