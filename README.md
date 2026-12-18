<!--
SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)

SPDX-License-Identifier: Apache-2.0
-->

# Observability SDK - Go (Traces)

An OpenTelemetry SDK wrapper for distributed tracing with OTLP export.

## What is a Trace?

In OpenTelemetry, a **trace** represents the end-to-end execution of a request as it flows through one or more services. It is composed of multiple **spans**, where each span describes a single operation (for example, an HTTP call, a database query, or a background task). Spans are linked via a shared tracing context (trace ID and span ID), enabling reconstruction of the execution timeline and the parent-child relationships. To nest a span, remember to pass the correct context (see the examples below).

## Features

- **OTLP Integration**: Automatically exports traces to an OpenTelemetry Collector
- **Simple API**: Create spans and add attributes or events with minimal code
- **Context Propagation**: Built-in propagation of trace context across function calls
- **HTTP Propagation**: Helpers to inject/extract the trace context in HTTP requests
- **Kubernetes Context**: Pod, node and namespace metadata auto-attached to every trace
- **Secure Export**: TLS export using the Kubernetes cluster CA or a custom CA certificate
- **Flexible Configuration**: Easily set service metadata, endpoint, and exporter options
- **Robust Implementation**: Graceful fallback and shutdown handling
- **Full Compatibility**: 100% OTEL-compliant trace data model

## Tracer Interface - API Reference

- `NewIpceiTracer(ctx, options...)` - Initialize the tracer (singleton) and exporter
- `StartTrace(ctx, traceName, options...)` - Create and start a new trace
- `StartSpan(ctx, spanName, options...)` - Create and start a new span
- `RecordAttributeToSpan(span, attributeKey, attributeValue)` - Add a single attribute to a span
- `RecordAttributeMapToSpan(span, myMap)` - Attach key-value attributes from a map to a span
- `RecordEventToSpan(span, event, options...)` - Add a structured event to a span
- `RecordErrorToSpan(span, err)` - Record an error to a span
- `EndSpanWithSuccess(span)` / `EndSpanWithError(span, err)` - End a span
- `Shutdown(ctx)` - Gracefully shutdown the SDK and exporter

## Installation

```bash
go get github.com/ADEPTIC-IT/Autonomous-Applications-Toolkit-Observability-SDK-Go-Traces@latest
```

## Quick Start

### Usage

```go
package main

import (
	"context"
	"log"
	"time"

	"github.com/ADEPTIC-IT/Autonomous-Applications-Toolkit-Observability-SDK-Go-Traces/src/traces"
)

func main() {
	ctx := context.Background()

	err := traces.NewIpceiTracer(ctx,
		traces.WithServiceInfo("My Demo-App", "1.0"),
		traces.WithEndpoint("127.0.0.1:4318"),
		traces.WithApplication("DemoApp"),
		traces.WithCloudProvider("openstack"),
		traces.WithSite("mySite"),
		traces.WithPriority("P1"),
	)
	if err != nil {
		log.Fatalln(err)
	}
	defer traces.Shutdown(ctx)

	// Start the root trace of the application
	rootCtx, rootTrace, _ := traces.StartTrace(ctx,
		"APPLICATION ROOT TRACE",
		traces.WithAttribute("MyAttributeKey", "MyAttributeValue"),
	)

	doSomething(rootCtx)

	traces.EndSpanWithSuccess(rootTrace) // Ending the trace with success
}

// Simulating a function that starts a web server
func doSomething(ctx context.Context) {
	ctx, span, _ := traces.StartSpan(ctx,
		"Startup Web-Server",                             // Span name
		traces.WithAttribute("Action", "Starting"),       // Span attributes
		traces.WithAttribute("Port", "8080"))

	time.Sleep(2 * time.Second) // Simulating the server startup time

	traces.RecordEventToSpan(span, "Startup OK") // Supposing that the startup is ok
	traces.EndSpanWithSuccess(span)              // Ending the span with success
}
```

## Customization

### Add Attributes to a Span

**Remember** to always close a span after you create it.

When creating a new span, you can add multiple attributes at creation time using `WithAttributeMap`:

```go
myMap := map[string]any{
	"key1": "value1",
	"key2": 42,
	"key3": true,
}
ctx, span, _ := traces.StartSpan(ctx,
	"Span Name",
	traces.WithAttributeMap(myMap))
```

With an existing span, you can add a single attribute:

```go
traces.RecordAttributeToSpan(span, "attributeKey", "attributeValue")
```

Or multiple attributes using a map:

```go
traces.RecordAttributeMapToSpan(span, myMap)
```

### Add an Event to a Span

**Remember** that each recorded `Event` automatically includes a unique **uuid** and a precise **timestamp** attribute added by the SDK. You can still attach custom attributes.

Single event attribute:

```go
traces.RecordEventToSpan(span,
	"eventName",
	traces.WithEventAttribute("eventAttributeKey", "eventAttributeValue"),
)
```

Multiple event attributes via a map (single attributes and maps can be mixed):

```go
myMap := map[string]any{
	"key1": "value1",
	"key2": 24,
}

traces.RecordEventToSpan(span,
	"myEvent",
	traces.WithEventMap(myMap),
)
```

### Creating Nested Spans (Child Operations)

**Remember** to pass the `ctx` returned by the parent span creation to the child span creation to nest the two spans:

```go
ctx, parentSpan := traces.StartSpan(ctx, "ParentOperation")
defer traces.EndSpanWithSuccess(parentSpan)

childCtx, childSpan := traces.StartSpan(ctx, "ChildOperation")
time.Sleep(50 * time.Millisecond)
traces.EndSpanWithSuccess(childSpan)
```

### Exporter Configuration

You can configure where traces are exported and how the exporter behaves:

```go
err := traces.NewIpceiTracer(ctx,
	traces.WithServiceInfo("MyService", "1.0.0"), // Service name and version info
	traces.WithEndpoint("http://localhost:4318"), // HTTP/OTLP
)
```

You can also omit the `http://` prefix in the `endpoint` address; it will be handled internally.

### Advanced Exporter Options

The SDK allows fine-grained control over the OTLP exporter and batch span processor via `ExporterConfig` and functional options. If you're not familiar with these configurations, you can safely ignore them.

```go
err := traces.NewIpceiTracer(ctx,
	traces.WithServiceInfo("MyService", "1.0.0"),
	// ...
	traces.WithMaxQueueSize(4096),
	traces.WithMaxExportBatchSize(1024),
	traces.WithExportTimeout(15 * time.Second),
	traces.WithBatchTimeout(5 * time.Second),
)
```

- `WithMaxQueueSize`: controls how many spans can accumulate in memory before being discarded.
- `WithMaxExportBatchSize`: controls the maximum number of spans sent in a single batch to the collector.
- `WithExportTimeout`: sets the timeout for each export request to avoid blocking the application.
- `WithBatchTimeout`: sets the maximum delay before sending a batch, even if it is not full. This directly affects trace visibility latency in the UI.

### Verbose Local Logging

The SDK allows you to enable verbose **local** logging to see detailed information about spans, events, and internal operations. By default, verbose logging is **disabled**.

```go
err := traces.NewIpceiTracer(ctx,
	traces.WithServiceInfo("MyService", "1.0.0"),
	// ...
	traces.WithLocalLog(true),
)
```

### How to Properly Close Your Application

When closing your application, always make sure to:

1. **End the root trace** that you created at the start of your program.
2. **Call** `Shutdown()` on the tracer to ensure all spans are exported and nothing is lost.

```go
traces.EndSpanWithSuccess(rootTrace)
if err := traces.Shutdown(ctx); err != nil {
	log.Printf("Error shutting down tracer: %v", err)
}
```

This ensures that all spans and events are properly flushed to the collector before your application exits.

## Secure Export

When the endpoint uses `https://`, the SDK runs in secure mode:

- By default it loads the Kubernetes cluster CA located at `/var/run/secrets/kubernetes.io/serviceaccount/ca.crt`.
- A custom CA certificate can be provided with `WithCACertificate(path)`.
- If the CA certificate cannot be loaded, **initialization fails** and an error is returned. The SDK does not fall back to an insecure connection.

## Kubernetes Context Auto-Attachment

The SDK automatically attaches Kubernetes context information to all traces:

- **Pod Name**: The name of the Pod generating the trace.
- **Node Name**: The node on which the Pod is running.
- **Namespace**: The Kubernetes namespace of the Pod.

Every trace therefore contains relevant Kubernetes metadata, enabling better observability, filtering, and correlation across clusters without requiring manual annotation.

## HTTP Context Propagation

The SDK supports propagation of the OpenTelemetry trace context through HTTP headers. This enables distributed tracing across multiple microservices by preserving the same trace throughout the entire request lifecycle.

The SDK provides helper functions for both client-side context injection and server-side context extraction, as well as utilities to determine whether an incoming request belongs to an existing distributed trace.

### Network Utilities

When processing an incoming HTTP request, the SDK makes the following information available through the tracing context:

- **Client IP Address** (`request.client.ip`)
- **X-Forwarded-For** (`request.x-forwarded-for`) *(optional)*

The `X-Forwarded-For` information is particularly useful when services are deployed behind reverse proxies, ingress controllers, or API Gateways. The SDK exposes the following helper functions to attach these values as span attributes:

- `WithClientIPAsAttribute(ctx)`
- `WithXForwardedForAsAttribute(ctx)`

### Example Usage

Client side - inject the current tracing context into the outgoing request headers:

```go
ctx, span, _ := traces.StartSpan(ctx, "Outgoing HTTP Request")
defer traces.EndSpanWithSuccess(span)

req, _ := http.NewRequest("GET", "http://my-service/api", nil)

// Injects the current OpenTelemetry context into the outgoing HTTP request headers
traces.InjectHTTPContext(ctx, req)

client := &http.Client{}
resp, err := client.Do(req)
```

Server side - extract the propagated context before creating new spans:

```go
func handler(w http.ResponseWriter, r *http.Request) {

	// Required to attach the ClientIP and XForwardedFor attributes to a span
	ctx := traces.ExtractContextFromRequest(r) // Extracts the propagated context from incoming HTTP request headers

	propagated := traces.IsRemoteTrace(ctx)

	spanCtx, span, _ := traces.StartSpan(ctx,
		"Incoming HTTP Request",
		traces.WithClientIPAsAttribute(spanCtx),    // Creates the 'request.client.ip' attribute
		traces.WithXForwardedForAsAttribute(spanCtx), // Creates the 'request.x-forwarded-for' attribute
	)
	defer traces.EndSpanWithSuccess(span)

	if !propagated {
		traces.RecordEventToSpan(
			span,
			"No context propagated by the client. Starting a new trace.",
		)
	}

	// Business logic...
}
```

## JSON Examples

### Root Trace JSON Example

This JSON is an example of a message that the OTel collector publishes to a Kafka topic. It shows the **Root Trace** from the "DemoApp" application. A span is identified as the **Root Span** (or **Root Trace**) by the absence of the `parentSpanId` field.

<details>
<summary>Click to expand JSON example</summary>

```json
{
    "resourceSpans": [
        {
            "resource": {
                "attributes": [
                    {
                        "key": "application",
                        "value": {
                            "stringValue": "DemoApp"
                        }
                    },
                    {
                        "key": "cloud_provider",
                        "value": {
                            "stringValue": "openstack"
                        }
                    },
                    {
                        "key": "labels",
                        "value": {
                            "stringValue": ""
                        }
                    },
                    {
                        "key": "priority",
                        "value": {
                            "stringValue": "P1"
                        }
                    },
                    {
                        "key": "service.name",
                        "value": {
                            "stringValue": "My Demo-App"
                        }
                    },
                    {
                        "key": "service.version",
                        "value": {
                            "stringValue": "1.0"
                        }
                    },
                    {
                        "key": "site",
                        "value": {
                            "stringValue": "mySite"
                        }
                    },
                    {
                        "key": "source",
                        "value": {
                            "stringValue": "NOV37182"
                        }
                    },
                    {
                        "key": "type",
                        "value": {
                            "stringValue": "traces"
                        }
                    }
                ]
            },
            "scopeSpans": [
                {
                    "scope": {
                        "name": "My Demo-App"
                    },
                    "spans": [
                        {
                            "traceId": "a10b8973221eabe832651bec15de15bb",
                            "spanId": "ae60b97762ad42b1",
                            "parentSpanId": "eb996947d119e841",
                            "flags": 256,
                            "name": "Startup Web-Server",
                            "kind": 1,
                            "startTimeUnixNano": "1761656991840547132",
                            "endTimeUnixNano": "1761656992841614037",
                            "attributes": [
                                {
                                    "key": "Action",
                                    "value": {
                                        "stringValue": "Starting"
                                    }
                                },
                                {
                                    "key": "Port",
                                    "value": {
                                        "stringValue": "8080"
                                    }
                                },
                                {
                                    "key": "key1",
                                    "value": {
                                        "stringValue": "value1"
                                    }
                                },
                                {
                                    "key": "key2",
                                    "value": {
                                        "intValue": "42"
                                    }
                                },
                                {
                                    "key": "key3",
                                    "value": {
                                        "boolValue": true
                                    }
                                },
                                {
                                    "key": "uuid",
                                    "value": {
                                        "stringValue": "ae60b97762ad42b1"
                                    }
                                },
                                {
                                    "key": "timestamp",
                                    "value": {
                                        "stringValue": "2025-10-28T13:09:51Z"
                                    }
                                }
                            ],
                            "events": [
                                {
                                    "timeUnixNano": "1761656992841608861",
                                    "name": "Web-Server started",
                                    "attributes": [
                                        {
                                            "key": "Port",
                                            "value": {
                                                "stringValue": "8080"
                                            }
                                        },
                                        {
                                            "key": "uuid",
                                            "value": {
                                                "stringValue": "3acebdaa-1e1e-43e0-a3e6-4fd8e01dd3ae"
                                            }
                                        },
                                        {
                                            "key": "timestamp",
                                            "value": {
                                                "stringValue": "2025-10-28T14:09:52.841591712+01:00"
                                            }
                                        }
                                    ]
                                }
                            ],
                            "status": {
                                "code": 1
                            }
                        }
                    ]
                }
            ]
        }
    ]
}
```
</details>

### Child Span JSON Example

This JSON is an example of a **child span** message published by an OTel collector for the "DemoApp" application. It is identified as a child span because it contains the `parentSpanId` field (`"eb996947d119e841"`), which represents the parentship with the father span (in this case the parent is the **Root Trace**).

<details>
<summary>Click to expand JSON example</summary>

```json
{
    "resourceSpans": [
        {
            "resource": {
                "attributes": [
                    {
                        "key": "application",
                        "value": {
                            "stringValue": "DemoApp"
                        }
                    },
                    {
                        "key": "cloud_provider",
                        "value": {
                            "stringValue": "openstack"
                        }
                    },
                    {
                        "key": "labels",
                        "value": {
                            "stringValue": ""
                        }
                    },
                    {
                        "key": "priority",
                        "value": {
                            "stringValue": "P1"
                        }
                    },
                    {
                        "key": "service.name",
                        "value": {
                            "stringValue": "My Demo-App"
                        }
                    },
                    {
                        "key": "service.version",
                        "value": {
                            "stringValue": "1.0"
                        }
                    },
                    {
                        "key": "site",
                        "value": {
                            "stringValue": "mySite"
                        }
                    },
                    {
                        "key": "source",
                        "value": {
                            "stringValue": "NOV37182"
                        }
                    },
                    {
                        "key": "type",
                        "value": {
                            "stringValue": "traces"
                        }
                    }
                ]
            },
            "scopeSpans": [
                {
                    "scope": {
                        "name": "My Demo-App"
                    },
                    "spans": [
                        {
                            "traceId": "a10b8973221eabe832651bec15de15bb",
                            "spanId": "ae60b97762ad42b1",
                            "parentSpanId": "eb996947d119e841",
                            "flags": 256,
                            "name": "Startup Web-Server",
                            "kind": 1,
                            "startTimeUnixNano": "1761656991840547132",
                            "endTimeUnixNano": "1761656992841614037",
                            "attributes": [
                                {
                                    "key": "Action",
                                    "value": {
                                        "stringValue": "Starting"
                                    }
                                },
                                {
                                    "key": "Port",
                                    "value": {
                                        "stringValue": "8080"
                                    }
                                },
                                {
                                    "key": "key1",
                                    "value": {
                                        "stringValue": "value1"
                                    }
                                },
                                {
                                    "key": "key2",
                                    "value": {
                                        "intValue": "42"
                                    }
                                },
                                {
                                    "key": "key3",
                                    "value": {
                                        "boolValue": true
                                    }
                                },
                                {
                                    "key": "uuid",
                                    "value": {
                                        "stringValue": "ae60b97762ad42b1"
                                    }
                                },
                                {
                                    "key": "timestamp",
                                    "value": {
                                        "stringValue": "2025-10-28T13:09:51Z"
                                    }
                                }
                            ],
                            "events": [
                                {
                                    "timeUnixNano": "1761656992841608861",
                                    "name": "Web-Server started",
                                    "attributes": [
                                        {
                                            "key": "Port",
                                            "value": {
                                                "stringValue": "8080"
                                            }
                                        },
                                        {
                                            "key": "uuid",
                                            "value": {
                                                "stringValue": "3acebdaa-1e1e-43e0-a3e6-4fd8e01dd3ae"
                                            }
                                        },
                                        {
                                            "key": "timestamp",
                                            "value": {
                                                "stringValue": "2025-10-28T14:09:52.841591712+01:00"
                                            }
                                        }
                                    ]
                                }
                            ],
                            "status": {
                                "code": 1
                            }
                        }
                    ]
                }
            ]
        }
    ]
}
```
</details>

## Notes

- The SDK is fully OpenTelemetry-compliant.
- All custom metadata (e.g., site, cloud_provider) should be added as attributes to maintain compatibility.
- The collector handles batching, exporting, and transformation downstream.

## License

This project is licensed under the Apache License, Version 2.0.
See [LICENSE](LICENSE).
