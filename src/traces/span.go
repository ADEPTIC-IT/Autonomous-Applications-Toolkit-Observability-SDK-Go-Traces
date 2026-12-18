// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package traces

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type IpceiSpan struct {
	span trace.Span
	name string
}

func (s *IpceiSpan) GetID() string {
	return s.span.SpanContext().SpanID().String()
}

func (s *IpceiSpan) GetName() string {
	return s.name
}

// Start a new root trace
func StartTrace(ctx context.Context, traceName string, opts ...trace.SpanStartOption) (context.Context, *IpceiSpan, error) {
	if singletonTracer, err := checkBeforeOperations(ctx); err != nil {
		return nil, nil, err
	} else {

		ctx, span := singletonTracer.tracer.Start(ctx, traceName, opts...)
		timestamp := time.Now().UTC()
		ipceiSpan := IpceiSpan{span: span, name: traceName}
		ipceiSpan.setUuidAndTimestampToSpan(timestamp)
		logf("%s: Started TRACE |%s|\n", SDK_PREFIX_MSG, traceName)
		return trace.ContextWithSpan(ctx, span), &ipceiSpan, nil
	}
}

// Start a child span
func StartSpan(ctx context.Context, spanName string, opts ...trace.SpanStartOption) (context.Context, *IpceiSpan, error) {
	if singletonTracer, err := checkBeforeOperations(ctx); err != nil {
		return nil, nil, err
	} else {
		ctx, span := singletonTracer.tracer.Start(ctx, spanName, opts...)
		timestamp := time.Now().UTC()
		ipceiSpan := IpceiSpan{span: span, name: spanName}

		ipceiSpan.setUuidAndTimestampToSpan(timestamp)
		logf("%s: Started SPAN |%s|\n", SDK_PREFIX_MSG, spanName)

		return trace.ContextWithSpan(ctx, span), &ipceiSpan, nil
	}
}

func (s *IpceiSpan) setUuidAndTimestampToSpan(timestamp time.Time) {
	s.span.SetAttributes(
		attribute.String("uuid", s.GetID()),
		attribute.String("timestamp", timestamp.Format(time.RFC3339)),
	)
}

// Add a single key-value attribute to the passed span
func RecordAttributeToSpan(s *IpceiSpan, attributeKey string, attributeValue string) error {
	if s == nil {
		return fmt.Errorf("%s: Passed nil span", SDK_PREFIX_MSG)
	}
	logf("%s: Added Attribute |%s|:|%s| to SPAN: |%s|\n", SDK_PREFIX_MSG, attributeKey, attributeValue, s.GetID())
	s.span.SetAttributes(attribute.String(attributeKey, attributeValue))
	return nil
}

// RecordAttributeMapToSpan attaches a set of key-value attributes from a map to the given span.
func RecordAttributeMapToSpan(s *IpceiSpan, m map[string]any) error {
	if s == nil {
		return fmt.Errorf("%s: Passed nil span", SDK_PREFIX_MSG)
	}
	attrs := convertMapToAttributes(m)
	if attrs == nil {
		return fmt.Errorf("%s: Passed nil attrs", SDK_PREFIX_MSG)
	}
	logf("%s: Added Attribute Map to SPAN: |%s|\n", SDK_PREFIX_MSG, s.GetID())
	s.span.SetAttributes(attrs...)
	return nil
}

// Add an event with uuid and timestamp
func RecordEventToSpan(s *IpceiSpan, event string, opts ...trace.EventOption) error {
	if s == nil {
		return fmt.Errorf("%s: passed nil span", SDK_PREFIX_MSG)
	}

	eventUUID := uuid.New().String()
	timestamp := time.Now().Format(time.RFC3339Nano)
	eventAttributes := []attribute.KeyValue{
		attribute.String("uuid", eventUUID),
		attribute.String("timestamp", timestamp),
	}

	allOpts := append(opts, trace.WithAttributes(eventAttributes...))

	logf("%s: Recorded Event |%s| to SPAN: |%s|\n", SDK_PREFIX_MSG, event, s.GetID())
	s.span.AddEvent(event, allOpts...)
	return nil
}

// Record the err in the span history
func RecordErrorToSpan(s *IpceiSpan, err error) error {
	if s == nil {
		return fmt.Errorf("%s: passed nil span", SDK_PREFIX_MSG)
	}
	logf("%s: Recorded Error |%s| to SPAN: |%s|\n", SDK_PREFIX_MSG, err.Error(), s.GetID())
	s.span.RecordError(err)
	return nil
}

func EndSpanWithSuccess(s *IpceiSpan) error {
	if s == nil {
		return fmt.Errorf("%s: passed nil span", SDK_PREFIX_MSG)
	}
	return endSpan(s, nil)
}

func EndSpanWithError(s *IpceiSpan, spanError error) error {
	if s == nil {
		return fmt.Errorf("%s: passed nil span", SDK_PREFIX_MSG)
	}
	return endSpan(s, spanError)
}

// End the current span
func endSpan(s *IpceiSpan, spanError error) error {
	statusMsg := "Success"
	statusCode := codes.Ok
	if spanError != nil {
		s.span.RecordError(spanError)
		statusMsg = spanError.Error()
		statusCode = codes.Error
	}

	s.span.SetStatus(statusCode, statusMsg)
	logf("%s: Ended SPAN: |%s| with statusCode: |%s| and statusMessage: |%s|\n", SDK_PREFIX_MSG, s.GetID(), statusCode, statusMsg)
	s.span.End()
	return nil
}
