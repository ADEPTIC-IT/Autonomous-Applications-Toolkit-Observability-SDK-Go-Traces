// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package traces

import (
	"os"
)

type PodMetadata struct {
	Namespace string
	PodName   string
	NodeName  string
}

func overrideK8sMetadataIfPresent(cfg *Config) {
	namespaceOverride := os.Getenv("NAMESPACE")
	if namespaceOverride == "" {
		nsBytes, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/namespace")
		if (err == nil) && (len(nsBytes) > 0) {
			cfg.PodMetadata.Namespace = string(nsBytes)
		}
	} else {
		cfg.PodMetadata.Namespace = namespaceOverride
	}

	podNameOverride := os.Getenv("POD_NAME")
	if podNameOverride == "" {
		podName, err := os.Hostname()
		if err == nil {
			cfg.PodMetadata.PodName = podName
		}
	} else {
		cfg.PodMetadata.PodName = podNameOverride
	}

	nodeNameOverride := os.Getenv("NODE_NAME")
	if nodeNameOverride != "" {
		cfg.PodMetadata.NodeName = nodeNameOverride
	}
}
