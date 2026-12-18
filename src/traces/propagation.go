// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package traces

import (
	"context"
	"log"
	"net"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func getStandardizedIPAddress(reqIp string) string {
	host, _, err := net.SplitHostPort(reqIp)
	if err == nil {
		reqIp = host
	}

	ip := net.ParseIP(reqIp)
	if ip == nil {
		return ""
	}

	ipv4 := ip.To4()
	if ip.IsLoopback() {
		if ipv4 != nil {
			return "127.0.0.1"
		}
		return "::1"
	}
	if ipv4 != nil {
		return ipv4.String()
	}
	return ip.String()
}

func getStandardizedRequestClientAddr(r *http.Request) (string, string) {
	if r == nil {
		return "", ""
	}
	clientIP := r.RemoteAddr
	forwardedFor := r.Header.Get("X-Forwarded-For")

	return getStandardizedIPAddress(clientIP), getStandardizedIPAddress(forwardedFor)
}

// ExtractHTTPContext extracts a tracing context from incoming HTTP request headers.
// It is used on the server side to continue an existing distributed trace if the
// client has propagated trace information (e.g., trace ID headers).
// If no trace is present, a new trace will typically be created downstream.
func ExtractContextFromRequest(r *http.Request) context.Context {
	if r == nil {
		log.Printf("%s: WARNING - ExtractContextFromRequest called with nil http.Request. Returning empty context.", SDK_PREFIX_MSG)
		return context.Background()
	}

	ctx := r.Context()
	carrier := propagation.HeaderCarrier(r.Header)
	ctx = otel.GetTextMapPropagator().Extract(ctx, carrier)
	clientIP, forwardedFor := getStandardizedRequestClientAddr(r)
	ctx = context.WithValue(ctx, SDK_IP_KEY, clientIP)
	ctx = context.WithValue(ctx, SDK_XFF_KEY, forwardedFor)
	return ctx
}

// InjectHTTPContext injects the current tracing context into outgoing HTTP request headers.
// It is used on the client side to propagate trace information to downstream services,
// allowing the trace to continue across service boundaries.
func InjectHTTPContext(ctx context.Context, r *http.Request) {
	carrier := propagation.HeaderCarrier(r.Header)

	otel.GetTextMapPropagator().Inject(ctx, carrier)
}

// IsRemoteTrace checks whether the current trace originated from an external service.
// It returns true if the trace context was propagated from a remote caller,
// otherwise false if the trace was created locally by this service.
func IsRemoteTrace(ctx context.Context) bool {
	sc := trace.SpanContextFromContext(ctx)
	return sc.IsRemote()
}
