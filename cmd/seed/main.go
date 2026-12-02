package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"kumparan/internal/config"
	"kumparan/internal/database"
	"kumparan/seed"
)

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatalf("seed database gagal : %v", err)
	}
}

func run() error {
	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	var script, pesan string
	var err error
	switch cmd {
	case "up":
		script, err = seed.Up()
		pesan = "seed berhasil dimasukkan"
	case "down":
		script, err = seed.Down()
		pesan = "seed berhasil dihapus"
	default:
		return fmt.Errorf("command seed %q tidak valid, pilihannya: up, down", cmd)
	}
	if err != nil {
		return err
	}
	if script == "" {
		return errors.New("script seed kosong")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx := context.Background()
	db, err := database.NewPostgres(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer db.Close()

	if _, err := db.ExecContext(ctx, script); err != nil {
		return err
	}

	fmt.Println(pesan)
	return nil
}
