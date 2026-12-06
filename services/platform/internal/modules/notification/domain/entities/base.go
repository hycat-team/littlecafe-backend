package entities

import (
	"time"

	"github.com/google/uuid"
)

// newID returns the UUIDv7 identifier used by every new Notification entity.
func newID() (uuid.UUID, error) {
	return uuid.NewV7()
}

// nowUTC returns the current timestamp in UTC. PostgreSQL stores it as
// TIMESTAMPTZ; the business calendar is applied at the presentation layer.
func nowUTC() time.Time {
	return time.Now().UTC()
}
