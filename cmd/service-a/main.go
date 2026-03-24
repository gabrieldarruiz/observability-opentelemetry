package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"observability-opentelemetry/internal/common"
	"observability-opentelemetry/internal/otelx"
	"observability-opentelemetry/internal/servicea"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	ctx := context.Background()

	shutdown, err := otelx.Init(ctx, "service-a", common.GetEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4318"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = shutdown(context.Background())
	}()

	client := &http.Client{
		Timeout:   15 * time.Second,
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	handler := servicea.NewHandler(client, common.GetEnv("SERVICE_B_URL", "http://service-b:8081/weather"))

	server := &http.Server{
		Addr:    ":" + common.GetEnv("PORT", "8080"),
		Handler: otelhttp.NewHandler(handler.Routes(), "service-a-http"),
	}

	log.Fatal(server.ListenAndServe())
}
