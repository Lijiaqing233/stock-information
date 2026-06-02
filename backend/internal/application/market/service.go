package marketapp

import (
	"errors"
	"time"

	"finance-ai-agent/backend/internal/domain/market"
)

var ErrQuoteNotFound = errors.New("quote not found")

type Service struct {
	quotes map[string]market.Quote
}

func NewService() *Service {
	return &Service{
		quotes: map[string]market.Quote{
			"AAPL":  {Symbol: "AAPL", Name: "Apple Inc.", Market: "US", Price: 214.32, Change: 2.18, ChangePercent: 1.03, Volume: 59320000},
			"MSFT":  {Symbol: "MSFT", Name: "Microsoft Corporation", Market: "US", Price: 486.11, Change: -1.44, ChangePercent: -0.30, Volume: 24100000},
			"BRK.B": {Symbol: "BRK.B", Name: "Berkshire Hathaway Inc.", Market: "US", Price: 512.04, Change: 3.84, ChangePercent: 0.76, Volume: 3890000},
			"CB":    {Symbol: "CB", Name: "Chubb Limited", Market: "US", Price: 281.73, Change: 1.12, ChangePercent: 0.40, Volume: 1420000},
			"UNH":   {Symbol: "UNH", Name: "UnitedHealth Group", Market: "US", Price: 537.88, Change: -4.21, ChangePercent: -0.78, Volume: 3210000},
		},
	}
}

func (s *Service) Overview() []market.Quote {
	items := make([]market.Quote, 0, len(s.quotes))
	for _, quote := range s.quotes {
		items = append(items, quote)
	}
	return items
}

func (s *Service) GetQuote(symbol string) (market.Quote, error) {
	quote, ok := s.quotes[market.NormalizeSymbol(symbol)]
	if !ok {
		return market.Quote{}, ErrQuoteNotFound
	}
	return quote, nil
}

func (s *Service) Candles(symbol string) ([]market.Candle, error) {
	normalized := market.NormalizeSymbol(symbol)
	if _, err := s.GetQuote(normalized); err != nil {
		return nil, err
	}

	base := 100.0 + float64(len(normalized))*12
	candles := make([]market.Candle, 0, 30)
	now := time.Now().UTC()
	for i := 29; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		step := float64(30 - i)
		open := base + step*0.7
		close := open + float64((30-i)%5-2)*0.8
		high := max(open, close) + 1.4
		low := min(open, close) - 1.2
		candles = append(candles, market.Candle{
			Time:   day.Format("2006-01-02"),
			Open:   round2(open),
			High:   round2(high),
			Low:    round2(low),
			Close:  round2(close),
			Volume: int64(1000000 + (30-i)*83000),
		})
	}
	return candles, nil
}

func round2(v float64) float64 {
	return float64(int(v*100)) / 100
}

