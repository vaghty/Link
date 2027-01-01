package notifications

import (
	"fmt"
	"os"
	"strings"

	"github.com/kavenegar/kavenegar-go"
)

// SMSClient handles SMS via Kavenegar API
type SMSClient struct {
	client *kavenegar.Kavenegar
}

func NewSMSClient() (*SMSClient, error) {
	apikey := os.Getenv("KAVE_NEGAR_API_KEY")
	if apikey == "" {
		return nil, nil // Not configured
	}

	kavenegarClient := kavenegar.New(apikey)
	if kavenegarClient == nil {
		return nil, fmt.Errorf("failed to create kavenegar client")
	}

	return &SMSClient{client: kavenegarClient}, nil
}

// Send sends an SMS message
func (s *SMSClient) Send(recipients []string, message string) (string, error) {
	if s.client == nil {
		return "", fmt.Errorf("sms client not configured")
	}

	// Format recipients (Iran phone numbers: 09xx-xxx-xxxx)
	var formatted []string
	for _, r := range recipients {
		number := r
		if strings.HasPrefix(number, "0") {
			number = "98" + strings.TrimPrefix(number, "0")
		}
		formatted = append(formatted, number)
	}

	resp, err := s.client.Message.Send("", formatted, message, nil)
	if err != nil {
		return "", err
	}

	if len(resp) == 0 {
		return "", fmt.Errorf("no message result returned")
	}

	return fmt.Sprintf("%d", resp[0].MessageID), nil
}

// SendVerifyCode sends a verification code via SMS
func (s *SMSClient) SendVerifyCode(phone string, code string) (string, error) {
	return s.Send([]string{phone}, fmt.Sprintf("کد تأیید شما: %s", code))
}

// SendAppointmentReminder sends appointment reminder via SMS
func (s *SMSClient) SendAppointmentReminder(phone string, time string, service string) (string, error) {
	return s.Send([]string{phone}, fmt.Sprintf("یادتان است نوبت شما %s برای %s, لطفاً بازدید کنید.", time, service))
}
