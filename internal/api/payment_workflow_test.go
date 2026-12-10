package api

import "testing"

func TestCanTransitionPayment(t *testing.T) {
	tests := []struct {
		name     string
		from     string
		to       string
		expected bool
	}{
		{"reported to review", "reportado", "en_revision", true},
		{"reported to confirmed", "reportado", "confirmado", true},
		{"review to rejected", "en_revision", "rechazado", true},
		{"confirmed cannot be reverted without compensation", "confirmado", "revertido", false},
		{"rejected is terminal", "rechazado", "en_revision", false},
		{"same status is not a transition", "reportado", "reportado", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := canTransitionPayment(test.from, test.to); got != test.expected {
				t.Fatalf("canTransitionPayment(%q, %q) = %t, want %t", test.from, test.to, got, test.expected)
			}
		})
	}
}
