package collector

import (
	"context"
	"fmt"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	metricsv "k8s.io/metrics/pkg/client/clientset/versioned"
)

// Collector holds the read-only clients. Build one with New, then call
// Snapshot repeatedly to poll.
type Collector struct {
	core    kubernetes.Interface
	metrics metricsv.Interface // may be nil if metrics-server clientset failed
}

// New builds a Collector from a kubeconfig path and context name (both empty
// = default resolution: $KUBECONFIG, then ~/.kube/config, current-context).
// It does not contact the cluster yet.
func New(kubeconfigPath, contextName string) (*Collector, error) {
	loading := clientcmd.NewDefaultClientConfigLoadingRules()
	if kubeconfigPath != "" {
		loading.ExplicitPath = kubeconfigPath
	}
	overrides := &clientcmd.ConfigOverrides{}
	if contextName != "" {
		overrides.CurrentContext = contextName
	}
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		loading, overrides,
	).ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("load kubeconfig: %w", err)
	}
	// Keep the UI snappy; a hung apiserver should surface as a warning, not a freeze.
	cfg.Timeout = 8 * time.Second

	core, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("build core client: %w", err)
	}
	c := &Collector{core: core}

	if mc, err := metricsv.NewForConfig(cfg); err == nil {
		c.metrics = mc
	}
	return c, nil
}

// Snapshot performs one full read-only poll: nodes, pods, and (best-effort)
// usage metrics, reconciled into a Snapshot.
func (c *Collector) Snapshot(ctx context.Context) (Snapshot, error) {
	snap := Snapshot{CollectedAt: time.Now().Format(time.RFC3339)}

	nodeList, err := c.core.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return snap, fmt.Errorf("list nodes: %w", err)
	}
	podList, err := c.core.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return snap, fmt.Errorf("list pods: %w", err)
	}

	// Live usage — best effort. If metrics-server is down we still render
	// specs and just mark usage columns unknown.
	nodeUsedCPU := map[string]int64{}
	nodeUsedMem := map[string]int64{}
	podUsedCPU := map[string]int64{} // key ns/name
	podUsedMem := map[string]int64{}
	if c.metrics != nil {
		if nm, err := c.metrics.MetricsV1beta1().NodeMetricses().List(ctx, metav1.ListOptions{}); err == nil {
			for _, m := range nm.Items {
				nodeUsedCPU[m.Name] = milliCPU(m.Usage.Cpu())
				nodeUsedMem[m.Name] = mibMem(m.Usage.Memory())
			}
			snap.MetricsOK = true
		} else {
			snap.Warning = "metrics-server unreachable — usage columns blank (specs still live)"
		}
		if pm, err := c.metrics.MetricsV1beta1().PodMetricses("").List(ctx, metav1.ListOptions{}); err == nil {
			for _, m := range pm.Items {
				var cpu, mem int64
				for _, cont := range m.Containers {
					cpu += milliCPU(cont.Usage.Cpu())
					mem += mibMem(cont.Usage.Memory())
				}
				podUsedCPU[m.Namespace+"/"+m.Name] = cpu
				podUsedMem[m.Namespace+"/"+m.Name] = mem
			}
		}
	} else {
		snap.Warning = "metrics clientset unavailable — usage columns blank (specs still live)"
	}

	// Build pods and tally per-node requests.
	nodeReqCPU := map[string]int64{}
	nodeReqMem := map[string]int64{}
	nodePodCount := map[string]int{}
	for i := range podList.Items {
		p := &podList.Items[i]
		// Skip terminal pods — they hold no live reservation.
		if p.Status.Phase == corev1.PodSucceeded || p.Status.Phase == corev1.PodFailed {
			continue
		}
		reqCPU, limCPU, reqMem, limMem := sumContainers(p)
		key := p.Namespace + "/" + p.Name
		pr := PodResource{
			Namespace:  p.Namespace,
			Name:       p.Name,
			Node:       p.Spec.NodeName,
			Phase:      string(p.Status.Phase),
			CPUReqM:    reqCPU,
			CPULimitM:  limCPU,
			MemReqMi:   reqMem,
			MemLimitMi: limMem,
			CPUUsedM:   -1,
			MemUsedMi:  -1,
		}
		if v, ok := podUsedCPU[key]; ok {
			pr.CPUUsedM = v
			pr.MemUsedMi = podUsedMem[key]
		}
		snap.Pods = append(snap.Pods, pr)

		if p.Spec.NodeName != "" {
			nodeReqCPU[p.Spec.NodeName] += reqCPU
			nodeReqMem[p.Spec.NodeName] += reqMem
			nodePodCount[p.Spec.NodeName]++
		}
	}

	for i := range nodeList.Items {
		n := &nodeList.Items[i]
		nr := NodeResource{
			Name:       n.Name,
			Ready:      nodeReady(n),
			Roles:      nodeRoles(n),
			CPUAllocM:  milliCPU(n.Status.Allocatable.Cpu()),
			MemAllocMi: mibMem(n.Status.Allocatable.Memory()),
			CPUReqM:    nodeReqCPU[n.Name],
			MemReqMi:   nodeReqMem[n.Name],
			CPUUsedM:   -1,
			MemUsedMi:  -1,
			PodCount:   nodePodCount[n.Name],
		}
		if v, ok := nodeUsedCPU[n.Name]; ok {
			nr.CPUUsedM = v
			nr.MemUsedMi = nodeUsedMem[n.Name]
		}
		snap.Nodes = append(snap.Nodes, nr)
	}

	sort.Slice(snap.Nodes, func(i, j int) bool { return snap.Nodes[i].Name < snap.Nodes[j].Name })
	return snap, nil
}

// sumContainers totals requests/limits across a pod's regular containers.
// Init containers are intentionally excluded (they don't hold a steady-state
// reservation under the default resource policy).
func sumContainers(p *corev1.Pod) (reqCPU, limCPU, reqMem, limMem int64) {
	for i := range p.Spec.Containers {
		r := p.Spec.Containers[i].Resources
		reqCPU += milliCPU(r.Requests.Cpu())
		limCPU += milliCPU(r.Limits.Cpu())
		reqMem += mibMem(r.Requests.Memory())
		limMem += mibMem(r.Limits.Memory())
	}
	return
}

func milliCPU(q *resource.Quantity) int64 {
	if q == nil {
		return 0
	}
	return q.MilliValue()
}

func mibMem(q *resource.Quantity) int64 {
	if q == nil {
		return 0
	}
	return q.Value() / (1024 * 1024)
}

func nodeReady(n *corev1.Node) bool {
	for _, c := range n.Status.Conditions {
		if c.Type == corev1.NodeReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

func nodeRoles(n *corev1.Node) string {
	const prefix = "node-role.kubernetes.io/"
	roles := ""
	for k := range n.Labels {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			r := k[len(prefix):]
			if roles == "" {
				roles = r
			} else {
				roles += "," + r
			}
		}
	}
	if roles == "" {
		return "worker"
	}
	return roles
}
