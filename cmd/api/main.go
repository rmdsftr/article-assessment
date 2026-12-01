package main

import (
	"context"
	"kumparan/internal/config"
	"kumparan/internal/database"
	"kumparan/internal/server"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("fatal: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.NewPostgres(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer db.Close()

	log.Println("berhasil terhubung ke database")
	return server.Run(ctx, server.New(cfg.Server, server.Routes(db)), cfg.Server.ShutdownTimeout)
}
