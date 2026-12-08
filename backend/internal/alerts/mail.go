package alerts

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

// dialFor bounds a whole SMTP conversation: net/smtp has no timeouts of its own.
const dialFor = 10 * time.Second

// brevoHint is added to a refused login: the usual mistake.
const brevoHint = "for Brevo the password is an SMTP key, not the account password"

// Mailer sends plain-text mail through an SMTP relay (Brevo's) with STARTTLS and PLAIN auth. Off,
// it logs each mail instead (local runs, tests).
type Mailer struct {
	On       bool   // PPPP_MAIL_ENABLED
	Host     string // PPPP_MAIL_HOST
	Port     string // PPPP_MAIL_PORT
	Username string // PPPP_MAIL_USERNAME
	Password string // PPPP_MAIL_PASSWORD (secret: never logged)
	From     string // PPPP_MAIL_FROM, "Name <address>"
}

func (m Mailer) addr() string { return net.JoinHostPort(m.Host, m.Port) }

// dial connects, requires STARTTLS and logs in.
func (m Mailer) dial() (*smtp.Client, error) {
	conn, err := net.DialTimeout("tcp", m.addr(), dialFor)
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(dialFor))
	c, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if ok, _ := c.Extension("STARTTLS"); !ok {
		c.Close()
		return nil, errors.New("the server offers no STARTTLS")
	}
	if err := c.StartTLS(&tls.Config{ServerName: m.Host}); err != nil {
		c.Close()
		return nil, fmt.Errorf("starttls: %w", err)
	}
	if err := c.Auth(smtp.PlainAuth("", m.Username, m.Password, m.Host)); err != nil {
		c.Close()
		return nil, fmt.Errorf("login: %w (%s)", err, brevoHint)
	}
	return c, nil
}

// Check dials, logs in and quits: the brain's start check.
func (m Mailer) Check() error {
	c, err := m.dial()
	if err != nil {
		return err
	}
	return c.Quit()
}

// LogCheck runs Check with mail on and logs the outcome; it never stops anything.
func (m Mailer) LogCheck() {
	where := fmt.Sprintf("SMTP %s as %s", m.addr(), m.Username)
	switch {
	case !m.On:
		slog.Info("mail is off (PPPP_MAIL_ENABLED): alert emails are only logged")
	case m.Password == "":
		slog.Warn(where + ": PPPP_MAIL_PASSWORD is empty, alert emails will fail")
	default:
		if err := m.Check(); err != nil {
			slog.Error(where+": not connected", "err", err)
			return
		}
		slog.Info(where + ": connected")
	}
}

// Send mails body (plain text) to one address. Off, it logs the mail instead.
func (m Mailer) Send(to, subject, body string) error {
	if !m.On {
		slog.Info("mail off: not sent", "to", to, "subject", subject, "body", body)
		return nil
	}
	from, err := mail.ParseAddress(m.From)
	if err != nil {
		return fmt.Errorf("PPPP_MAIL_FROM: %w", err)
	}
	c, err := m.dial()
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Mail(from.Address); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(message(m.From, to, subject, body, time.Now())); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// noCRLF keeps anything that goes into a header on one line (no header injection).
var noCRLF = strings.NewReplacer("\r", "", "\n", "")

// message is the mail as sent: headers, then body as quoted-printable UTF-8 with CRLF lines.
func message(from, to, subject, body string, at time.Time) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\n"+
		"Content-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n",
		noCRLF.Replace(from), noCRLF.Replace(to), mime.QEncoding.Encode("utf-8", noCRLF.Replace(subject)),
		at.Format(time.RFC1123Z))
	qp := quotedprintable.NewWriter(&b)
	_, _ = qp.Write([]byte(body))
	_ = qp.Close()
	return b.Bytes()
}
