package domain

import (
	"time"

	"github.com/sohan-14/auth-system-go/internal/apperr"
)

const (
	// VerificationCodeTTL is how long a verification code stays valid.
	VerificationCodeTTL = 15 * time.Minute
	// VerificationMaxAttempts is how many guesses one code allows.
	VerificationMaxAttempts = 5
	// VerificationResendCooldown is the minimum time between issuing codes.
	VerificationResendCooldown = 60 * time.Second

	verificationCodeLen = 6
)

// ParseVerification trims and validates a 6-digit code from a client.
func ParseVerification(code string) (string, error) {
	parseCode, codeErr := parseCode(code)

	if codeErr != nil {
		return "", apperr.Validation("Invalid verification data.", *codeErr)
	}

	return parseCode, nil
}
