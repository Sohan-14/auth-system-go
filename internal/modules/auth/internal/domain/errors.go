package domain

import "github.com/sohan-14/auth-system-go/internal/apperr"

var (
	// ErrEmailTaken error for the already existed email registration
	ErrEmailTaken = apperr.Conflict("email_taken", "email is already registered")
	// ErrUserNotFound is returned when no user matches the lookup.
	ErrUserNotFound = apperr.NotFound("user_not_found", "User not found.")
	// ErrInvalidCredentials return the unauthorized error
	ErrInvalidCredentials = apperr.Unauthorized("invalid_credentials", "Email or password is incorrect.")
	// ErrSessionInvalid covers unknown, expired and deleted sessions alike.
	ErrSessionInvalid = apperr.Unauthorized("invalid_session", "Session is invalid or has expired.")
	// ErrCurrentPasswordIncorrect is returned when the current password check fails.
	ErrCurrentPasswordIncorrect = apperr.Validation("Invalid password change data.",
		apperr.FieldError{Field: "current_password", Code: "incorrect", Message: "Current password is incorrect."})
	// ErrEmailAlreadyVerified is returned when asking to verify a verified email.
	ErrEmailAlreadyVerified = apperr.Conflict("email_already_verified", "Email is already verified.")
	// ErrInvalidCode covers an unknown user, a wrong code, an expired code and
	// too many attempts alike, so a response never reveals which case it was.
	ErrInvalidCode = apperr.Invalid("invalid_code", "Verification code is invalid or has expired.")
	// ErrResendTooSoon is returned when a new code is requested too soon after the last.
	ErrResendTooSoon = apperr.RateLimited("resend_too_soon", "Please wait a moment before requesting another code.")
	// ErrForgotPassword when failed to save the code
	ErrForgotPassword = apperr.RateLimited("reset_password_code_send_failed", "Please wait a moment before requesting another reset password code.")
	// ErrSamePreviousPassword when change to the same password
	ErrSamePreviousPassword = apperr.Validation("Invalid reset password change data.",
		apperr.FieldError{Field: "password", Code: "incorrect", Message: "Can't save the previous password as new password. Please try a new password"})
	// ErrSessionNotFound covers unknown, foreign and malformed session IDs alike.
	ErrSessionNotFound = apperr.NotFound("session_not_found", "Session not found.")
	// ErrPasswordIncorrect is returned when the password check for a destructive action fails.
	ErrPasswordIncorrect = apperr.Validation("Invalid request data.",
		apperr.FieldError{Field: "password", Code: "incorrect", Message: "Password is incorrect."})
)
