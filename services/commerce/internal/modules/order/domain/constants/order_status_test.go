package constants

import "testing"

func TestOrderStatusTransitions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		status      OrderStatus
		valid       bool
		canCancel   bool
		canPrepare  bool
		canServe    bool
		canComplete bool
		terminal    bool
	}{
		{"pending", OrderStatusPendingPayment, true, true, false, false, false, false},
		{"paid", OrderStatusPaid, true, true, true, false, false, false},
		{"preparing", OrderStatusPreparing, true, false, false, true, false, false},
		{"served", OrderStatusServed, true, false, false, false, true, false},
		{"completed", OrderStatusCompleted, true, false, false, false, false, true},
		{"cancelled", OrderStatusCancelled, true, false, false, false, false, true},
		{"refunded", OrderStatusRefunded, true, false, false, false, false, true},
		{"unknown", OrderStatus("UNKNOWN"), false, false, false, false, false, false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.status.IsValid(); got != tc.valid {
				t.Fatalf("IsValid() = %v, want %v", got, tc.valid)
			}
			if got := tc.status.CanCancel(); got != tc.canCancel {
				t.Fatalf("CanCancel() = %v, want %v", got, tc.canCancel)
			}
			if got := tc.status.CanPrepare(); got != tc.canPrepare {
				t.Fatalf("CanPrepare() = %v, want %v", got, tc.canPrepare)
			}
			if got := tc.status.CanServe(); got != tc.canServe {
				t.Fatalf("CanServe() = %v, want %v", got, tc.canServe)
			}
			if got := tc.status.CanComplete(); got != tc.canComplete {
				t.Fatalf("CanComplete() = %v, want %v", got, tc.canComplete)
			}
			if got := tc.status.IsTerminal(); got != tc.terminal {
				t.Fatalf("IsTerminal() = %v, want %v", got, tc.terminal)
			}
		})
	}
}
