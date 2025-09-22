package mail

import (
	"bytes"
	"fmt"
	"log"
	"net/smtp"
	"text/template"

	"github.com/akifkadioglu/starter/app/shared"
)

func SendMail(data any, filename, to, subject string) error {
	addr := fmt.Sprintf("%s:%d", shared.ReadConfigValue().SMTP.Host, shared.ReadConfigValue().SMTP.Port)

	tmpl, err := template.ParseFiles(filename)
	if err != nil {
		return err
	}
	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		log.Fatalf("Template render hatası: %v", err)
	}

	msg := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n"
	msg += "Subject: HTML Mail Örneği\n\n"
	msg += body.String()

	err = smtp.SendMail(addr, nil, shared.ReadConfigValue().SMTP.From, []string{to}, []byte(msg))
	return err
}
