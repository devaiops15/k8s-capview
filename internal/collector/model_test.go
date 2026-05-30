package collector

import "testing"

// Table-driven test — the idiomatic Go style. Each row is one case.
// See docs/DEVELOPING.md §4 for a walkthrough of how to read and extend this.
func TestMemGapMi(t *testing.T) {
	cases := []struct {
		name    string
		req     int64
		used    int64 // -1 means "no metrics"
		wantGap int64
	}{
		{"idle reservation", 2048, 512, 1536}, // reserves 2Gi, uses 512Mi → 1.5Gi idle
		{"over budget", 256, 400, -144},       // uses more than it reserves
		{"no metrics yields zero", 2048, -1, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := PodResource{MemReqMi: c.req, MemUsedMi: c.used}
			if got := p.MemGapMi(); got != c.wantGap {
				t.Errorf("MemGapMi() = %d, want %d", got, c.wantGap)
			}
		})
	}
}

// TestTotals checks the cluster-wide rollup, including the "no metrics" rule:
// if no node reports usage, totals report -1 (unknown) rather than 0.
func TestTotals(t *testing.T) {
	s := Snapshot{
		Nodes: []NodeResource{
			{CPUAllocM: 4000, MemAllocMi: 8000, CPUReqM: 1000, MemReqMi: 2000, CPUUsedM: 300, MemUsedMi: 1500},
			{CPUAllocM: 4000, MemAllocMi: 8000, CPUReqM: 2000, MemReqMi: 3000, CPUUsedM: 400, MemUsedMi: 2500},
		},
		Pods: make([]PodResource, 5),
	}
	tot := s.Totals()

	if tot.CPUAllocM != 8000 {
		t.Errorf("CPUAllocM = %d, want 8000", tot.CPUAllocM)
	}
	if tot.MemReqMi != 5000 {
		t.Errorf("MemReqMi = %d, want 5000", tot.MemReqMi)
	}
	if tot.CPUUsedM != 700 {
		t.Errorf("CPUUsedM = %d, want 700", tot.CPUUsedM)
	}
	if tot.NodeCount != 2 || tot.PodCount != 5 {
		t.Errorf("counts = %d nodes / %d pods, want 2 / 5", tot.NodeCount, tot.PodCount)
	}
}

// TestTotalsNoMetrics verifies usage collapses to -1 when no node has metrics.
func TestTotalsNoMetrics(t *testing.T) {
	s := Snapshot{Nodes: []NodeResource{
		{CPUAllocM: 4000, MemAllocMi: 8000, CPUUsedM: -1, MemUsedMi: -1},
	}}
	tot := s.Totals()
	if tot.CPUUsedM != -1 || tot.MemUsedMi != -1 {
		t.Errorf("usage = %d/%d, want -1/-1 (unknown)", tot.CPUUsedM, tot.MemUsedMi)
	}
}
