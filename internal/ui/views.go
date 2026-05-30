package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/devaiops15/k8s-capview/internal/collector"
)

// tabHint returns the one/two-liner shown under each tab explaining what it
// means and how to read it.
func tabHint(t tab) string {
	switch t {
	case tabNodes:
		return "Per-node capacity vs reserved vs live usage. Bar = requested share of allocatable; green <65%, amber 65-85%, red >=85% (scheduling-tight)."
	case tabPods:
		return "Every active pod and what it reserves vs actually uses. CPUreq/MEMreq = guaranteed reservation; CPUuse/MEMuse = current consumption from metrics-server."
	case tabGap:
		return "Right-sizing signal: GAP = request - usage. Big positive (amber) = reserved-but-idle, safe to shrink. Negative (red) = uses more than reserved, raise the request."
	case tabTotals:
		return "Cluster-wide rollup. 'unreserved' is allocatable - requested: the headroom left for new pods to schedule (not the same as free/used)."
	case tabAbout:
		return "What this tool is, prerequisites, auth setup on a new machine, and how to point it at another cluster."
	}
	return ""
}

func (m Model) hintLine() string {
	return "  " + styHint.Render(tabHint(m.active)) + "\n\n"
}

// viewNodes — per-node distribution: capacity vs requested vs used, with bars.
func (m Model) viewNodes() string {
	var b strings.Builder
	b.WriteString(m.hintLine())
	if len(m.snap.Nodes) == 0 {
		b.WriteString(styDim.Render("  no nodes yet..."))
		return b.String()
	}
	for _, n := range m.snap.Nodes {
		status := lipgloss.NewStyle().Foreground(colGreen).Render("Ready")
		if !n.Ready {
			status = lipgloss.NewStyle().Foreground(colRed).Render("NotReady")
		}
		b.WriteString(styBold.Render("  "+padR(n.Name, 14)) +
			styDim.Render(padR("["+n.Roles+"]", 22)) + status +
			styDim.Render(fmt.Sprintf("   %d pods", n.PodCount)) + "\n")
		b.WriteString(fmt.Sprintf("    CPU   %s / %s   %s   used %s\n",
			padR(fmtCPU(n.CPUReqM), 6), padR(fmtCPU(n.CPUAllocM), 6),
			bar(n.CPUReqM, n.CPUAllocM, 28), fmtCPU(n.CPUUsedM)))
		b.WriteString(fmt.Sprintf("    RAM   %s / %s   %s   used %s\n\n",
			padR(fmtMem(n.MemReqMi), 6), padR(fmtMem(n.MemAllocMi), 6),
			bar(n.MemReqMi, n.MemAllocMi, 28), fmtMem(n.MemUsedMi)))
	}
	return b.String()
}

// viewPods — clean-rule table of every pod, sorted by node then namespace.
func (m Model) viewPods() string {
	pods := make([]collector.PodResource, len(m.snap.Pods))
	copy(pods, m.snap.Pods)
	sort.Slice(pods, func(i, j int) bool {
		if pods[i].Node != pods[j].Node {
			return pods[i].Node < pods[j].Node
		}
		if pods[i].Namespace != pods[j].Namespace {
			return pods[i].Namespace < pods[j].Namespace
		}
		return pods[i].Name < pods[j].Name
	})

	cols := []col{
		{"NAMESPACE", 16}, {"POD", 30}, {"NODE", 13},
		{"CPUreq", 7}, {"CPUuse", 7}, {"MEMreq", 8}, {"MEMuse", 8},
	}
	var b strings.Builder
	b.WriteString(m.hintLine())
	b.WriteString(headerRow(cols))
	b.WriteString(headerRule(cols))

	max := m.bodyRows()
	for i, p := range pods {
		if i >= max {
			b.WriteString(styDim.Render(fmt.Sprintf("  ... %d more pods - enlarge the terminal to see all\n", len(pods)-max)))
			break
		}
		b.WriteString(dataRow(cols,
			p.Namespace, p.Name, shortNode(p.Node),
			fmtCPU(p.CPUReqM), fmtCPU(p.CPUUsedM), fmtMem(p.MemReqMi), fmtMem(p.MemUsedMi)))
	}
	return b.String()
}

// viewGap — the right-sizing signal: pods whose requests most exceed usage.
func (m Model) viewGap() string {
	var b strings.Builder
	b.WriteString(m.hintLine())
	if !m.snap.MetricsOK {
		b.WriteString(lipgloss.NewStyle().Foreground(colAmber).Render(
			"  Needs metrics-server. Usage is unavailable, so the gap can't be computed."))
		return b.String()
	}
	pods := sortedPodsByMemGap(m.snap.Pods)

	cols := []col{
		{"NAMESPACE", 16}, {"POD", 30}, {"MEMreq", 8}, {"MEMuse", 8}, {"GAP", 9}, {"used|reserved", 18},
	}
	b.WriteString(headerRow(cols))
	b.WriteString(headerRule(cols))

	max := m.bodyRows()
	for i, p := range pods {
		if i >= max {
			break
		}
		gap := p.MemGapMi()
		var gapCell string
		switch {
		case gap < 0:
			gapCell = lipgloss.NewStyle().Foreground(colRed).Render(padR(fmtMem(gap), 9))
		case gap >= 512:
			gapCell = lipgloss.NewStyle().Foreground(colAmber).Render(padR("+"+fmtMem(gap), 9))
		default:
			gapCell = lipgloss.NewStyle().Foreground(colGreen).Render(padR("+"+fmtMem(gap), 9))
		}
		b.WriteString(fmt.Sprintf("  %s %s %s %s %s %s\n",
			padR(p.Namespace, 16), padR(p.Name, 30),
			padR(fmtMem(p.MemReqMi), 8), padR(fmtMem(p.MemUsedMi), 8),
			gapCell, gapMiniBar(p.MemUsedMi, p.MemReqMi)))
	}
	return b.String()
}

// viewTotals — the headline allocatable/requested/used rollup.
func (m Model) viewTotals() string {
	t := m.snap.Totals()
	var b strings.Builder
	b.WriteString(m.hintLine())
	b.WriteString(styBold.Render(fmt.Sprintf("  %d nodes  /  %d active pods\n\n", t.NodeCount, t.PodCount)))

	b.WriteString(styCol.Render("  CPU") + "\n")
	b.WriteString(fmt.Sprintf("    allocatable  %s\n", fmtCPU(t.CPUAllocM)))
	b.WriteString(fmt.Sprintf("    requested    %s   %s\n", padR(fmtCPU(t.CPUReqM), 6), bar(t.CPUReqM, t.CPUAllocM, 32)))
	b.WriteString(fmt.Sprintf("    used         %s\n", fmtCPU(t.CPUUsedM)))
	b.WriteString("    " + headroomLine(t.CPUReqM, t.CPUAllocM, fmtCPU) + "\n\n")

	b.WriteString(styCol.Render("  Memory") + "\n")
	b.WriteString(fmt.Sprintf("    allocatable  %s\n", fmtMem(t.MemAllocMi)))
	b.WriteString(fmt.Sprintf("    requested    %s   %s\n", padR(fmtMem(t.MemReqMi), 6), bar(t.MemReqMi, t.MemAllocMi, 32)))
	b.WriteString(fmt.Sprintf("    used         %s\n", fmtMem(t.MemUsedMi)))
	b.WriteString("    " + headroomLine(t.MemReqMi, t.MemAllocMi, fmtMem) + "\n")
	return b.String()
}

// --- clean-rule table helpers ---

type col struct {
	name  string
	width int
}

func headerRow(cols []col) string {
	var sb strings.Builder
	sb.WriteString("  ")
	for _, c := range cols {
		sb.WriteString(styCol.Render(padR(c.name, c.width)) + " ")
	}
	sb.WriteString("\n")
	return sb.String()
}

func headerRule(cols []col) string {
	var sb strings.Builder
	sb.WriteString("  ")
	for _, c := range cols {
		sb.WriteString(underline(c.width) + " ")
	}
	sb.WriteString("\n")
	return sb.String()
}

func dataRow(cols []col, vals ...string) string {
	var sb strings.Builder
	sb.WriteString("  ")
	for i, c := range cols {
		v := ""
		if i < len(vals) {
			v = vals[i]
		}
		sb.WriteString(padR(v, c.width) + " ")
	}
	sb.WriteString("\n")
	return sb.String()
}

// --- shared small helpers ---

func (m Model) bodyRows() int {
	r := m.height - 13 // header, tabs, rule, hint(2), col header+rule, footer, padding
	if r < 5 {
		return 5
	}
	return r
}

func shortNode(n string) string {
	if n == "" {
		return "<unscheduled>"
	}
	return n
}

func headroomLine(req, capacity int64, f func(int64) string) string {
	free := capacity - req
	p := 100 - pct(req, capacity)
	style := lipgloss.NewStyle().Foreground(colorForPct(pct(req, capacity)))
	return style.Render(fmt.Sprintf("unreserved %s  (%d%% of allocatable free to schedule)", f(free), p))
}

// gapMiniBar draws a tiny used|reserved meter for one pod.
func gapMiniBar(used, req int64) string {
	const w = 16
	if req <= 0 {
		return styDim.Render(strings.Repeat(".", w))
	}
	u := pct(used, req) * w / 100
	if u > w {
		u = w
	}
	usedSeg := lipgloss.NewStyle().Foreground(colGreen).Render(strings.Repeat("#", u))
	idleSeg := styDim.Render(strings.Repeat("-", w-u))
	return usedSeg + idleSeg
}
