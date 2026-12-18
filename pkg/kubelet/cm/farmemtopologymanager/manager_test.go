package farmemtopologymanager

import (
	"context"
	"testing"
	"time"

	cadvisor "github.com/google/cadvisor/lib/model"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubeletconfig "k8s.io/kubernetes/pkg/kubelet/apis/config"
	"k8s.io/kubernetes/pkg/kubelet/lifecycle"
	"k8s.io/utils/cpuset"
)

const gib = uint64(1) << 30

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	node := cadvisor.Node{Id: 0, Memory: 16 * gib, Distances: []uint64{10}}
	for c := 0; c < 4; c++ {
		node.Cores = append(node.Cores, cadvisor.Core{Id: c, Threads: []int{c, c + 4}, UncoreCaches: []cadvisor.Cache{{Id: 0}}})
	}
	m, err := SimNew(&cadvisor.MachineInfo{Topology: []cadvisor.Node{node}},
		cpuset.New(),
		[]kubeletconfig.MemoryReservation{{NumaNode: 0, Limits: v1.ResourceList{v1.ResourceMemory: resource.MustParse("1Gi")}}},
		v1.ResourceList{v1.ResourceCPU: resource.MustParse("1"), v1.ResourceMemory: resource.MustParse("1Gi")},
		time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func guaranteedPod() *v1.Pod {
	res := v1.ResourceList{v1.ResourceCPU: resource.MustParse("2"), v1.ResourceMemory: resource.MustParse("1Gi")}
	return &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "p", UID: "uid", Annotations: map[string]string{}},
		Spec:       v1.PodSpec{Containers: []v1.Container{{Name: "c", Resources: v1.ResourceRequirements{Requests: res, Limits: res}}}},
	}
}

func admit(m *Manager, pod *v1.Pod, op lifecycle.Operation, dryRun bool) lifecycle.PodAdmitResult {
	return m.Admit(context.Background(), &lifecycle.PodAdmitAttributes{Pod: pod, Operation: op, DryRun: dryRun})
}

func TestAdmitOnlyAllocatesWhenAPodIsAdded(t *testing.T) {
	m, pod := newTestManager(t), guaranteedPod()
	free := func() uint64 { return m.topo.NNUMANodes[0].FreeBytes }
	before := free()

	if r := admit(m, pod, lifecycle.AddOperation, true); !r.Admit || free() != before {
		t.Fatalf("dry run: result %+v, free bytes %d, want %d", r, free(), before)
	}
	if r := admit(m, pod, lifecycle.AddOperation, false); !r.Admit || free() != before-gib {
		t.Fatalf("add: result %+v, free bytes %d, want %d", r, free(), before-gib)
	}
	cpus := m.GetExclusiveCPUs("uid", "c")
	if r := admit(m, pod, lifecycle.UpdateOperation, false); !r.Admit || free() != before-gib {
		t.Fatalf("update: result %+v, free bytes %d, want %d", r, free(), before-gib)
	}
	if got := m.GetExclusiveCPUs("uid", "c"); !got.Equals(cpus) || got.Size() != 2 {
		t.Fatalf("update changed CPUs from %s to %s", cpus, got)
	}
}

func TestAdmitPodLevelResources(t *testing.T) {
	m, pod := newTestManager(t), guaranteedPod()
	res := v1.ResourceList{v1.ResourceCPU: resource.MustParse("2"), v1.ResourceMemory: resource.MustParse("1Gi")}
	pod.Spec.Resources = &v1.ResourceRequirements{Requests: res, Limits: res}

	if r := admit(m, pod, lifecycle.AddOperation, false); !r.Admit || len(m.allocs) != 0 {
		t.Fatalf("want admission without pinning, got %+v with allocations %v", r, m.allocs)
	}
	pod.Annotations["c/far-mem"] = "1Gi"
	if r := admit(m, pod, lifecycle.AddOperation, false); r.Admit || r.RejectionType != lifecycle.RejectionInfeasible {
		t.Fatalf("want infeasible rejection, got %+v", r)
	}
}
