package cpumanager

import (
	"context"

	v1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
	"k8s.io/kubernetes/pkg/kubelet/cm/containermap"
	"k8s.io/kubernetes/pkg/kubelet/cm/cpumanager/state"
	"k8s.io/kubernetes/pkg/kubelet/cm/farmemtopologymanager"
	cmqos "k8s.io/kubernetes/pkg/kubelet/cm/qos"
	"k8s.io/kubernetes/pkg/kubelet/cm/topologymanager"
	"k8s.io/kubernetes/pkg/kubelet/config"
	"k8s.io/kubernetes/pkg/kubelet/lifecycle"
	"k8s.io/kubernetes/pkg/kubelet/status"
	"k8s.io/utils/cpuset"
)

type farMemManagerShim struct {
	m *farmemtopologymanager.Manager
}

func NewFarMemBasedCPUManager(m *farmemtopologymanager.Manager) Manager {
	return &farMemManagerShim{m: m}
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

// GetAllCPUs implements Manager.
func (f *farMemManagerShim) GetAllCPUs() cpuset.CPUSet {
	return f.m.GetAllCPUs()
}

// GetAllocatableCPUs implements Manager.
func (f *farMemManagerShim) GetAllocatableCPUs() cpuset.CPUSet {
	return f.m.GetAllocatableCPUs()
}

// GetCPUAffinity implements Manager.
func (f *farMemManagerShim) GetCPUAffinity(podUID string, containerName string) cpuset.CPUSet {
	return f.m.GetCPUAffinity(podUID, containerName)
}

// GetExclusiveCPUs implements Manager.
func (f *farMemManagerShim) GetExclusiveCPUs(podUID string, containerName string) cpuset.CPUSet {
	return f.m.GetExclusiveCPUs(podUID, containerName)
}

// GetPodTopologyHints implements Manager.
func (f *farMemManagerShim) GetPodTopologyHints(_ klog.Logger, pod *v1.Pod, _ lifecycle.Operation) map[string][]topologymanager.TopologyHint {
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

// GetPodCPUs implements Manager. It is about pod-level allocations, which we never make.
func (f *farMemManagerShim) GetPodCPUs(podUID string) cpuset.CPUSet {
	return cpuset.New()
}

// GetResourceIsolationLevel implements Manager.
func (f *farMemManagerShim) GetResourceIsolationLevel(pod *v1.Pod, container *v1.Container) cmqos.ResourceIsolationLevel {
	if f.m.GetExclusiveCPUs(string(pod.UID), container.Name).IsEmpty() {
		return cmqos.ResourceIsolationHost
	}
	return cmqos.ResourceIsolationContainer
}

// CanAllocateExclusively implements Manager.
func (f *farMemManagerShim) CanAllocateExclusively(res v1.ResourceName) bool {
	return res == v1.ResourceCPU
}
