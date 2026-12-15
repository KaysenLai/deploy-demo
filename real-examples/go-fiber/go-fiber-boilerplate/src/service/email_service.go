package service

import (
	"app/src/utils"
	"fmt"

	"github.com/sirupsen/logrus"
)

type EmailService interface {
	SendEmail(to, subject, body string) error
	SendResetPasswordEmail(to, token string) error
	SendVerificationEmail(to, token string) error
}

type emailService struct {
	Log *logrus.Logger
}

// NewEmailService returns a no-op in-memory email service (no SMTP connection).
func NewEmailService() EmailService {
	return &emailService{Log: utils.Log}
}

func (s *emailService) SendEmail(to, subject, body string) error {
	s.Log.Infof("mock email skipped (no SMTP configured): to=%s subject=%s", to, subject)
	return nil
}

func (s *emailService) SendResetPasswordEmail(to, token string) error {
	subject := "Reset password"
	resetPasswordURL := fmt.Sprintf("http://link-to-app/reset-password?token=%s", token)
	body := fmt.Sprintf(`Dear user,

To reset your password, click on this link: %s

If you did not request any password resets, then ignore this email.`, resetPasswordURL)
	return s.SendEmail(to, subject, body)
}

func (s *emailService) SendVerificationEmail(to, token string) error {
	subject := "Email Verification"
	verificationEmailURL := fmt.Sprintf("http://link-to-app/verify-email?token=%s", token)
	body := fmt.Sprintf(`Dear user,

To verify your email, click on this link: %s

If you did not create an account, then ignore this email.`, verificationEmailURL)
	return s.SendEmail(to, subject, body)
}
