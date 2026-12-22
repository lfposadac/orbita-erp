// Comando seed crea la empresa de demostración.
//
//	go run ./cmd/seed            # crea la demo si no existe
//	go run ./cmd/seed -reset     # la borra y la vuelve a crear
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	"orbita/internal/demo"
	"orbita/internal/platform/config"
	"orbita/internal/platform/database"
	"orbita/internal/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	reset := flag.Bool("reset", false, "borra la empresa demo y la vuelve a crear")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := database.Open(ctx, cfg.DatabaseURL, database.Options{StatementTimeout: cfg.DBStatementTimeout})
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}
	exists, err := demo.Exists(ctx, pool)
	if err != nil {
		return err
	}
	if exists && !*reset {
		fmt.Println("La empresa demo ya existe. Usa -reset para recrearla.")
		return nil
	}
	cfg.AllowSignup = true // el seed se registra por la API
	cfg.AIBaseURL = ""
	h := server.New(cfg, pool, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	if err := demo.Reset(ctx, pool, h); err != nil {
		return err
	}
	fmt.Printf("Demo lista.\n  Usuario: %s\n  Clave:   %s\n", demo.Email, demo.Password)
	return nil
}
