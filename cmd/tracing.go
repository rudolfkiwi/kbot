package cmd

import (
	"context"
	"log"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func initTracing(ctx context.Context) (*sdktrace.TracerProvider, error) {
	tracesHost := os.Getenv("TRACES_HOST")

	if tracesHost == "" {
		return nil, nil
	}

	exporter, err := otlptracegrpc.New(
		ctx,
		otlptracegrpc.WithEndpoint(tracesHost),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	res := resource.NewSchemaless(
		attribute.String("service.name", "kbot"),
		attribute.String("service.version", appVersion),
	)

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithBatcher(exporter),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	otel.SetTracerProvider(tp)

	return tp, nil
}

func logWithTrace(ctx context.Context, message string) {
	sc := trace.SpanContextFromContext(ctx)

	if !sc.IsValid() {
		log.Print(message)
		return
	}

	log.Printf(
		"trace_id=%s span_id=%s msg=%q",
		sc.TraceID().String(),
		sc.SpanID().String(),
		message,
	)
}
