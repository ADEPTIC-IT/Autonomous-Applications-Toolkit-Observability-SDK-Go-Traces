// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package traces

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type ExporterConfig struct {
	// Advanced options for SDK-OTLP-Exporter
	MaxQueueSize       int           // Max number of spans in the queue
	MaxExportBatchSize int           // Max number of spans to export in a single batch
	ExportTimeout      time.Duration // Timeout for exporting spans (Avoid blocking the application)
	BatchTimeout       time.Duration // Interval for batch exporting spans (How often the exporter is called, even if the batch is not full)
}

type Config struct {
	ServiceName    string
	ServiceVersion string
	Endpoint       string
	TracerName     string
	Source         string
	Site           string
	CloudProvider  string
	Application    string
	Priority       string
	Type           string
	StandardRef    map[string]string
	Labels         map[string]string
	Insecure       bool

	CACertPath  string
	PodMetadata PodMetadata

	Verbose        bool
	ExporterConfig *ExporterConfig
}

type Option func(*Config) error

func withK8sMetadata() Option {
	return func(c *Config) error {
		overrideK8sMetadataIfPresent(c)
		return nil
	}
}

// WithServiceName sets only the service name
func WithServiceName(name string) Option {
	return func(c *Config) error {
		c.ServiceName = name
		return nil
	}
}

// WithServiceVersion sets only the service version
func WithServiceVersion(version string) Option {
	return func(c *Config) error {
		c.ServiceVersion = version
		return nil
	}
}

// WithServiceVersion sets obth the service name and version
func WithServiceInfo(name, version string) Option {
	return func(c *Config) error {
		c.ServiceName = name
		c.ServiceVersion = version
		return nil
	}
}

// WithEndpoint sets the OTEL collector endpoint
func WithEndpoint(endpoint string) Option {
	// Remove http:// or https:// prefix if present
	if len(endpoint) > 7 && endpoint[:7] == "http://" {
		endpoint = endpoint[7:]
	} else if len(endpoint) > 8 && endpoint[:8] == "https://" {
		endpoint = endpoint[8:]
	}
	return func(c *Config) error {
		c.Endpoint = endpoint
		return nil
	}
}

// WithTracerName sets the tracer name for all traces
func WithTracerName(name string) Option {
	return func(c *Config) error {
		c.TracerName = name
		return nil
	}
}

// WithSource sets the source attribute for all traces
func WithSource(source string) Option {
	return func(c *Config) error {
		c.Source = source
		return nil
	}
}

// WithSite sets the site attribute for all traces
func WithSite(site string) Option {
	return func(c *Config) error {
		c.Site = site
		return nil
	}
}

// WithCloudProvider sets the cloud provider attribute for all traces
func WithCloudProvider(cloudProvider string) Option {
	return func(c *Config) error {
		c.CloudProvider = cloudProvider
		return nil
	}
}

// WithApplication sets the application attribute for all traces
func WithApplication(application string) Option {
	return func(c *Config) error {
		c.Application = application
		return nil
	}
}

// WithPriority sets the priority attribute for all traces
func WithPriority(priority string) Option {
	return func(c *Config) error {
		c.Priority = priority
		return nil
	}
}

// WithType sets the type attribute for all traces
func WithType(typeStr string) Option {
	return func(c *Config) error {
		c.Type = typeStr
		return nil
	}
}

// WithStandardRef sets the standard reference attribute for all traces
func WithStandardRef(standardRef map[string]string) Option {
	return func(c *Config) error {
		if c.StandardRef == nil {
			c.StandardRef = make(map[string]string)
		}
		maps.Copy(c.StandardRef, standardRef)
		return nil
	}
}

// WithLabels sets custom labels for all traces
func WithLabels(labels map[string]string) Option {
	return func(c *Config) error {
		if c.Labels == nil {
			c.Labels = make(map[string]string)
		}
		maps.Copy(c.Labels, labels)
		return nil
	}
}

// ********************* v0.1.8 --> METHOD NO MORE ALLOWED: THE SDK CAN BE USED ONLY IN SECURE MODE. *********************
// WithInsecure sets if the connection to the OTEL collector is insecure (no TLS)
/*func WithInsecure(insecure bool) Option {
	return func(c *Config) error {
		c.Insecure = insecure
		return nil
	}
}*/
// ***********************************************************************************************************************

func WithLocalLog(enable bool) Option {
	return func(c *Config) error {
		c.Verbose = enable
		return nil
	}
}

// *** ADVANCED-SDK-OPTION *** WithMaxQueueSize sets the max spans queue size for the OTLP exporter
func WithMaxQueueSize(queueSize int) Option {
	return func(c *Config) error {
		if c.ExporterConfig == nil {
			return fmt.Errorf("%s: Error in configuration queueSize", SDK_PREFIX_MSG)
		}
		c.ExporterConfig.MaxQueueSize = queueSize
		return nil
	}
}

// *** ADVANCED-SDK-OPTION *** WithMaxExportBatchSize sets the max number of spans to export in a single batch
func WithMaxExportBatchSize(batchSize int) Option {
	return func(c *Config) error {
		if c.ExporterConfig == nil {
			return fmt.Errorf("%s: Error in configuration batchSize", SDK_PREFIX_MSG)
		}
		c.ExporterConfig.MaxExportBatchSize = batchSize
		return nil
	}
}

// *** ADVANCED-SDK-OPTION *** WithExportTimeout sets the export timeout for the OTLP exporter (avoid blocking the application)
func WithExportTimeout(timeout time.Duration) Option {
	return func(c *Config) error {
		if c.ExporterConfig == nil {
			return fmt.Errorf("%s: Error in configuration exportTimeout", SDK_PREFIX_MSG)
		}
		c.ExporterConfig.ExportTimeout = timeout
		return nil
	}
}

// *** ADVANCED-SDK-OPTION *** WithBatchTimeout sets the batch export periodic interval for the OTLP exporter (even if the batch is not full)
func WithBatchTimeout(interval time.Duration) Option {
	return func(c *Config) error {
		if c.ExporterConfig == nil {
			return fmt.Errorf("%s: Error in configuration batchTimeout", SDK_PREFIX_MSG)
		}
		c.ExporterConfig.BatchTimeout = interval
		return nil
	}
}

// NEW - WithClientIPAsAttribute
func WithClientIPAsAttribute(ctx context.Context) trace.SpanStartOption {
	clientIP, _ := ctx.Value(SDK_IP_KEY).(string)
	return WithAttribute(SDK_IP_KEY, clientIP)
}

func WithXForwardedForAsAttribute(ctx context.Context) trace.SpanStartOption {
	xff, _ := ctx.Value(SDK_XFF_KEY).(string)
	return WithAttribute(SDK_XFF_KEY, xff)
}

// WithAttribute adds a single attribute to a span
func WithAttribute(keyStr string, value any) trace.SpanStartOption {
	return trace.WithAttributes(buildAttribute(keyStr, value))
}

// WithAttributeMap adds multiple attributes to a span from a map of key-value pairs.
func WithAttributeMap(m map[string]any) trace.SpanStartOption {
	return trace.WithAttributes(convertMapToAttributes(m)...)
}

// WithEventAttribute adds a single attribute to a span event.
func WithEventAttribute(keyStr string, value any) trace.EventOption {
	return trace.WithAttributes(buildAttribute(keyStr, value))
}

// WithEventMap adds multiple attributes to a span event from a map of key-value pairs.
func WithEventMap(m map[string]any) trace.EventOption {
	return trace.WithAttributes(convertMapToAttributes(m)...)
}

func WithCACertificate(path string) Option {
	return func(c *Config) error {
		c.CACertPath = path
		return nil
	}
}

// getDefaultExporterConfig returns the default configuration for the OTLP exporter
func getDefaultExporterConfig() *ExporterConfig {
	return &ExporterConfig{
		MaxQueueSize:       DEFAULT_MAX_QUEUE_SIZE,
		MaxExportBatchSize: DEFAULT_MAX_EXPORT_BATCH_SIZE,
		ExportTimeout:      DEFAULT_EXPORT_TIMEOUT,
		BatchTimeout:       DEFAULT_BATCH_TIMEOUT,
	}
}

// convertMapToAttributes is an internal helper that converts a map[K]V into a slice of attribute.KeyValue usable in spans or events.
func convertMapToAttributes(m map[string]any) []attribute.KeyValue {
	if m == nil {
		return nil
	}
	attrs := make([]attribute.KeyValue, 0, len(m))
	for k, v := range m {
		switch val := any(v).(type) {
		case string:
			attrs = append(attrs, attribute.String(k, val))
		case int, int32, int64:
			attrs = append(attrs, attribute.Int64(k, reflect.ValueOf(val).Int()))
		case float32, float64:
			attrs = append(attrs, attribute.Float64(k, reflect.ValueOf(val).Float()))
		case bool:
			attrs = append(attrs, attribute.Bool(k, val))
		default:
			attrs = append(attrs, attribute.String(k, fmt.Sprint(val)))
		}
	}
	return attrs
}

// buildAttribute: helper function, used for key-value pair conversion in attribute.KeyValue
func buildAttribute(keyStr string, value any) attribute.KeyValue {
	switch val := any(value).(type) {
	case string:
		return attribute.String(keyStr, val)
	case int, int32, int64:
		return attribute.Int64(keyStr, reflect.ValueOf(val).Int())
	case float32, float64:
		return attribute.Float64(keyStr, reflect.ValueOf(val).Float())
	case bool:
		return attribute.Bool(keyStr, val)
	default:
		return attribute.String(keyStr, fmt.Sprint(val))
	}
}
