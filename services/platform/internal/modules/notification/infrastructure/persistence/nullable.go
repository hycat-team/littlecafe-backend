package persistence

import (
	"time"

	"github.com/google/uuid"
)

// nullableString maps an optional Go pointer to a SQL NULL/value argument.
func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

// nullableUUID maps an optional Go pointer to a SQL NULL/value argument.
func nullableUUID(value *uuid.UUID) any {
	if value == nil {
		return nil
	}
	return *value
}

// nullableTime maps an optional Go pointer to a SQL NULL/value argument.
func nullableTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return *value
}
