package email

import "testing"

func TestSendEmail(t *testing.T) {

	receiverEmail := "weare12we@gmail.com"
	receiverText := "This is a test email from fiber-short-url"

	sender := NewSMTPSender()

	success, err := sender.SendEmail(receiverEmail, receiverText)
	if err != nil {
		t.Errorf("SendEmail() error = %v", err)
	}
	if !success {
		t.Errorf("SendEmail() = %v, want %v", success, true)
	}

}
