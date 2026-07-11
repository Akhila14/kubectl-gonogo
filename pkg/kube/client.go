// Package kube connects to the cluster the way kubectl does and gathers the
// live objects the checks need.
package kube

import (
	"fmt"

	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/client-go/kubernetes"
)

// Client wraps a clientset plus the namespace resolved from the kubeconfig
// context and command-line flags, exactly as kubectl would resolve it.
type Client struct {
	Clientset kubernetes.Interface
	Namespace string
}

// NewClient builds a client from kubectl's standard config flags, honoring
// KUBECONFIG, --kubeconfig, --context, and --namespace.
func NewClient(flags *genericclioptions.ConfigFlags) (*Client, error) {
	restConfig, err := flags.ToRESTConfig()
	if err != nil {
		return nil, fmt.Errorf("loading kubeconfig: %w", err)
	}
	clientset, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("building Kubernetes client: %w", err)
	}
	namespace, _, err := flags.ToRawKubeConfigLoader().Namespace()
	if err != nil || namespace == "" {
		namespace = "default"
	}
	return &Client{Clientset: clientset, Namespace: namespace}, nil
}
