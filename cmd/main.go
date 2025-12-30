package main

import (
	"net/http"

	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()

	defer logger.Sync()

	httpMux := routes()

	srv := http.Server{
		Addr:    ":8080",
		Handler: httpMux,
	}

	logger.Info("Starting the e-commerce application...")

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("Server failed to start", zap.Error(err))
	}
}
