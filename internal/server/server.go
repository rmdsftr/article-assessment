package server

import (
	"context"
	"errors"
	"fmt"
	"kumparan/internal/config"
	"log"
	"net/http"
	"time"
)

func New(cfg config.Server, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           h,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
}

func Run(ctx context.Context, sv *http.Server, sdt time.Duration) error {
	listenErr := make(chan error, 1)

	go func() {
		log.Printf("server is listening: %s", sv.Addr)

		err := sv.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		listenErr <- err
	}()

	select {
	case err := <-listenErr:
		if err != nil {
			return fmt.Errorf("server: listen %w", err)
		}
		return nil
	case <-ctx.Done():
		log.Println("menutup koneksi")

		shut, cancel := context.WithTimeout(context.Background(), sdt)
		defer cancel()

		if err := sv.Shutdown(shut); err != nil {
			return fmt.Errorf("server: shutdown %w", err)
		}

		if err := <-listenErr; err != nil {
			return fmt.Errorf("server: listen %w", err)
		}

		log.Println("server dihentikan")
		return nil
	}
}
