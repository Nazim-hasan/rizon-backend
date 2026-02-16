package email

import (
	"fmt"
	"net/smtp"
)

// EmailSender defines the interface for sending emails.
type EmailSender interface {
	SendLoginLink(toEmail, link string) error
}

// SMTPSender implements EmailSender using SMTP.
type SMTPSender struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

// NewSMTPSender creates a new SMTPSender.
func NewSMTPSender(host, port, username, password, from string) *SMTPSender {
	return &SMTPSender{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     from,
	}
}

// SendLoginLink sends a login link to the user.
func (s *SMTPSender) SendLoginLink(toEmail, link string) error {
	auth := smtp.PlainAuth("", s.Username, s.Password, s.Host)
	addr := fmt.Sprintf("%s:%s", s.Host, s.Port)

	subject := "Subject: Login to Rizon\n"
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	body := fmt.Sprintf(`
		<html>
			<body>
				<p>Hello,</p>
				<p>Click the link below to login to Rizon:</p>
				<p><a href="%s">Login to Rizon</a></p>
				<p>This link will expire in 15 minutes.</p>
			</body>
		</html>
	`, link)

	msg := []byte(subject + mime + body)

	// Note: Some SMTP servers might require different Auth mechanisms or TLS config.
	// For basic usage and many providers, PlainAuth + SendMail works if TLS is supported by SendMail (it usually attempts STARTTLS).
	if err := smtp.SendMail(addr, auth, s.From, []string{toEmail}, msg); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
