package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// ListSessions shows a user their active sessions.
type ListSessions struct {
	sessionRepository SessionRepository
}

// NewListSessions build ListSessions
func NewListSessions(
	sessionRepository SessionRepository,
) *ListSessions {
	return &ListSessions{
		sessionRepository: sessionRepository,
	}
}

// Get lists userID's sessions and marks the one with currentID.
func (l *ListSessions) Get(
	ctx context.Context,
	userID, currentID uuid.UUID,
) ([]domain.Session, error) {
	sessions, err := l.sessionRepository.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	items := make([]domain.Session, len(sessions))

	for i, s := range sessions {
		items[i] = domain.Session{
			ID: s.ID,
			Device: domain.Device{
				UserAgent: s.Device.UserAgent,
				IP:        s.Device.IP,
			},

			CreatedAt:  s.CreatedAt,
			LastUsedAt: s.LastUsedAt,
			Current:    s.ID == currentID,
		}
	}
	return items, nil
}
