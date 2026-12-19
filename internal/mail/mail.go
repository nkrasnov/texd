// Package mail sends transactional email over SMTP (STARTTLS submission).
package mail

import (
	"bytes"
	"fmt"
	"mime"
	"net/smtp"
)

// Mailer delivers notification email.
type Mailer struct {
	Host string
	Port int
	User string
	Pass string
	From string
}

// New returns a Mailer. A zero Port is treated as 587.
func New(host string, port int, user, pass, from string) *Mailer {
	if port == 0 {
		port = 587
	}
	return &Mailer{Host: host, Port: port, User: user, Pass: pass, From: from}
}

// Enabled reports whether the mailer is configured to send.
func (m *Mailer) Enabled() bool {
	return m != nil && m.Host != "" && m.From != ""
}

// Send delivers a plain-text message to one recipient.
func (m *Mailer) Send(to, subject, body string) error {
	addr := fmt.Sprintf("%s:%d", m.Host, m.Port)
	var auth smtp.Auth
	if m.User != "" {
		auth = smtp.PlainAuth("", m.User, m.Pass, m.Host)
	}

	var buf bytes.Buffer
	buf.WriteString("From: " + m.From + "\r\n")
	buf.WriteString("To: " + to + "\r\n")
	buf.WriteString("Subject: " + mime.QEncoding.Encode("UTF-8", subject) + "\r\n")
	buf.WriteString("MIME-Version: 1.0\r\n")
	buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	buf.WriteString("\r\n")
	buf.WriteString(body)

	return smtp.SendMail(addr, auth, m.From, []string{to}, buf.Bytes())
}
