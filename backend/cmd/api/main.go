package main

import (
	"log"
	"net/http"
	"time"

	analysisapp "finance-ai-agent/backend/internal/application/analysis"
	marketapp "finance-ai-agent/backend/internal/application/market"
	"finance-ai-agent/backend/internal/interfaces/httpapi"
)

func main() {
	marketService := marketapp.NewService()
	analysisService := analysisapp.NewService()
	handler := httpapi.NewHandler(marketService, analysisService)
	server := &http.Server{
		Addr:         ":8080",
		Handler:      handler.Routes(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("backend listening on http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
