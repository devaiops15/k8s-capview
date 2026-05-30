// Package collector reads cluster resource data (read-only) and reconciles
// declared requests/limits against live usage from metrics-server.
//
// Everything in this package issues ONLY get/list calls. No create, update,
// patch, or delete is ever performed. See docs/RBAC.md for the minimal
// read-only Role this needs.
package collector

// Quantities are normalised to two base units for easy arithmetic and display:
//   - CPU    → milli-cores (m). 1 core = 1000m.
//   - Memory → mebibytes  (Mi). 1 Gi = 1024 Mi.

// PodResource is one pod's reconciled view: what it asks for vs what it uses.
type PodResource struct {
	Namespace string
	Name      string
	Node      string
	Phase     string // Running, Pending, ...

	CPUReqM   int64 // requested milli-cores (sum of containers)
	CPULimitM int64 // limit milli-cores (0 = unset)
	CPUUsedM  int64 // live usage milli-cores (-1 = no metrics)

	MemReqMi   int64 // requested mebibytes
	MemLimitMi int64 // limit mebibytes (0 = unset)
	MemUsedMi  int64 // live usage mebibytes (-1 = no metrics)
}

// MemGapMi is requested-minus-used memory. Positive = over-provisioned head-
// room that is reserved but idle (the "waste" signal). Negative = the pod
// uses more than it reserved (scheduling risk). Returns 0 if no metrics.
func (p PodResource) MemGapMi() int64 {
	if p.MemUsedMi < 0 {
		return 0
	}
	return p.MemReqMi - p.MemUsedMi
}

// CPUGapM is requested-minus-used CPU in milli-cores. Same semantics as MemGapMi.
func (p PodResource) CPUGapM() int64 {
	if p.CPUUsedM < 0 {
		return 0
	}
	return p.CPUReqM - p.CPUUsedM
}

// NodeResource is one node's capacity and the sum of what's scheduled on it.
type NodeResource struct {
	Name  string
	Ready bool
	Roles string // e.g. "control-plane" or "worker"

	CPUAllocM int64 // allocatable milli-cores
	MemAllocMi int64 // allocatable mebibytes

	CPUReqM  int64 // sum of pod requests scheduled here
	MemReqMi int64

	CPUUsedM  int64 // live node usage (-1 = no metrics)
	MemUsedMi int64

	PodCount int
}

// Snapshot is one full read of the cluster at a point in time.
type Snapshot struct {
	Nodes       []NodeResource
	Pods        []PodResource
	MetricsOK   bool   // false if metrics-server was unreachable
	Warning     string // non-fatal note shown in the UI footer
	CollectedAt string // RFC3339 timestamp for the header
}

// ClusterTotals aggregates a snapshot for the headline view.
type ClusterTotals struct {
	CPUAllocM int64
	MemAllocMi int64
	CPUReqM   int64
	MemReqMi  int64
	CPUUsedM  int64 // -1 if no metrics
	MemUsedMi int64
	NodeCount int
	PodCount  int
}

// Totals folds a snapshot down to cluster-wide numbers.
func (s Snapshot) Totals() ClusterTotals {
	t := ClusterTotals{NodeCount: len(s.Nodes), PodCount: len(s.Pods)}
	var usedKnown bool
	for _, n := range s.Nodes {
		t.CPUAllocM += n.CPUAllocM
		t.MemAllocMi += n.MemAllocMi
		t.CPUReqM += n.CPUReqM
		t.MemReqMi += n.MemReqMi
		if n.CPUUsedM >= 0 {
			t.CPUUsedM += n.CPUUsedM
			t.MemUsedMi += n.MemUsedMi
			usedKnown = true
		}
	}
	if !usedKnown {
		t.CPUUsedM, t.MemUsedMi = -1, -1
	}
	return t
}
