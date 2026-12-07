package service

import (
	"fmt"
	"strings"
)

type EmailSender interface {
	SendEmail(
		to string,
		subject string,
		name string,
		body string,
		isHTML bool,
	) error
}

type EmailService struct {
	smtp EmailSender
}

func NewEmailService(smtp EmailSender) *EmailService {
	return &EmailService{
		smtp: smtp,
	}
}

func (s *EmailService) Send(
	from string,
	subject string,
	name string,
	body string,
	isHTML bool,
) error {

	if strings.TrimSpace(from) == "" {
		return fmt.Errorf("recipient email is required")
	}

	if strings.TrimSpace(subject) == "" {
		return fmt.Errorf("email subject is required")
	}

	if strings.TrimSpace(body) == "" {
		return fmt.Errorf("email body is required")
	}

	return s.smtp.SendEmail(
		from,
		subject,
		name,
		body,
		isHTML,
	)
}
