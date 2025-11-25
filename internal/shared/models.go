package shared

import "time"

// Timestamps holds created_at and updated_at fields for database models.
type Timestamps struct {
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// NewTimestamps creates Timestamps with current UTC time.
func NewTimestamps() Timestamps {
	now := time.Now().UTC()
	return Timestamps{
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Touch updates the UpdatedAt field to current UTC time.
func (t *Timestamps) Touch() {
	t.UpdatedAt = time.Now().UTC()
}

// UTCNow returns the current time in UTC.
func UTCNow() time.Time {
	return time.Now().UTC()
}

// FormatISO formats a time as ISO 8601 string.
func FormatISO(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// ParseISO parses an ISO 8601 string to time.Time.
func ParseISO(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}
