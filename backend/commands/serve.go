package commands

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"

	"app/database/migrations"
	"app/services"
)

// ServeBoard keeps the HTTP API and the gRPC lab in one container.
// Laravel owns the process signals and closes the application after Run.
type ServeBoard struct{}

func (*ServeBoard) Name() string        { return "board:serve" }
func (*ServeBoard) Description() string { return "Migrate PostgreSQL and serve HTTP and gRPC" }
func (*ServeBoard) LongRunning() bool   { return true }
func (*ServeBoard) WithTicks() bool     { return true }

func (*ServeBoard) Run(ctx context.Context, c *console.Console) error {
	cfg := config.From(ctx)
	local := cfg.App.Env == config.Local || cfg.App.Env == config.Testing
	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	err := migrations.Migrate(initCtx)
	cancel()
	if err != nil {
		return errors.New("PostgreSQL migration or checksum verification failed")
	}

	httpListener, err := newHTTPListener(cfg.Server.Host, strconv.Itoa(cfg.Server.Port))
	if err != nil {
		return err
	}
	defer closeListener(httpListener)

	svc := services.From(ctx)
	grpcListener, err := newGRPCListener(cfg.Server.Host, svc.GRPCPort, local)
	if err != nil {
		return err
	}
	defer closeListener(grpcListener)

	httpServer := &http.Server{
		Handler:           svc.HTTP,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 << 10,
		ReadHeaderTimeout: 5 * time.Second,
	}
	grpcServer := newGRPCServer(local)
	c.Infof("Serving HTTP on %s and gRPC on %s", httpListener.Addr(), grpcListener.Addr())
	results := startServers(httpServer, httpListener, grpcServer, grpcListener)
	serveErr := waitForShutdown(ctx, results)

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancelShutdown()
	return errors.Join(serveErr, shutdownServers(shutdownCtx, httpServer, grpcServer))
}

func closeListener(listener net.Listener) {
	if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		log.Printf("close listener %s: %v", listener.Addr(), err)
	}
}
