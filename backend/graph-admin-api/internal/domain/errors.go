package domain

import "errors"

var (
	ErrGraphAPIUnavailable = errors.New("graph-api is unavailable")
	ErrScenarioRunning     = errors.New("scenario is already running")
)
