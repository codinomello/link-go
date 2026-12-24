package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/codinomello/link-go/internal/handler"
)

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)
	return mux
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	server := &http.Server{
		Addr:    ":8080",
		Handler: newMux(),
	}

	logger.Info("starting HTTP server", "address", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		logger.Error("HTTP server stopped", "error", err)
		os.Exit(1)
	}
}
