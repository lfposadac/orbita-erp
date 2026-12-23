// Comando api arranca el servidor HTTP de Órbita.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"orbita/internal/demo"
	"orbita/internal/modules/identity"
	"orbita/internal/platform/config"
	"orbita/internal/platform/database"
	"orbita/internal/platform/metrics"
	"orbita/internal/platform/session"
	"orbita/internal/server"
)

func main() {
	// -healthcheck permite que Docker verifique el contenedor sin shell ni curl (imagen distroless).
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		os.Exit(healthcheck())
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Open(ctx, cfg.DatabaseURL, database.Options{StatementTimeout: cfg.DBStatementTimeout})
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}
	// Retención: sesiones vencidas y bitácora antigua, al arrancar y cada 6 h.
	purge(ctx, pool, cfg.AuditRetentionDays, log)
	// La goroutine de purga se espera al apagar: si no, pool.Close podría
	// cerrar la base mientras borra.
	var bg sync.WaitGroup
	bg.Go(func() {
		t := time.NewTicker(6 * time.Hour)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				purge(ctx, pool, cfg.AuditRetentionDays, log)
			}
		}
	})

	if cfg.DemoMode {
		// El seed se registra por la API, así que usa una copia de la config con
		// registro habilitado y sin IA; el servidor público mantiene la suya.
		seedCfg := cfg
		seedCfg.AllowSignup, seedCfg.AIBaseURL = true, ""
		start := time.Now()
		if err := demo.Reset(ctx, pool, server.New(seedCfg, pool, log).Handler()); err != nil {
			return fmt.Errorf("modo demo: %w", err)
		}
		log.Info("empresa demo recreada", "email", demo.Email, "ms", time.Since(start).Milliseconds())
	}

	app := server.New(cfg, pool, log)
	var metricsSrv *http.Server
	if cfg.MetricsAddr != "" {
		m := metrics.New()
		m.RegisterPool(pool)
		app.WithMetrics(m)
		mux := http.NewServeMux()
		mux.Handle("GET /metrics", m.Handler())
		metricsSrv = &http.Server{Addr: cfg.MetricsAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second}
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      cfg.AITimeout + 15*time.Second, // el chat de IA puede tardar
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 2)
	if metricsSrv != nil {
		go func() {
			log.Info("métricas escuchando", "addr", cfg.MetricsAddr)
			if err := metricsSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- fmt.Errorf("servidor de métricas: %w", err)
			}
		}()
	}
	go func() {
		log.Info("api escuchando", "addr", cfg.Addr, "ai", cfg.AIEnabled(), "model", cfg.AIModel)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	log.Info("apagando…")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err = srv.Shutdown(shutdownCtx)
	if metricsSrv != nil {
		err = errors.Join(err, metricsSrv.Shutdown(shutdownCtx))
	}
	bg.Wait() // ctx ya está cancelado: la purga termina en cuanto ve ctx.Done()
	return err
}

// healthcheck consulta /api/health siempre en 127.0.0.1; de ADDR solo toma el puerto
// y lo valida como número, así el destino nunca lo controla una variable externa.
func healthcheck() int {
	port := 8080
	if _, p, err := net.SplitHostPort(os.Getenv("ADDR")); err == nil {
		if n, err := strconv.Atoi(p); err == nil && n > 0 && n < 65536 {
			port = n
		}
	}
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/health", port)) // #nosec G704 -- host fijo en loopback y puerto validado como entero
	if err != nil {
		return 1
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

// purge aplica la política de retención (docs/compliance/data-inventory.md).
func purge(ctx context.Context, pool *pgxpool.Pool, auditDays int, log *slog.Logger) {
	now := time.Now()
	if n, err := session.NewPGStore(pool).Prune(ctx, now); err != nil {
		log.Warn("no se pudieron purgar sesiones", "err", err)
	} else if n > 0 {
		log.Info("sesiones vencidas purgadas", "n", n)
	}
	if n, err := identity.PurgeAudit(ctx, pool, auditDays, now); err != nil {
		log.Warn("no se pudo purgar la bitácora", "err", err)
	} else if n > 0 {
		log.Info("eventos de bitácora purgados por retención", "n", n, "dias", auditDays)
	}
}
