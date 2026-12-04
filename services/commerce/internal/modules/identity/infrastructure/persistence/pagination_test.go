package persistence

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestNormalizeCursorLimit(t *testing.T) {
	cases := map[int]int{
		0:   20,
		-1:  20,
		1:   1,
		50:  50,
		100: 100,
		101: 100,
	}
	for input, want := range cases {
		if got := normalizeCursorLimit(input); got != want {
			t.Fatalf("normalizeCursorLimit(%d) = %d, want %d", input, got, want)
		}
	}
}

func TestCreatedAtCursorRoundTrip(t *testing.T) {
	createdAt := time.Date(2026, time.December, 4, 10, 0, 0, 123456789, time.UTC)
	id := uuid.New()
	cursor := nextCreatedAtCursor(createdAt, id)
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		t.Fatalf("decode cursor: %v", err)
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 || parts[1] != id.String() {
		t.Fatalf("cursor payload = %q", raw)
	}
	parsed, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil || !parsed.Equal(createdAt) {
		t.Fatalf("cursor timestamp = %v/%v", parsed, err)
	}
}

func TestApplyCreatedAtCursorRejectsInvalidPayload(t *testing.T) {
	db := &gorm.DB{}
	if got, err := applyCreatedAtCursor(db, "", "created_at", "id"); err != nil || got != db {
		t.Fatalf("empty cursor = %v/%v", got, err)
	}

	cases := []string{
		base64.RawURLEncoding.EncodeToString([]byte("no-separator")),
		base64.RawURLEncoding.EncodeToString([]byte("not-a-time|" + uuid.NewString())),
		base64.RawURLEncoding.EncodeToString([]byte(time.Now().UTC().Format(time.RFC3339Nano) + "|not-a-uuid")),
	}
	for _, cursor := range cases {
		if _, err := applyCreatedAtCursor(db, cursor, "created_at", "id"); err == nil {
			t.Fatalf("cursor %q must be rejected", cursor)
		}
	}
	if _, err := applyCreatedAtCursor(db, "!!!not-base64!!!", "created_at", "id"); err == nil {
		t.Fatal("invalid base64 must be rejected")
	}
}
