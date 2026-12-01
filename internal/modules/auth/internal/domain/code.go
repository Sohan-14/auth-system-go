package domain

import (
	"strings"

	"github.com/sohan-14/auth-system-go/internal/apperr"
)

const codeLen = 6

// ParseVerification trims and validates a 6-digit code from a client.
func parseCode(code string) (string, *apperr.FieldError) {
	parseCode := strings.TrimSpace(code)

	switch {
	case code == "":
		return "", &apperr.FieldError{Field: "code", Code: "required", Message: "Code is required."}
	case !isDigits(code, codeLen):
		return "", &apperr.FieldError{Field: "code", Code: "invalid", Message: "Code must be 6 digits."}
	default:
		return parseCode, nil
	}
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
