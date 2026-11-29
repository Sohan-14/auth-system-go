package domain

import "github.com/sohan-14/auth-system-go/internal/apperr"

// ParseChangePassword validates change-password input. The new password
// follows the registration rules; the current one only has to be present.
func ParseChangePassword(current, next string) error {
	currentPasswordErr := checkPassword(current, "current_password")
	nextPasswordErr := checkPassword(next, "new_password")

	var fields []apperr.FieldError

	if currentPasswordErr != nil {
		fields = append(fields, *currentPasswordErr)
	}

	if nextPasswordErr != nil {
		fields = append(fields, *nextPasswordErr)
	}

	if len(fields) > 0 {
		return apperr.Validation("Invalid password change data.", fields...)
	}

	if next == current {
		return apperr.Validation("Invalid password change data.", apperr.FieldError{Field: "new_password", Code: "same_as_current", Message: "New password must differ from the current one."})
	}

	return nil

}
