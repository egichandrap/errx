package otelutil

import (
	"context"
	"github.com/egichandrap/errx/cores"

	"go.opentelemetry.io/otel/trace"
)

// AttachTraceFromContext will add trace_id and span_id into error metadata if available.
func AttachTraceFromContext(ctx context.Context, e *cores.Error) {
	if e == nil {
		return
	}
	if span := trace.SpanFromContext(ctx); span != nil {
		sc := span.SpanContext()
		if sc.IsValid() {
			if e.Metadata == nil {
				e.Metadata = map[string]any{}
			}
			e.Metadata["trace_id"] = sc.TraceID().String()
			e.Metadata["span_id"] = sc.SpanID().String()
		}
	}
}
