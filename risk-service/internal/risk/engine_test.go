package risk

import (
	"errors"
	"testing"
)

func TestEngineAssess(t *testing.T) {
	engine := NewEngine(100000)

	tests := []struct {
		name    string
		payment Payment
		want    Decision
		wantErr bool
	}{
		{"valid payment", Payment{"p1", "a1", 5000, "EUR"}, Approved, false},
		{"unsupported currency", Payment{"p2", "a1", 5000, "USD"}, Rejected, false},
		{"above threshold", Payment{"p3", "a1", 100001, "EUR"}, Rejected, false},
		{"exact threshold", Payment{"p4", "a1", 100000, "EUR"}, Approved, false},
		{"negative amount", Payment{"p5", "a1", -100, "EUR"}, "", true},
		{"zero amount", Payment{"p6", "a1", 0, "EUR"}, "", true},
		{"missing payment ID", Payment{"", "a1", 5000, "EUR"}, "", true},
		{"missing account ID", Payment{"p7", "", 5000, "EUR"}, "", true},
		{"blank payment ID", Payment{"  ", "a1", 5000, "EUR"}, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := engine.Assess(tt.payment)

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidPayment) {
					t.Fatalf("expected invalid payment error, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.Decision != tt.want {
				t.Errorf("expected %s, got %s", tt.want, result.Decision)
			}
		})
	}
}
