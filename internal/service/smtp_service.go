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
	host     string
	port     int
	email    string
	password string
}

func NewSMTPService(
	host string,
	port int,
	email string,
	password string,
) *SMTPService {
	return &SMTPService{
		host:     host,
		port:     port,
		email:    email,
		password: password,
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
		return fmt.Errorf("invalid recipient email")
	}

	if strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("invalid email subject")
	}

	if strings.ContainsAny(s.email, "\r\n") {
		return fmt.Errorf("invalid sender email")
	}

	from := mail.Address{
		Name:    name,
		Address: s.email,
	}

	contentType := "text/plain; charset=UTF-8"

	if isHTML {
		contentType = "text/html; charset=UTF-8"
	}

	// Prepare email headers.
	headers := []string{
		"From: " + from.String(),
		"To: " + s.email,
		"Reply-To: " + recipient.String(),
		"Subject: " + mime.QEncoding.Encode("UTF-8", subject),
		"MIME-Version: 1.0",
		"Content-Type: " + contentType,
		"Content-Transfer-Encoding: 8bit",
	}

	message := strings.Join(headers, "\r\n") +
		"\r\n\r\n" + body

	// SMTP server address.
	smtpAddress := net.JoinHostPort(
		s.host,
		fmt.Sprintf("%d", s.port),
	)

	// Gmail authentication.
	auth := smtp.PlainAuth(
		"",
		s.email,
		s.password,
		s.host,
	)

	// Send email through Gmail SMTP.
	err = smtp.SendMail(
		smtpAddress,
		auth,
		s.email,
		[]string{s.email},
		[]byte(message),
	)

	if err != nil {
		return fmt.Errorf("SMTP email sending failed: %w", err)
	}

	return nil
}
