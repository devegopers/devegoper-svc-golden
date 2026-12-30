package telemetry

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	oteltrace "go.opentelemetry.io/otel/trace"

	"devegoper-svc-golden/internal/domain/contracts"
)

type SlogAdapter struct {
	logger *slog.Logger
}

func withTraceContext(ctx context.Context, attrs []any) []any {
	spanContext := oteltrace.SpanContextFromContext(ctx)
	if !spanContext.IsValid() {
		return attrs
	}

	return append(attrs,
		"trace_id", spanContext.TraceID().String(),
		"span_id", spanContext.SpanID().String(),
	)
}

func (a *SlogAdapter) InfoContext(ctx context.Context, msg string, attrs ...any) {
	a.logger.InfoContext(ctx, msg, withTraceContext(ctx, attrs)...)
}

func (a *SlogAdapter) WarnContext(ctx context.Context, msg string, attrs ...any) {
	a.logger.WarnContext(ctx, msg, withTraceContext(ctx, attrs)...)
}

func (a *SlogAdapter) ErrorContext(ctx context.Context, msg string, attrs ...any) {
	a.logger.ErrorContext(ctx, msg, withTraceContext(ctx, attrs)...)
}

func InitLogger(ctx context.Context, serviceName string) (contracts.Logger, func(context.Context) error, error) {
	endpoint := strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	if endpoint == "" {
		return nil, nil, fmt.Errorf("OTEL_EXPORTER_OTLP_ENDPOINT is required")
	}

	endpoint = strings.TrimPrefix(endpoint, "http://")
	endpoint = strings.TrimPrefix(endpoint, "https://")

	exporter, err := otlploggrpc.New(ctx,
		otlploggrpc.WithEndpoint(endpoint),
		otlploggrpc.WithInsecure(),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("create otlp log exporter: %w", err)
	}

	res, err := resource.Merge(
		resource.Default(),
		resource.NewSchemaless(
			attribute.String("service.name", serviceName),
		),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("build otel resource: %w", err)
	}

	provider := sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
	)
	otel.SetLoggerProvider(provider)

	bridge := otelslog.NewLogger(serviceName, otelslog.WithLoggerProvider(provider))
	adapter := &SlogAdapter{logger: bridge}

	shutdown := func(shutdownCtx context.Context) error {
		c, cancel := context.WithTimeout(shutdownCtx, 5*time.Second)
		defer cancel()
		return provider.Shutdown(c)
	}

	return adapter, shutdown, nil
}
