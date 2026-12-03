package domain

import "time"

type EventScheduler interface {
	Schedule(eventID string, delay time.Duration)
	Cancel(eventID string)
}
