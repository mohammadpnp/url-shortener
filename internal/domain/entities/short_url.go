package entities

import "time"

type ShortURL struct {
	ID        string
	Code      string
	Original  string
	OwnerID   string
	CreatedAt time.Time
	ExpiresAt *time.Time
}
