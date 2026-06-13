package service

import (
	"crypto/tls"
	"fmt"

	"github.com/go-mail/mail/v2"
)

type EmailService struct {
	host string
	port int
	user string
	pass string
	log  Logger
}

func NewEmailService(host string, port int, user, pass string, log Logger) *EmailService {
	return &EmailService{host: host, port: port, user: user, pass: pass, log: log}
}

func (s *EmailService) SendPaymentEmail(to string, amount float64) error {
	content := fmt.Sprintf("<p>Оплата картой: %.2f RUB</p>", amount)
	return s.send(to, "Оплата картой", content)
}

func (s *EmailService) SendCreditPaymentEmail(to string, amount, penalty float64) error {
	content := fmt.Sprintf("<p>Платёж: %.2f RUB</p><p>Штраф: %.2f RUB</p>", amount, penalty)
	return s.send(to, "Списание по кредиту", content)
}

func (s *EmailService) send(to, subject, body string) error {
	if s.pass == "" {
		s.log.Warnf("SMTP not configured, skipping email to %s", to)
		return nil
	}

	m := mail.NewMessage()
	m.SetHeader("From", s.user)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	d := mail.NewDialer(s.host, s.port, s.user, s.pass)
	d.TLSConfig = &tls.Config{
		ServerName:         s.host,
		InsecureSkipVerify: false,
	}

	if err := d.DialAndSend(m); err != nil {
		s.log.Errorf("SMTP error: %v", err)
		return fmt.Errorf("email sending failed")
	}

	s.log.Infof("Email sent to %s", to)
	return nil
}
