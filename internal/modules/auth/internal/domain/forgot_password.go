package domain

import (
	"time"

	"github.com/sohan-14/auth-system-go/internal/apperr"
)

const (
	// ForgotPasswordCodeTTL is how long a verification code stays valid.
	ForgotPasswordCodeTTL = 15 * time.Minute
	// ForgotPasswordMaxAttempts is how many guesses one code allows.
	ForgotPasswordMaxAttempts = 5
	// ForgotPasswordResendCooldown is the minimum time between issuing codes.
	ForgotPasswordResendCooldown = 60 * time.Second
)

// ParseForgotPassword validates the email
func ParseForgotPassword(email string) (string, error) {
	parsedEmail, emailErr := parseEmail(email)

	var fields []apperr.FieldError

	if emailErr != nil {
		fields = append(fields, *emailErr)
	}

	if len(fields) > 0 {
		return "", apperr.Validation("Invalid forgot password data.", fields...)
	}

	return parsedEmail, nil

}
