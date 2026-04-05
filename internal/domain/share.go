package domain

import "time"

type Share struct {
	Token        string
	RelativePath string
	ExpiresAt    time.Time
}

func (s Share) Expired(now time.Time) bool {
	return !s.ExpiresAt.IsZero() && !s.ExpiresAt.After(now)
}
