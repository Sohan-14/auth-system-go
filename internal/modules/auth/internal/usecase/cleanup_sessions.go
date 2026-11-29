package usecase

import "context"

const cleanupBatchSize = 1000

// CleanupSessions deletes expired sessions.
type CleanupSessions struct {
	sessionRepository SessionRepository
}

// NewCleanupSessions build CleanupSessions
func NewCleanupSessions(sessionRepository SessionRepository) *CleanupSessions {
	return &CleanupSessions{sessionRepository: sessionRepository}
}

// Clean deletes expired sessions in batches until none are left and returns
// how many were removed.
func (uc *CleanupSessions) Clean(ctx context.Context) (int64, error) {
	var total int64
	for {
		n, err := uc.sessionRepository.DeleteExpired(ctx, cleanupBatchSize)
		total += n
		if err != nil {
			return total, err
		}
		if n < cleanupBatchSize {
			return total, nil
		}
	}
}
