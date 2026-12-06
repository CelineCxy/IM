package model

import "time"

type RefreshSession struct {
	ID        string
	UserID    int64
	ExpiresAt time.Time
}
