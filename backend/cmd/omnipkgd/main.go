package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"omnipkg/backend/internal/api"
)

func main() {
	addr := envOr("OMNIPKGD_ADDR", "127.0.0.1:9761")
	devCORS := envOr("OMNIPKGD_DEV_CORS", "1") == "1"
	helperPath := envOr("OMNIPKGD_HELPER_PATH", "omnipkg-helper")
	usePkexec := envOr("OMNIPKGD_USE_PKEXEC", "1") == "1"

	srv, err := api.NewServer(api.Config{
		Addr:       addr,
		DevCORS:    devCORS,
		HelperPath: helperPath,
		UsePkexec:  usePkexec,
	})
	if err != nil {
		log.Fatalf("init server: %v", err)
	}

	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("omnipkgd listening on http://%s", addr)
		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("listen: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
