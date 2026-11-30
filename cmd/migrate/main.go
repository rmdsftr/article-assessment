package main

import (
	"errors"
	"fmt"
	"kumparan/internal/config"
	"kumparan/migrations"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
)

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatalf("migrate database gagal : %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	m, err := migrations.New(cfg.DB.DSN())
	if err != nil {
		return err
	}
	defer m.Close()

	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	switch cmd {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	default:
		return fmt.Errorf("command migration tidak valid")
	}

	if errors.Is(err, migrate.ErrNoChange) {
		fmt.Println("schema tidak berubah")
		return nil
	}

	if err != nil {
		return err
	}

	v, _, verr := m.Version()
	if errors.Is(verr, migrate.ErrNilVersion) {
		fmt.Println("migrasi down berhasil, tidak ada versi terpasang")
		return nil
	}
	if verr != nil {
		return verr
	}
	fmt.Printf("migrasi %s berhasil, versi sekarang: %d\n", cmd, v)
	return nil
}
