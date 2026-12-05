package repositories

import "testing"

func TestInboxMessageTableName(t *testing.T) {
	if got := (InboxMessage{}).TableName(); got != "inbox_messages" {
		t.Fatalf("TableName = %q, want inbox_messages", got)
	}
}
