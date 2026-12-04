package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/jturaj1/go-shortener/internal/config"
	"github.com/jturaj1/go-shortener/internal/db"
	"github.com/jturaj1/go-shortener/internal/server"
)

func main() {
	// load config
	// db conn
	// new stores
	// new handlers
	// cors
	// routes
	// serve

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return server.Run(ctx, server.New(cfg.Addr, mux))
}
