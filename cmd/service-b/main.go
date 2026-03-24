package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"observability-opentelemetry/internal/common"
	"observability-opentelemetry/internal/otelx"
	"observability-opentelemetry/internal/serviceb"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	ctx := context.Background()

	shutdown, err := otelx.Init(ctx, "service-b", common.GetEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4318"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = shutdown(context.Background())
	}()

	client := &http.Client{
		Timeout:   20 * time.Second,
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	service := serviceb.NewService(
		client,
		common.GetEnv("VIACEP_BASE_URL", "https://viacep.com.br"),
		common.GetEnv("GEOCODING_BASE_URL", "https://geocoding-api.open-meteo.com"),
		common.GetEnv("WEATHER_BASE_URL", "https://api.open-meteo.com"),
	)
	handler := serviceb.NewHandler(service)

	server := &http.Server{
		Addr:    ":" + common.GetEnv("PORT", "8081"),
		Handler: otelhttp.NewHandler(handler.Routes(), "service-b-http"),
	}

	log.Fatal(server.ListenAndServe())
}
