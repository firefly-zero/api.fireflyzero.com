package lib

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/firefly-zero/api.fireflyzero.com/lib/db"
	"github.com/firefly-zero/api.fireflyzero.com/lib/installer"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shared"
	"github.com/getsentry/sentry-go"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jellydator/ttlcache/v3"
	"github.com/rs/cors"
	"github.com/stripe/stripe-go/v84"
)

func Run() error {
	config := shared.Config{}
	err := config.ParseEnv(os.Environ())
	if err != nil {
		return fmt.Errorf("read config: %v", err)
	}

	// Setup logging.
	if config.SentryDSN != "" {
		err = sentry.Init(sentry.ClientOptions{
			Dsn:              config.SentryDSN,
			Debug:            config.Debug,
			AttachStacktrace: true,
			Release:          config.BuildTime,
			Environment:      config.Env,
		})
		if err != nil {
			return fmt.Errorf("setup Sentry: %v", err)
		}
	}
	logHandler := NewLogHandler(config)
	logger := slog.New(logHandler)

	// Setup DB connection.
	pgxConf, err := pgxpool.ParseConfig(config.PostgresURL)
	if err != nil {
		return fmt.Errorf("parse PostgreSQL URL: %v", err)
	}
	dbpool, err := pgxpool.NewWithConfig(context.Background(), pgxConf)
	if err != nil {
		return fmt.Errorf("create connection pool: %v", err)
	}
	defer dbpool.Close()
	queries := db.New(dbpool)

	cache := ttlcache.New(
		ttlcache.WithCapacity[string, any](10_000),
		ttlcache.WithTTL[string, any](10*time.Minute),
	)
	go cache.Start()
	defer cache.Stop()

	httpServer := setup(
		config,
		logger,
		cache,
		queries,
	)

	// Graceful shutdown.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	go func() {
		<-ctx.Done()
		logger.Info("draining HTTP connections...")
		subCtx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
		defer cancel()
		err := httpServer.Shutdown(subCtx)
		if err != nil {
			logger.Error("HTTP server shutdown error", "error", err)
		}
	}()

	return httpServer.ListenAndServe()
}

func setup(
	config shared.Config,
	logger *slog.Logger,
	cache Cache,
	queries *db.Queries,
) *http.Server {
	if config.Debug {
		logger.Warn("running in debug mode!")
	}
	server := Server{
		Logger:  logger,
		Config:  config,
		KeyFunc: shared.NewKeyFunc(context.Background(), config),
		Clock:   time.Now,
		Cache:   cache,
		Devices: installer.NewDevices(),
		Queries: queries,
	}
	if config.StripeKey != "" {
		server.Stripe = stripe.NewClient(config.StripeKey)
	}
	mux := http.NewServeMux()
	server.RegisterEndpoints(mux)

	// setup CORS
	corsConfig := cors.Options{
		AllowedMethods:      []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:      []string{"*"},
		AllowCredentials:    true,
		MaxAge:              3600, // 1 hour
		AllowPrivateNetwork: config.Debug,
	}
	if !config.Debug {
		corsConfig.AllowedOrigins = []string{"https://*.fireflyzero.com"}
	}
	cors := cors.New(corsConfig)
	handler := cors.Handler(mux)

	httpServer := &http.Server{
		Handler:           handler,
		Addr:              fmt.Sprintf(":%d", config.Port),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    10 * 1024,
	}
	server.Logger.Info(
		"listening",
		"addr", httpServer.Addr,
		"build_time", config.BuildTime,
	)
	return httpServer
}
