package domain

import (
	"github.com/sohan-14/auth-system-go/internal/apperr"
)

// ParseDeleteAccount checks the confirmation password is present and within the size cap.
func ParseDeleteAccount(password string) error {
	passwordErr := checkPassword(password, "password")

	var fields []apperr.FieldError

	if passwordErr != nil {
		fields = append(fields, *passwordErr)
	}

	if len(fields) > 0 {
		return apperr.Validation("Invalid request data.", fields...)
	}
	return nil
}
