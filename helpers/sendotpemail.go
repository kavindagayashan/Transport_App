package helpers

import "gopkg.in/gomail.v2"

func SendOTPEmail(to string, otp string) error {

	m := gomail.NewMessage()

	m.SetHeader("From", "kava.gayashan@gmail.com")
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Account Verification OTP")

	m.SetBody(
		"text/html",
		"<h2>Your Verification Code</h2>"+
			"<p>Your OTP is: <b>"+otp+"</b></p>"+
			"<p>This code will expire in 5 minutes.</p>",
	)

	d := gomail.NewDialer(
		"smtp.gmail.com",
		587,
		"kava.gayashan@gmail.com",
		"ojmx ponp ootg ssxk",
	)

	return d.DialAndSend(m)
}