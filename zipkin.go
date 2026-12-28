package main

import (
	"go.opentelemetry.io/otel/exporters/zipkin" //nolint:staticcheck // Native Zipkin v2 support for servers without an OTLP receiver.
	sdk "go.opentelemetry.io/otel/sdk/trace"
)

func zipkinExporter(endpoint string) (sdk.SpanExporter, error) {
	return zipkin.New(endpoint)
}
