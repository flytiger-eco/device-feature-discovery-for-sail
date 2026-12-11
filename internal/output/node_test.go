// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package output

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubernetesfake "k8s.io/client-go/kubernetes/fake"
)

func TestNodeOutputPatchesOnlyManagedLabels(t *testing.T) {
	client := kubernetesfake.NewSimpleClientset(&corev1.Node{ObjectMeta: metav1.ObjectMeta{
		Name: "node-a", Labels: map[string]string{"unrelated": "keep"},
	}})
	publisher := &nodeOutput{nodeName: "node-a", core: client, previous: make(map[string]string)}
	require.NoError(t, publisher.Output(context.Background(), map[string]string{"example.com/ppu.count": "8"}))
	node, err := client.CoreV1().Nodes().Get(context.Background(), "node-a", metav1.GetOptions{})
	require.NoError(t, err)
	require.Equal(t, "8", node.Labels["example.com/ppu.count"])
	require.Equal(t, "keep", node.Labels["unrelated"])

	actions := len(client.Actions())
	require.NoError(t, publisher.Output(context.Background(), map[string]string{"example.com/ppu.count": "8"}))
	require.Len(t, client.Actions(), actions+1, "an unchanged node should only be read")

	require.NoError(t, publisher.Output(context.Background(), map[string]string{"example.com/ppu.product": "PPU-X"}))
	node, err = client.CoreV1().Nodes().Get(context.Background(), "node-a", metav1.GetOptions{})
	require.NoError(t, err)
	require.NotContains(t, node.Labels, "example.com/ppu.count")
	require.Equal(t, "PPU-X", node.Labels["example.com/ppu.product"])
	require.Equal(t, "keep", node.Labels["unrelated"])
}
