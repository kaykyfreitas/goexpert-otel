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

	"github.com/kaykyfreitas/goexpert-otel/configs"
	appotel "github.com/kaykyfreitas/goexpert-otel/internal/otel"
	"github.com/kaykyfreitas/goexpert-otel/internal/serviceb"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	cfg := configs.Load()
	if cfg.HTTPPort == "" {
		cfg.HTTPPort = "8081"
	}
	if cfg.OTELServiceName == "" {
		cfg.OTELServiceName = "service-b"
	}
	if cfg.WeatherAPIKey == "" {
		log.Fatal("WEATHER_API_KEY is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdown, err := appotel.Init(ctx, cfg.OTELServiceName, cfg.OTELExporterOTLPEndpoint)
	if err != nil {
		log.Fatalf("otel: %v", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdown(shutdownCtx); err != nil {
			log.Printf("otel shutdown: %v", err)
		}
	}()

	httpClient := &http.Client{
		Timeout:   10 * time.Second,
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}
	handler := serviceb.NewHandler(
		serviceb.NewViaCEP(httpClient),
		serviceb.NewWeatherAPI(cfg.WeatherAPIKey, httpClient),
	)

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           otelhttp.NewHandler(serviceb.NewMux(handler), "service-b"),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("service-b listening on :%s", cfg.HTTPPort)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
}
