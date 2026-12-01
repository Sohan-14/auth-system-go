package email

import (
	"context"
	"fmt"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
	"github.com/sohan-14/auth-system-go/internal/platform/mailer"
)

// VerificationSender emails a verification link to a user.
type VerificationSender struct {
	mailer mailer.Mailer
}

// NewVerificationSender build VerificationSender
func NewVerificationSender(
	mailer mailer.Mailer,
) *VerificationSender {
	return &VerificationSender{
		mailer: mailer,
	}
}

// SendVerification emails to a link carrying token.
func (v *VerificationSender) SendVerification(
	ctx context.Context,
	to string,
	code string,
) error {
	return v.mailer.Send(ctx, mailer.Message{
		To:      to,
		Subject: "Your verification code",
		Text: fmt.Sprintf(
			"Your email verification code is:\n\n%s\n\n"+
				"It expires in %d minutes. If you did not create an account, ignore this email.\n",
			code, int(domain.VerificationCodeTTL.Minutes()),
		),
	})
}
