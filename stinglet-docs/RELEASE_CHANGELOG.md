# Kubernetes release changes

Upstream changes between the Kubernetes releases this kubelet is carried on, and
their effect on the Stinglet changes. Newest first.

## 1.33.0 to 1.38.0

The far memory placement logic is unchanged. The work is in new interfaces,
rewritten accounting code and a new admission flow.

Build and interfaces:

- Go 1.24 is now 1.27.
- cAdvisor moved from `github.com/google/cadvisor/info/v1` to
  `github.com/google/cadvisor/lib/model`.
- The CRI protobufs are no longer generated with gogo. `api.pb.go` is
  regenerated with `max_per_mem_in_bytes`, still field 11.
- The CPU and memory manager, topology manager, `Admit()` and container lifecycle
  methods take a context or logger, and some take the admission operation. The
  managers gained `AllocatePod`, `GetPodCPUs`, `GetPodMemory`,
  `GetResourceIsolationLevel` and `CanAllocateExclusively`. Both shims implement
  them, and the far memory manager gained `Name` and `CompleteAdmit`.
- The scheduling algorithm moved to `SchedulingAlgorithm.SchedulePod`.
  `SimSchedulePod` is rewritten on top of it.

Far memory accounting:

- QoS computation was rewritten to classify one container at a time. Far memory
  is added to each container's request and limit before it is classified.
- Pod resource aggregation in `component-helpers` was restructured. Far memory is
  added to regular containers there, but not in
  `AggregateContainerRequestsFromSource`.
- 1.38 omits a pod's memory limit unless every container declares one. A
  container's far memory counts as declaring it, otherwise a container with a
  zero memory limit leaves the pod cgroup unlimited.

Admission:

- `Admit()` is now also called for updates to running pods, and can be a dry
  run. Stinglet only allocates when a pod is added.
- In-place resize is GA. The shims report exclusive CPU and memory allocation, so
  upstream refuses resizes of Guaranteed pods as `Infeasible`.
- Pod-level resources are on by default. Such pods are not pinned, and are
  rejected if they also request far memory.

Tested on a CloudLab c220g5 with node 1's CPUs offline, with the Stinglet 6.18
kernel and CRI-O 1.33:

- 1.33 and 1.38 enforce the same memory limits and `memory.max_per_node`.
- Resizes are refused.
- DCMFM growth, with Pangaea's fake CXL backend, works with the DCMFM changes
  rebased onto 1.38.
