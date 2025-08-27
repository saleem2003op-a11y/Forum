package auth

import (
	"fmt"
	"net/smtp"
)
// Modify your SendOTP function to show exactly what it's using
func SendOTP(to, code string) error {
	from := "reboot02forum@gmail.com"
	pass := "dscifpckyozxfanv"
	

	
	if from == "" || pass == "" {
		return fmt.Errorf("missing GMAIL_ADDRESS or GMAIL_APP_PASSWORD")
	}
	
	host := "smtp.gmail.com"
	auth := smtp.PlainAuth("", from, pass, host)

	subject := "Your verification code"
	body := fmt.Sprintf("Your code is: %s", code)

	msg := []byte(
		"To: " + to + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"From: " + from + "\r\n" +
			"Content-Type: text/plain; charset=utf-8\r\n\r\n" +
			body + "\r\n")

	fmt.Printf("Attempting SMTP connection to %s:587\n", host)
	err := smtp.SendMail(host+":587", auth, from, []string{to}, msg)
	
	if err != nil {
		fmt.Printf("SMTP Error: %v\n", err)
	}
	
	return err
}

