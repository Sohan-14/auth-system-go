package domain

import "github.com/sohan-14/auth-system-go/internal/apperr"

// ParseResetPassword validates the email, code and password
func ParseResetPassword(email, code, password string) (string, string, error) {
	parsedEmail, emailErr := parseEmail(email)
	passwordErr := checkPassword(password, "new_password")
	parseCode, codeErr := parseCode(code)

	var fields []apperr.FieldError

	if emailErr != nil {
		fields = append(fields, *emailErr)
	}

	if passwordErr != nil {
		fields = append(fields, *passwordErr)
	}

	if codeErr != nil {
		fields = append(fields, *codeErr)
	}

	if len(fields) > 0 {
		return "", "", apperr.Validation("Invalid reset password data.", fields...)
	}

	return parsedEmail, parseCode, nil

}
