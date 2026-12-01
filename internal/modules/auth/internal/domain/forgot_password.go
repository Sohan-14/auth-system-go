package domain

import "github.com/sohan-14/auth-system-go/internal/apperr"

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
