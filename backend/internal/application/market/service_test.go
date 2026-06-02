package marketapp

import "testing"

func TestGetQuoteNormalizesSymbol(t *testing.T) {
	service := NewService()

	quote, err := service.GetQuote(" aapl ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quote.Symbol != "AAPL" {
		t.Fatalf("expected AAPL, got %s", quote.Symbol)
	}
}

func TestGetQuoteReturnsNotFound(t *testing.T) {
	service := NewService()

	_, err := service.GetQuote("NOPE")
	if err != ErrQuoteNotFound {
		t.Fatalf("expected ErrQuoteNotFound, got %v", err)
	}
}

func TestCandlesRequiresKnownSymbol(t *testing.T) {
	service := NewService()

	_, err := service.Candles("NOPE")
	if err != ErrQuoteNotFound {
		t.Fatalf("expected ErrQuoteNotFound, got %v", err)
	}
}

func TestCandlesReturnsThirtyRows(t *testing.T) {
	service := NewService()

	candles, err := service.Candles("AAPL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(candles) != 30 {
		t.Fatalf("expected 30 candles, got %d", len(candles))
	}
}

