package helpers

import (
	"bytes"
	"gopkg.in/gomail.v2"
	"html/template"
	"os"
)

type OTP struct {
	Code string
}

func SendEmail(email string, otp string) error {
	var body bytes.Buffer
	t, err := template.ParseFiles("./views/email.html")
	if err != nil {
		return err
	}

	email_otp := OTP{Code: otp}

	t.Execute(&body, email_otp)
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("SMTP_EMAIL"))
	m.SetHeader("To", email)
	m.SetHeader("Subject", "Verify LoquiHub Account")
	m.SetBody("text/html", body.String())

	d := gomail.NewDialer("smtp.gmail.com", 587, os.Getenv("SMTP_EMAIL"), os.Getenv("SMTP_PASSWORD"))
	go func() {
		if err := d.DialAndSend(m); err != nil {
		}
	}()
	return nil
}
