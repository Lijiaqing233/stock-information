package market

import "testing"

func TestNormalizeSymbol(t *testing.T) {
	got := NormalizeSymbol(" aapl ")
	if got != "AAPL" {
		t.Fatalf("expected AAPL, got %s", got)
	}
}

func TestDirection(t *testing.T) {
	tests := []struct {
		name          string
		changePercent float64
		want          string
	}{
		{name: "positive", changePercent: 0.51, want: "positive"},
		{name: "negative", changePercent: -0.51, want: "negative"},
		{name: "sideways upper boundary", changePercent: 0.50, want: "sideways"},
		{name: "sideways lower boundary", changePercent: -0.50, want: "sideways"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Direction(tt.changePercent); got != tt.want {
				t.Fatalf("expected %s, got %s", tt.want, got)
			}
		})
	}
}

