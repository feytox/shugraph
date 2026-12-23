package domain

import "errors"

var (
	ErrGraphAPIUnavailable = errors.New("graph-api is unavailable")
	ErrOperationInProgress = errors.New("scenario or data cleanup is in progress")
)
