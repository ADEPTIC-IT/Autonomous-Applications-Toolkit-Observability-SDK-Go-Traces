// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package traces

import (
	"context"
	"fmt"
	"log"

	"go.opentelemetry.io/otel"
)

func NewIpceiTracer(ctx context.Context, opts ...Option) error {
	var err error
	ipceiTracer, err = newIpceiTracer(ctx, opts...)
	return err
}

// IpceiTracer constructor. Only one instance of IpceiTracerProvider is created
func newIpceiTracer(ctx context.Context, opts ...Option) (*IpceiTracer, error) {
	cfg := &Config{
		ServiceName:    DEFAULT_SERVICE_NAME,
		Endpoint:       DEFAULT_OTEL_COLLECTOR_ENDPOINT,
		ServiceVersion: DEFAULT_OTEL_SERVICE_VERSION,
		Insecure:       DEFAULT_OTEL_INSECURE,
		Type:           DEFAULT_OTEL_TYPE,
		Verbose:        DEFAULT_VERBOSE_MODE,
		PodMetadata: PodMetadata{
			Namespace: DEFAULT_NAMESPACE,
			PodName:   DEFAULT_POD_NAME,
			NodeName:  DEFAULT_NODE_NAME,
		},
		CACertPath: DEFAULT_K8S_CA_CERT_PATH,
	}

	cfg.ExporterConfig = getDefaultExporterConfig()

	opts = append(opts, withK8sMetadata())

	for _, opt := range opts {
		if err := opt(cfg); err != nil {
			return nil, err
		}
	}

	ipceiTracerProvider, err := getIpceiTracerProviderInstance(cfg, ctx)
	if err != nil {
		return nil, err
	}

	return &IpceiTracer{
		tracer:               otel.Tracer(cfg.ServiceName),
		globalTracerProvider: ipceiTracerProvider,
		c:                    cfg,
	}, nil
}

func Shutdown(ctx context.Context) error {
	if singletonTracer, err := checkBeforeOperations(ctx); err != nil {
		return err
	} else {
		logf("%s: Shuttingdown TracerProvider", SDK_PREFIX_MSG)
		return singletonTracer.globalTracerProvider.Shutdown(ctx)
	}
}

func checkBeforeOperations(ctx context.Context) (*IpceiTracer, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%s: passed nil context", SDK_PREFIX_MSG)
	}

	if singletonTracer, err := checkSingletonTracerInstance(); err != nil {
		return nil, err
	} else {
		return singletonTracer, nil
	}
}

func checkSingletonTracerInstance() (*IpceiTracer, error) {
	if singletonInstance := getIpceiTracerInstance(); singletonInstance == nil {
		return nil, fmt.Errorf("%s: NOT INITIALIZED. Call traces.New() first", SDK_PREFIX_MSG)
	} else {
		return singletonInstance, nil
	}
}

func logf(format string, args ...any) {
	t, err := checkSingletonTracerInstance()

	if err != nil {
		log.Fatalf("%s: logf: nil instance", SDK_PREFIX_MSG)
	}
	if t.c.Verbose {
		log.Printf(format, args...)
	}
}
