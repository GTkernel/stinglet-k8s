package memorymanager

import (
	"context"

	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/klog/v2"
	"k8s.io/kubernetes/pkg/kubelet/cm/containermap"
	"k8s.io/kubernetes/pkg/kubelet/cm/farmemtopologymanager"
	"k8s.io/kubernetes/pkg/kubelet/cm/memorymanager/state"
	cmqos "k8s.io/kubernetes/pkg/kubelet/cm/qos"
	"k8s.io/kubernetes/pkg/kubelet/cm/topologymanager"
	"k8s.io/kubernetes/pkg/kubelet/config"
	"k8s.io/kubernetes/pkg/kubelet/lifecycle"
	"k8s.io/kubernetes/pkg/kubelet/status"
)

func NewFarMemBasedMemoryManager(m *farmemtopologymanager.Manager) Manager {
	return &farMemManagerShim{m: m}
}

type farMemManagerShim struct {
	m *farmemtopologymanager.Manager
}

var _ Manager = &farMemManagerShim{}

// AddContainer implements Manager.
func (f *farMemManagerShim) AddContainer(_ klog.Logger, p *v1.Pod, c *v1.Container, containerID string) {
	// NOP because it gets called directly on the far memory manager.
}

// Allocate implements Manager.
func (f *farMemManagerShim) Allocate(_ context.Context, pod *v1.Pod, container *v1.Container, _ lifecycle.Operation) error {
	panic("unimplemented")
}

// GetAllocatableMemory implements Manager.
func (f *farMemManagerShim) GetAllocatableMemory(klog.Logger) []state.Block {
	return f.m.GetAllocatableMemory()
}

// GetMemory implements Manager.
func (f *farMemManagerShim) GetMemory(_ klog.Logger, podUID string, containerName string) []state.Block {
	return f.m.GetMemory(podUID, containerName)
}

// GetMemoryNUMANodes implements Manager.
func (f *farMemManagerShim) GetMemoryNUMANodes(_ klog.Logger, pod *v1.Pod, container *v1.Container) sets.Set[int] {
	return f.m.GetMemoryNUMANodes(pod, container)
}

// GetPodTopologyHints implements Manager.
func (f *farMemManagerShim) GetPodTopologyHints(klog.Logger, *v1.Pod, lifecycle.Operation) map[string][]topologymanager.TopologyHint {
	panic("unimplemented")
}

// GetTopologyHints implements Manager.
func (f *farMemManagerShim) GetTopologyHints(klog.Logger, *v1.Pod, *v1.Container, lifecycle.Operation) map[string][]topologymanager.TopologyHint {
	panic("unimplemented")
}

// RemoveContainer implements Manager.
func (f *farMemManagerShim) RemoveContainer(_ klog.Logger, containerID string) error {
	// NOP because it gets called directly on the far memory manager.
	return nil
}

// Start implements Manager.
func (f *farMemManagerShim) Start(_ context.Context, activePods ActivePodsFunc, sourcesReady config.SourcesReady, podStatusProvider status.PodStatusProvider, containerRuntime runtimeService, initialContainers containermap.ContainerMap) error {
	// NOP, we don't need this but external kubelet code might still call it.
	return nil
}

// State implements Manager.
func (f *farMemManagerShim) State() state.Reader {
	// In theory this isn't ever called. I'd rather do it a nop, but I don't know which state to
	// return. Hence we panic. If I ever see this panic being triggered, I'll think about actually
	// returning something.
	panic("unimplemented")
}

// AllocatePod implements Manager.
func (f *farMemManagerShim) AllocatePod(klog.Logger, *v1.Pod, lifecycle.Operation) error {
	panic("unimplemented")
}

// GetPodMemory implements Manager. It is about pod-level allocations, which we never make.
func (f *farMemManagerShim) GetPodMemory(klog.Logger, string) []state.Block {
	return nil
}

// GetResourceIsolationLevel implements Manager.
func (f *farMemManagerShim) GetResourceIsolationLevel(pod *v1.Pod, container *v1.Container) cmqos.ResourceIsolationLevel {
	if len(f.m.GetMemory(string(pod.UID), container.Name)) == 0 {
		return cmqos.ResourceIsolationHost
	}
	return cmqos.ResourceIsolationContainer
}

// CanAllocateExclusively implements Manager.
func (f *farMemManagerShim) CanAllocateExclusively(res v1.ResourceName) bool {
	return res == v1.ResourceMemory
}
