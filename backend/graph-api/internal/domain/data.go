package domain

import (
	"errors"
	"time"
)

var ErrInvalidCleanupPeriod = errors.New("cleanup period start must be before end")

type CleanupPeriod struct {
	From *time.Time
	To   *time.Time
}

func (p CleanupPeriod) Validate() error {
	if p.From != nil && p.To != nil && !p.From.Before(*p.To) {
		return ErrInvalidCleanupPeriod
	}

	return nil
}

type DataCleanupResult struct {
	DeletedGroups int64
	DeletedEvents int64
}
