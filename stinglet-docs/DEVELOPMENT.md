# Building and testing Stinglet on CloudLab

Stinglet is a kubelet with a `unifiedFarMem` topology manager. It places a pod's
CPUs and memory on near and far (CPU-less, CXL-like) NUMA nodes, and passes a
per-node memory limit to the container runtime, which writes it to the
`memory.max_per_node` cgroup file.

## Branches

| Branch | What it is |
|---|---|
| `stinglet-1.38` | Stinglet on Kubernetes v1.38.0. Needs a real CPU-less NUMA node that exposes `access0/initiators` in sysfs. |
| `stinglet-fake-znuma-1.38` | The above, plus fake zNUMA support and the DCMFM integration. Use this on CloudLab. |

`RELEASE_CHANGELOG.md` in this folder lists what changed from v1.33.

## Node

Use the same bare-metal c220g5 or c240g5 node as for the kernel, running the
Stinglet kernel from `stinglet-linux` (see its `stinglet-docs/DEVELOPMENT.md`).
It also needs the Stinglet builds of CRI-O and crun, listening on
`/var/run/crio/crio.sock` with the `cgroupfs` cgroup manager, and `jq`. Run the
commands below on the node.

## Build

Any Go from 1.21 on the path will do. `GOTOOLCHAIN` fetches the version this
branch needs.

```bash
BRANCH=stinglet-fake-znuma-1.38   # the branch this file is on
git clone --depth 1 -b $BRANCH https://github.com/GTkernel/stinglet-k8s.git
cd stinglet-k8s

export GOTOOLCHAIN=go$(cat .go-version)
make WHAT=cmd/kubelet
```

The binary is `_output/bin/kubelet`.

## Run unit tests

From the source directory (`stinglet-k8s`):

```bash
go test ./pkg/kubelet/cm/... ./pkg/apis/core/v1/helper/qos/ k8s.io/component-helpers/resource
```

Run them after any change to the far-memory manager, the QoS code or the resource
helpers.

## Fake a far-memory node

Take node 1's CPUs offline so the kernel reports it as memory only. Stinglet
treats a memory-only node as far memory. The kubelet also refuses to start with
swap on. On c220g5, node 1's CPUs are 10-19 and 30-39; check with
`lscpu | grep NUMA`.

```bash
sudo swapoff -a
for c in $(seq 10 19) $(seq 30 39); do echo 0 | sudo tee /sys/devices/system/cpu/cpu$c/online >/dev/null; done
```

## Run the kubelet

This runs the kubelet on its own, with no control plane. It reads pods from a
directory. Run it from the source directory.

```bash
W=$PWD/run
mkdir -p $W/manifests $W/root
cat > $W/kubelet.yaml <<EOF
apiVersion: kubelet.config.k8s.io/v1beta1
kind: KubeletConfiguration
authentication: {webhook: {enabled: false}}   # not for production
authorization: {mode: AlwaysAllow}            # not for production
enableServer: false
readOnlyPort: 10255                           # not for production
address: 127.0.0.1
staticPodPath: $W/manifests
containerRuntimeEndpoint: unix:///var/run/crio/crio.sock
cgroupDriver: cgroupfs
cpuCFSQuota: false
topologyManagerPolicy: unifiedFarMem
featureGates:
  TopologyManagerPolicyAlphaOptions: true
  CPUManagerPolicyAlphaOptions: true
kubeReserved: {memory: 500Mi}
reservedMemory:
  - numaNode: 0
    limits: {memory: 600Mi}
reservedSystemCPUs: "0,1"
EOF

sudo systemd-run --unit=stinglet --collect $PWD/_output/bin/kubelet \
    --config=$W/kubelet.yaml --root-dir=$W/root --cert-dir=$W/pki --v=2
```

`reservedMemory` and `reservedSystemCPUs` keep memory and CPUs on node 0 for the
system. The unit is called `stinglet`; read its log with `sudo journalctl -u stinglet`.

## Try a pod with far memory

A container asks for far memory with an annotation named `<container>/far-mem`.
This pod gets 4304 MiB on node 0 and 4 GiB of far memory, so 8400 MiB in total.
It uses host networking so it does not depend on a CNI plugin.

```bash
cat > $W/manifests/demo.yaml <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: demo
  annotations:
    memhog/far-mem: 4Gi
spec:
  hostNetwork: true
  terminationGracePeriodSeconds: 1
  containers:
  - name: memhog
    image: mattedocker/memhog:v0
    args: ["-m", "8"]
    securityContext: {capabilities: {add: ["IPC_LOCK"]}}
    resources:
      requests: {cpu: "1", memory: 4304Mi}
      limits: {cpu: "1", memory: 4304Mi}
EOF

sleep 40
sudo journalctl -u stinglet --no-pager | grep "can admit container"
```

The log line lists the near node (`nNUMAs=[0]`) and the far node (`zNUMAs=[1]`) the
pod was placed on. Now read what the kernel enforces on the container:

```bash
cid=$(sudo crictl ps -q | head -1)
cg=/sys/fs/cgroup$(sudo crictl inspect $cid | jq -r .info.runtimeSpec.linux.cgroupsPath)
cat $cg/memory.max $cg/memory.max_per_node $cg/cpuset.mems
```

`memory.max` is 8808038400 (8400 MiB). `memory.max_per_node` has `0 4513071104`
(4304 MiB) and `1 4294967296` (4 GiB). `cpuset.mems` is `0-1`.

A request that no node combination can hold is rejected. Add this pod, wait, and
look for `NoNUMAComboFound`:

```bash
sed -e 's/name: demo/name: toobig/' -e 's#4Gi#500Gi#' -e 's/"8"/"1"/' $W/manifests/demo.yaml > $W/manifests/toobig.yaml
sleep 20
sudo journalctl -u stinglet --no-pager | grep "Pod admission denied" | tail -1
```

## DCMFM

On `stinglet-fake-znuma-1.38`, if `DCMFM_AGENT_ADDR` is set (for example
`http://127.0.0.1:4000`) in the kubelet's environment, a pod that does not fit in
the free far memory makes the kubelet ask the DCMFM Agent for more, then try again.
Without it the kubelet behaves as above.

## Clean up

```bash
rm $W/manifests/*
sleep 30
sudo systemctl stop stinglet
sudo crictl rmp -fa
for c in $(seq 10 19) $(seq 30 39); do echo 1 | sudo tee /sys/devices/system/cpu/cpu$c/online >/dev/null; done
sudo swapon -a
```
