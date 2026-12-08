
package service

import (
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
)

type SMTPService struct {
	host        string
	port        int
	username    string
	password    string
	fromEmail   string
	toEmail     string
}

func NewSMTPService(
	host string,
	port int,
	username string,
	password string,
	fromEmail string,
	toEmail string,
) *SMTPService {
	return &SMTPService{
		host:      host,
		port:      port,
		username:  username,
		password:  password,
		fromEmail: fromEmail,
		toEmail:   toEmail,
	}
}

func (s *SMTPService) SendEmail(
	replyto string,
	subject string,
	name string,
	body string,
	isHTML bool,
) error {

	recipient, err := mail.ParseAddress(replyto)
	if err != nil {
		return fmt.Errorf("invalid reply-to email")
	}

	if strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("invalid email subject")
	}

	from, err := mail.ParseAddress(s.fromEmail)
	if err != nil {
		return fmt.Errorf("invalid sender email")
	}

	to, err := mail.ParseAddress(s.toEmail)
	if err != nil {
		return fmt.Errorf("invalid receiving email")
	}

	from.Name = name

	contentType := "text/plain; charset=UTF-8"
	if isHTML {
		contentType = "text/html; charset=UTF-8"
	}

	headers := []string{
		"From: " + from.String(),
		"To: " + to.String(),
		"Reply-To: " + recipient.String(),
		"Subject: " + mime.QEncoding.Encode("UTF-8", subject),
		"MIME-Version: 1.0",
		"Content-Type: " + contentType,
		"Content-Transfer-Encoding: 8bit",
	}

	message := strings.Join(headers, "\r\n") +
		"\r\n\r\n" + body

	smtpAddress := net.JoinHostPort(
		s.host,
		fmt.Sprintf("%d", s.port),
	)

	// Brevo SMTP authentication
	auth := smtp.PlainAuth(
		"",
		s.username,
		s.password,
		s.host,
	)

	// Send email
	err = smtp.SendMail(
		smtpAddress,
		auth,
		from.Address,
		[]string{to.Address},
		[]byte(message),
	)

	if err != nil {
		return fmt.Errorf("SMTP email sending failed: %w", err)
	}

	return nil
}
