package resource

import (
	"testing"

	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestFarMemoryIsAddedToPodRequestsAndLimits(t *testing.T) {
	mem := func(q string) v1.ResourceList { return v1.ResourceList{v1.ResourceMemory: resource.MustParse(q)} }
	pod := &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{"a/far-mem": "2Gi"}},
		Spec: v1.PodSpec{Containers: []v1.Container{{
			Name:      "a",
			Resources: v1.ResourceRequirements{Requests: mem("1Gi"), Limits: mem("1Gi")},
		}}},
		Status: v1.PodStatus{ContainerStatuses: []v1.ContainerStatus{{
			Name:               "a",
			AllocatedResources: mem("1Gi"),
		}}},
	}
	for _, useStatus := range []bool{false, true} {
		opts := PodResourcesOptions{UseStatusResources: useStatus}
		for name, got := range map[string]v1.ResourceList{"requests": PodRequests(pod, opts), "limits": PodLimits(pod, opts)} {
			if want := resource.MustParse("3Gi"); got.Memory().Cmp(want) != 0 {
				t.Errorf("useStatus=%v: memory %s = %s, want %s", useStatus, name, got.Memory(), want.String())
			}
		}
	}
	if got, want := pod.Spec.Containers[0].Resources.Limits.Memory(), resource.MustParse("1Gi"); got.Cmp(want) != 0 {
		t.Errorf("pod spec was mutated: memory limit = %s, want %s", got, want.String())
	}
}

// A container whose only memory is far memory still declares a memory limit.
func TestFarMemoryCountsAsADeclaredMemoryLimit(t *testing.T) {
	zero := v1.ResourceList{v1.ResourceMemory: resource.MustParse("0")}
	for name, res := range map[string]v1.ResourceRequirements{"zero limit": {Requests: zero, Limits: zero}, "no limit": {}} {
		pod := &v1.Pod{
			ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{"a/far-mem": "2Gi"}},
			Spec:       v1.PodSpec{Containers: []v1.Container{{Name: "a", Resources: res}}},
		}
		got := PodLimits(pod, PodResourcesOptions{})
		if want := resource.MustParse("2Gi"); got.Memory().Cmp(want) != 0 {
			t.Errorf("%s: memory limit = %s, want %s", name, got.Memory(), want.String())
		}
	}
}

func TestFarMemoryIsNotAddedToAmountsFromAnotherSource(t *testing.T) {
	pod := &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{"a/far-mem": "2Gi"}},
		Spec:       v1.PodSpec{Containers: []v1.Container{{Name: "a"}}},
	}
	if got := AggregateContainerRequestsFromSource(pod, nil); !got.Memory().IsZero() {
		t.Errorf("memory = %s, want 0", got.Memory())
	}
}
