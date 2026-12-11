package helpers

import (
	"net/mail"
)

func ValidPassword(password string) bool {
	if len(password) < 8 || len(password) > 16 {
		return false
	}
	return true
}

func ValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}
