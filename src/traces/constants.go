// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package traces

import "time"

// Default configuration values
const (
	DEFAULT_MAX_QUEUE_SIZE        = 100              // Max number of spans into buffer before exporting
	DEFAULT_MAX_EXPORT_BATCH_SIZE = 512              // Max number of spans to export in a single batch
	DEFAULT_EXPORT_TIMEOUT        = 30 * time.Second // Export timeout for the OTLP exporter (avoid blocking the application)
	DEFAULT_BATCH_TIMEOUT         = 10 * time.Second // Batch export periodic interval for the OTLP exporter (even if the batch is not full)
)

const (
	SDK_PREFIX_MSG                  = "IPCEI-TRACES-SDK"
	DEFAULT_SERVICE_NAME            = "ipcei-sdk-traces-test"
	DEFAULT_OTEL_COLLECTOR_ENDPOINT = "127.0.0.1:4318"
	DEFAULT_OTEL_SERVICE_VERSION    = "unknown"
	DEFAULT_OTEL_INSECURE           = false // The SDK can be used only in Secure Mode
	DEFAULT_OTEL_TYPE               = "traces"
	DEFAULT_VERBOSE_MODE            = false
	DEFAULT_NAMESPACE               = "unset-namespace"
	DEFAULT_POD_NAME                = "unset-podname"
	DEFAULT_NODE_NAME               = "unset-nodename"
	DEFAULT_K8S_CA_CERT_PATH        = "/var/run/secrets/kubernetes.io/serviceaccount/ca.crt"

	SDK_IP_KEY  = "request.client.ip"
	SDK_XFF_KEY = "request.x-forwarded-for"
)
