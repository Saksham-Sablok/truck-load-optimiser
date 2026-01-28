package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/smartload/load-optimizer/internal/api"
	"github.com/smartload/load-optimizer/internal/middleware"
	"github.com/smartload/load-optimizer/internal/optimizer"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	opt := optimizer.New()
	handler := api.NewHandler(opt)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/load-optimizer/optimize", handler.Optimize)
	mux.HandleFunc("GET /healthz", handler.HealthCheck)

	// Apply middleware
	var h http.Handler = mux
	h = middleware.Recovery(h)
	h = middleware.Logging(h)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      h,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Printf("Server starting on port %s", port)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
	log.Println("Server stopped")
}
