// Command server is the composition root: it loads config, opens the pool, runs
// migrations, constructs repositories -> services -> handlers, and starts the
// HTTP server. Dependencies are wired explicitly here and injected downward;
// nothing reaches into a global.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/sherpalden/tbs/backend/internal/booking"
	"github.com/sherpalden/tbs/backend/internal/catalog"
	"github.com/sherpalden/tbs/backend/internal/config"
	"github.com/sherpalden/tbs/backend/internal/httpapi"
	"github.com/sherpalden/tbs/backend/internal/payment"
	"github.com/sherpalden/tbs/backend/internal/store"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.Load()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer st.Close()

	if err := store.Migrate(ctx, st); err != nil {
		return err
	}

	// Wire dependencies: store -> repositories -> services -> handlers.
	catalogSvc := catalog.NewService(st, catalog.NewRepository())
	bookingSvc := booking.NewService(st, booking.NewRepository(), payment.NewMock(cfg.PaymentDeclineOverCents))
	router := httpapi.NewRouter(catalogSvc, bookingSvc)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("listening on %s", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
