package analysisapp

import (
	"strconv"

	"finance-ai-agent/backend/internal/domain/market"
)

type StockAnalysis struct {
	Symbol      string   `json:"symbol"`
	Summary     string   `json:"summary"`
	Risks       []string `json:"risks"`
	DataQuality string   `json:"dataQuality"`
	Disclaimer  string   `json:"disclaimer"`
}

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) AnalyzeStock(quote market.Quote) StockAnalysis {
	direction := market.Direction(quote.ChangePercent)
	return StockAnalysis{
		Symbol: quote.Symbol,
		Summary: "Mock AI analysis: " + quote.Name + " is showing a " + direction +
			" short-term move. The current mock price is " + strconv.FormatFloat(quote.Price, 'f', 2, 64) +
			", with volume context reserved for the real market data provider.",
		Risks: []string{
			"Market data is mocked in the MVP scaffold.",
			"AI output is explanatory only and is not investment advice.",
		},
		DataQuality: "mock",
		Disclaimer:  "For education and engineering practice only.",
	}
}

