package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"gcmon/internal/server"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP server address")
	gcPercent := flag.Int("gc-percent", 100, "initial GC percentage")
	flag.Parse()

	debug.SetGCPercent(*gcPercent)

	logger := log.New(os.Stdout, "", log.LstdFlags)
	srv := &http.Server{
		Addr:    *addr,
		Handler: server.New(logger, *gcPercent),
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Printf("server started on %s", *addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Printf("shutdown error: %v", err)
	}
}
