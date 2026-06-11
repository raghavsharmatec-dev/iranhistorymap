package gmail

import (
	"fmt"
	"net/smtp"
)

const (
	host = "smtp.gmail.com"
	port = "587"
)

// Gmail model
type Gmail struct {
	Host     string
	Port     string
	Email    string
	Password string
}

// New gmail model
func New(email, password string) *Gmail {
	return &Gmail{
		Host:     host,
		Port:     port,
		Email:    email,
		Password: password,
	}
}

func (g *Gmail) addr() string {
	return g.Host + ":" + g.Port
}

func (g *Gmail) auth() smtp.Auth {
	return smtp.PlainAuth("", g.Email, g.Password, g.Host)
}

// Send email from gmail
func (g *Gmail) Send(to, subject, message string) error {
	header := make(map[string]string)
	header["From"] = g.Email
	header["To"] = to
	header["Subject"] = subject
	header["Content-Type"] = "text/html; charset=\"utf-8\""

	m := ""
	for k, v := range header {
		m += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	m += "\r\n" + message

	return smtp.SendMail(g.addr(), g.auth(), g.Email, []string{to}, []byte(m))
}
