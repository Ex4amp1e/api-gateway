package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Ex4amp1e/api-gateway/internal/config"
	"github.com/Ex4amp1e/api-gateway/internal/transport"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg := config.Config{}
	if err := cfg.Process(); err != nil {
		log.Fatal(err)
	}
	log.Printf("Config: %#v", cfg)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(cfg.GatewayTimeout))

	r.Route("/chat/{chatId}", func(r chi.Router) {
		r.Get("/summary", transport.ChatSummaryHandler)
	})

	server := &http.Server{
		Addr:              net.JoinHostPort("localhost", cfg.ListenOn),
		Handler:           r,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
	}

	go func() {
		log.Printf("HTTP-server is started on port: %s\n", cfg.ListenOn)
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Failed to start HTTP-server: %v\n", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down HTTP-server..")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	err := server.Shutdown(ctx)
	if err != nil {
		log.Printf("Failed to shutdown HTTP-server: %v\n", err)
	}

	log.Println("HTTP-server has been stopped")
}
