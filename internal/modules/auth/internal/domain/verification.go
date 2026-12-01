package domain

import (
	"strings"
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
func ParseVerification(raw string) (string, error) {
	code := strings.TrimSpace(raw)

	var f *apperr.FieldError
	switch {
	case code == "":
		f = &apperr.FieldError{Field: "code", Code: "required", Message: "Code is required."}
	case !isDigits(code, verificationCodeLen):
		f = &apperr.FieldError{Field: "code", Code: "invalid", Message: "Code must be 6 digits."}
	}
	if f != nil {
		return "", apperr.Validation("Invalid verification data.", *f)
	}
	return code, nil
}

func isDigits(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
