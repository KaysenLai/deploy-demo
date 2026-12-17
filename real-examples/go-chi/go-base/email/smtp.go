package email

// NewMailer returns a mock mailer. External SMTP delivery is disabled in the
// in-memory demo so startup never depends on SMTP configuration or connectivity.
func NewMailer() (Mailer, error) {
	return NewMockMailer(), nil
}
