// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package traces

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/trace"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

var (
	tracerProviderOnce  sync.Once
	ipceiTracerProvider *IpceiTracerProvider
	ipceiTracer         *IpceiTracer
)

// Wrapper around the lowLevel Otel SDK TracerProvider
type IpceiTracerProvider struct {
	tracer *sdktrace.TracerProvider
}

type IpceiTracer struct {
	c                    *Config
	tracer               trace.Tracer
	globalTracerProvider *IpceiTracerProvider
}

// Only the first call to GetInstance initializes the singleton instance
func getIpceiTracerProviderInstance(cfg *Config, ctx context.Context) (*IpceiTracerProvider, error) {
	var tracerProviderErr error
	tracerProviderOnce.Do(func() {
		if cfg == nil {
			tracerProviderErr = fmt.Errorf("%s: config is nil", SDK_PREFIX_MSG)
			return
		}

		if err := checkMandatoryConfigs(cfg); err != nil {
			tracerProviderErr = err
			return
		}

		tp, err := initTracerProvider(cfg, ctx)
		if err != nil {
			tracerProviderErr = err
			return
		}

		ipceiTracerProvider = &IpceiTracerProvider{
			tracer: tp,
		}
	})

	return ipceiTracerProvider, tracerProviderErr
}

// initTracerProvider creates and globaly setup the TracerProvider
func initTracerProvider(cfg *Config, ctx context.Context) (*sdktrace.TracerProvider, error) {
	var opts []otlptracehttp.Option

	opts = append(opts, otlptracehttp.WithEndpoint(cfg.Endpoint))
	if cfg.Insecure {
		return nil, fmt.Errorf("%s: Cannot start. Reason: Insecure Mode Activated.", SDK_PREFIX_MSG)
		//opts = append(opts, otlptracehttp.WithInsecure())
	} else {
		tlsConfig, err := buildTLSConfigFromK8s(cfg.CACertPath)
		if err != nil {
			return nil, fmt.Errorf("Cannot set secure mode. Reason: %v\n", err)
		} else {
			opts = append(opts, otlptracehttp.WithTLSClientConfig(tlsConfig))
			//secureMode = true
		}
	}

	exporter, err := otlptracehttp.New(
		ctx,
		opts...,
	)
	if err != nil {
		return nil, err
	}

	var res *resource.Resource
	var labelsJSON, standardRefJSON string
	if cfg.Labels != nil && err != nil {
		labelsBytes, err := json.Marshal(cfg.Labels)
		if err != nil {
			return nil, fmt.Errorf("%s: Failed to marshal labels to JSON: %w", SDK_PREFIX_MSG, err)
		} else {
			labelsJSON = string(labelsBytes)
		}
	}

	attrs := []attribute.KeyValue{
		semconv.ServiceNameKey.String(cfg.ServiceName),
		semconv.ServiceVersionKey.String(cfg.ServiceVersion),
		attribute.String("source", cfg.Source),
		attribute.String("site", cfg.Site),
		attribute.String("application", cfg.Application),
		attribute.String("priority", cfg.Priority),
		attribute.String("type", cfg.Type),
		attribute.String("cloud_provider", cfg.CloudProvider),
		attribute.String("labels", labelsJSON),
		attribute.String("k8s.namespace", cfg.PodMetadata.Namespace),
		attribute.String("k8s.pod.name", cfg.PodMetadata.PodName),
		attribute.String("k8s.node.name", cfg.PodMetadata.NodeName),
	}

	if cfg.StandardRef != nil {
		standardRefBytes, err := json.Marshal(cfg.StandardRef)
		if err != nil {
			return nil, fmt.Errorf("%s: Failed to marshal standard_ref to JSON: %w", SDK_PREFIX_MSG, err)
		} else {
			standardRefJSON = string(standardRefBytes)
		}
		attrs = append(attrs, attribute.String("standard_ref", standardRefJSON))
	}
	res, err = resource.New(ctx,
		resource.WithAttributes(attrs...),
	)

	if err != nil {
		return nil, fmt.Errorf("%s: Failed to create resource for metrics SDK: %w", SDK_PREFIX_MSG, err)
	}

	batcherOptions := []sdktrace.BatchSpanProcessorOption{
		sdktrace.WithMaxQueueSize(cfg.ExporterConfig.MaxQueueSize),
		sdktrace.WithMaxExportBatchSize(cfg.ExporterConfig.MaxExportBatchSize),
		sdktrace.WithExportTimeout(cfg.ExporterConfig.ExportTimeout),
		sdktrace.WithBatchTimeout(cfg.ExporterConfig.BatchTimeout),
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithBatcher(exporter, batcherOptions...),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	)
	return tp, nil
}

func checkMandatoryConfigs(cfg *Config) error {
	switch {
	case cfg == nil:
		return fmt.Errorf("%s: Config is nil", SDK_PREFIX_MSG)
	case cfg.ServiceName == "":
		return fmt.Errorf("%s: ServiceName is mandatory", SDK_PREFIX_MSG)
	case cfg.ServiceVersion == "":
		return fmt.Errorf("%s: ServiceVersion is mandatory", SDK_PREFIX_MSG)
	case cfg.Endpoint == "":
		return fmt.Errorf("%s: Endpoint is mandatory", SDK_PREFIX_MSG)
	case cfg.Site == "":
		return fmt.Errorf("%s: Site is mandatory", SDK_PREFIX_MSG)
	case cfg.CloudProvider == "":
		return fmt.Errorf("%s: CloudProvider is mandatory", SDK_PREFIX_MSG)
	case cfg.Application == "":
		return fmt.Errorf("%s: Application is mandatory", SDK_PREFIX_MSG)
	case cfg.Priority == "":
		return fmt.Errorf("%s: Priority is mandatory", SDK_PREFIX_MSG)
	}

	if cfg.TracerName == "" {
		cfg.TracerName = DEFAULT_SERVICE_NAME + "-tracer"
		log.Printf("%s: TracerName not set. Using default: %s\n", SDK_PREFIX_MSG, cfg.TracerName)
	}
	if cfg.Source == "" {
		source, err := os.Hostname()
		if err != nil {
			return fmt.Errorf("%s: Error getting hostname: %s", SDK_PREFIX_MSG, err.Error())
		}
		cfg.Source = source
	}
	if cfg.Type == "" {
		cfg.Type = DEFAULT_OTEL_TYPE
	}
	return nil
}

// Shutdown the tracer provider, flushing any remaining span.
func (itp *IpceiTracerProvider) Shutdown(ctx context.Context) error {
	return itp.tracer.Shutdown(ctx)
}

func getIpceiTracerInstance() *IpceiTracer {
	return ipceiTracer
}

func buildTLSConfigFromK8s(caCertPath string) (*tls.Config, error) {
	certPool, err := x509.SystemCertPool()
	if err != nil || certPool == nil {
		certPool = x509.NewCertPool()
	}

	if caCert, err := os.ReadFile(caCertPath); err == nil {
		if ok := certPool.AppendCertsFromPEM(caCert); !ok {
			return nil, fmt.Errorf("CA certificate could not be appended to cert pool")
		}
	} else {
		return nil, err
	}

	return &tls.Config{
		RootCAs: certPool,
	}, nil
}
