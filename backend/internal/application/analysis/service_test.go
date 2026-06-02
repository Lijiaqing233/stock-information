package analysisapp

import (
	"strings"
	"testing"

	"finance-ai-agent/backend/internal/domain/market"
)

func TestAnalyzeStockIncludesDirectionAndDisclaimer(t *testing.T) {
	service := NewService()

	got := service.AnalyzeStock(market.Quote{
		Symbol:        "AAPL",
		Name:          "Apple Inc.",
		Price:         214.32,
		ChangePercent: 1.03,
	})

	if got.Symbol != "AAPL" {
		t.Fatalf("expected AAPL, got %s", got.Symbol)
	}
	if !strings.Contains(got.Summary, "positive") {
		t.Fatalf("expected positive direction in summary, got %s", got.Summary)
	}
	if got.Disclaimer == "" {
		t.Fatal("expected disclaimer")
	}
}

