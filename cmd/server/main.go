package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-primary-stack/internal/config"
	"go-primary-stack/internal/server"
)

func main() {
	cfg := config.FromEnvironment()
	app := server.New(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := app.Start(); err != nil {
			log.Printf("server stopped: %v", err)
		}
	}()

	log.Printf("service %q listening on %s", cfg.ServiceName, cfg.Address())

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
