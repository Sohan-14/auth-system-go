package usecase

import (
	"context"
	"errors"
	"fmt"
)

const cleanupBatchSize = 1000

// CleanupTarget names one kind of expired data to remove.
type CleanupTarget struct {
	Name    string
	Deleter ExpiredDeleter
}

// ExpiredDeleter removes expired rows, up to limit per call, and returns how many.
type ExpiredDeleter interface {
	DeleteExpired(ctx context.Context, limit int) (int64, error)
}

// Cleanup deletes expired rows from every target.
type Cleanup struct {
	targets []CleanupTarget
}

// NewCleanup build Cleanup
func NewCleanup(targets ...CleanupTarget) *Cleanup {
	return &Cleanup{targets: targets}
}

// Clean runs every target in batches until none are left. A failing target
// does not stop the others. It returns the number removed per target name and
// the joined errors.
func (cleanup *Cleanup) Clean(ctx context.Context) (map[string]int64, error) {
	removed := make(map[string]int64, len(cleanup.targets))
	var errs []error

	for _, target := range cleanup.targets {
		n, err := deleteAllExpired(ctx, target.Deleter)
		removed[target.Name] = n
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", target.Name, err))
		}
	}
	return removed, errors.Join(errs...)
}

func deleteAllExpired(ctx context.Context, d ExpiredDeleter) (int64, error) {
	var total int64
	for {
		n, err := d.DeleteExpired(ctx, cleanupBatchSize)
		total += n
		if err != nil {
			return total, err
		}
		if n < cleanupBatchSize {
			return total, nil
		}
	}
}
