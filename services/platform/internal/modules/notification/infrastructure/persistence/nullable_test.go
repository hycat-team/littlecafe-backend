package persistence

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNullableHelpers(t *testing.T) {
	value := "value"
	if got := nullableString(&value); got != value {
		t.Fatalf("nullableString = %v", got)
	}
	if got := nullableString(nil); got != nil {
		t.Fatalf("nullableString(nil) = %v", got)
	}

	id := uuid.New()
	if got := nullableUUID(&id); got != id {
		t.Fatalf("nullableUUID = %v", got)
	}
	if got := nullableUUID(nil); got != nil {
		t.Fatalf("nullableUUID(nil) = %v", got)
	}

	now := time.Now().UTC()
	if got := nullableTime(&now); got != now {
		t.Fatalf("nullableTime = %v", got)
	}
	if got := nullableTime(nil); got != nil {
		t.Fatalf("nullableTime(nil) = %v", got)
	}
}
