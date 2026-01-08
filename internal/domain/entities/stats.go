package entities

import "time"

type Stats struct {
	ShortURLID string
	Clicks     int64
	LastSeenAt *time.Time
}
