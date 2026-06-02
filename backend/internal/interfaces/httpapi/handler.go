package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	analysisapp "finance-ai-agent/backend/internal/application/analysis"
	marketapp "finance-ai-agent/backend/internal/application/market"
)

type Handler struct {
	marketService   *marketapp.Service
	analysisService *analysisapp.Service
}

type AIAnalysisRequest struct {
	Symbol string `json:"symbol"`
}

func NewHandler(marketService *marketapp.Service, analysisService *analysisapp.Service) *Handler {
	return &Handler{
		marketService:   marketService,
		analysisService: analysisService,
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("GET /api/v1/markets/overview", h.marketOverview)
	mux.HandleFunc("GET /api/v1/stocks/", h.stock)
	mux.HandleFunc("POST /api/v1/ai/analyze-stock", h.analyzeStock)
	mux.HandleFunc("POST /api/v1/ai/market-summary", h.marketSummary)
	return cors(mux)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "backend"})
}

func (h *Handler) marketOverview(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"market":    "US",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"items":     h.marketService.Overview(),
	})
}

func (h *Handler) stock(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/stocks/"), "/")
	symbol := strings.ToUpper(parts[0])
	if symbol == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "symbol is required"})
		return
	}

	if len(parts) > 1 && parts[1] == "candles" {
		candles, err := h.marketService.Candles(symbol)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"symbol":  symbol,
			"candles": candles,
		})
		return
	}

	quote, err := h.marketService.GetQuote(symbol)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, quote)
}

func (h *Handler) analyzeStock(w http.ResponseWriter, r *http.Request) {
	var req AIAnalysisRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	quote, err := h.marketService.GetQuote(req.Symbol)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.analysisService.AnalyzeStock(quote))
}

func (h *Handler) marketSummary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"title": "Mock US Market Summary",
		"summary": "Large-cap technology and insurance-related names are mixed in this mock dataset. The next engineering step is to replace static quotes with a provider adapter and cache layer.",
		"risks": []string{
			"Static mock data cannot describe real market conditions.",
			"Financial interpretation should be tied to timestamped source data.",
		},
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func writeDomainError(w http.ResponseWriter, err error) {
	if errors.Is(err, marketapp.ErrQuoteNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "stock not found"})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write response: %v", err)
	}
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

