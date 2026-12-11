// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package output

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/klog/v2"
)

type nodeOutput struct {
	nodeName string
	core     kubernetes.Interface
	mu       sync.Mutex
	previous map[string]string
}

// ToNode creates a publisher that only changes labels produced by this
// process. All unrelated node labels are left untouched.
func ToNode(kubeconfig, nodeName string) (Output, error) {
	if nodeName == "" {
		return nil, fmt.Errorf("node name must not be empty")
	}
	config, err := rest.InClusterConfig()
	if kubeconfig != "" {
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
	}
	if err != nil {
		return nil, fmt.Errorf("create Kubernetes REST config: %w", err)
	}
	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}
	return &nodeOutput{nodeName: nodeName, core: client, previous: make(map[string]string)}, nil
}

func (n *nodeOutput) Output(ctx context.Context, labels map[string]string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	node, err := n.core.CoreV1().Nodes().Get(ctx, n.nodeName, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("get node %s: %w", n.nodeName, err)
	}
	changes := make(map[string]*string)
	for key, value := range labels {
		if node.Labels[key] != value {
			copy := value
			changes[key] = &copy
		}
	}
	for key := range n.previous {
		if _, retained := labels[key]; !retained {
			if _, exists := node.Labels[key]; exists {
				changes[key] = nil
			}
		}
	}
	if len(changes) == 0 {
		klog.V(4).Infof("Labels on node %s are unchanged", n.nodeName)
		n.previous = clone(labels)
		return nil
	}
	patch, err := json.Marshal(map[string]any{
		"metadata": map[string]any{"labels": changes},
	})
	if err != nil {
		return err
	}
	if _, err := n.core.CoreV1().Nodes().Patch(ctx, n.nodeName, types.MergePatchType, patch, metav1.PatchOptions{}); err != nil {
		return fmt.Errorf("patch labels on node %s: %w", n.nodeName, err)
	}
	n.previous = clone(labels)
	klog.Infof("Updated %d label changes on node %s", len(changes), n.nodeName)
	return nil
}

// Labels intentionally survive pod termination and rollouts.
func (n *nodeOutput) Cleanup() error { return nil }

func clone(labels map[string]string) map[string]string {
	result := make(map[string]string, len(labels))
	for key, value := range labels {
		result[key] = value
	}
	return result
}
