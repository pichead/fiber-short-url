package email

import (
	"errors"
	"net/smtp"

	"github.com/pichead/short-core-api/internel/config"
)

type Sender interface {
	SendEmail(to string, text string) (bool, error)
}

type SMTPSender struct {
	SenderEmail    string
	SenderPassword string
	SMTPHost       string
	SMTPPort       string
}

func NewSMTPSender() *SMTPSender {
	cfg := config.GetConfig()
	return &SMTPSender{
		SenderEmail:    cfg.EMAIL_SENDER,
		SenderPassword: cfg.EMAIL_PASSWORD,
		SMTPHost:       cfg.EMAIL_SMTP_HOST,
		SMTPPort:       cfg.EMAIL_SMTP_PORT,
	}
}

func (s *SMTPSender) SendEmail(to string, text string) (bool, error) {
	if s.SenderEmail == "" || s.SenderPassword == "" {
		return false, errors.New("email sender and password cannot be empty")
	}
	if to == "" || text == "" {
		return false, errors.New("receiver email and text cannot be empty")
	}

	auth := smtp.PlainAuth("", s.SenderEmail, s.SenderPassword, s.SMTPHost)
	err := smtp.SendMail(s.SMTPHost+":"+s.SMTPPort, auth, s.SenderEmail, []string{to}, []byte(text))
	if err != nil {
		return false, err
	}
	return true, nil
}
