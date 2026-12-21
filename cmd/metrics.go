package cmd

import (
	"context"
	"os"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
)

func initMetrics(ctx context.Context) (*sdkmetric.MeterProvider, metric.Int64Counter, error) {
	metricsHost := os.Getenv("METRICS_HOST")

	if metricsHost == "" {
		return nil, nil, nil
	}

	exporter, err := otlpmetricgrpc.New(
		ctx,
		otlpmetricgrpc.WithEndpoint(metricsHost),
		otlpmetricgrpc.WithInsecure(),
	)
	if err != nil {
		return nil, nil, err
	}

	res := resource.NewSchemaless(
		attribute.String("service.name", "kbot"),
		attribute.String("service.version", appVersion),
	)

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(
			sdkmetric.NewPeriodicReader(
				exporter,
				sdkmetric.WithInterval(10*time.Second),
			),
		),
	)

	meter := mp.Meter("kbot")

	counter, err := meter.Int64Counter(
		"kbot_hello_requests",
		metric.WithDescription("Number of received hello commands"),
	)
	if err != nil {
		_ = mp.Shutdown(ctx)
		return nil, nil, err
	}

	return mp, counter, nil
}
