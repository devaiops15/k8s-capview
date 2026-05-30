package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// viewAbout renders the in-app help: what the tool is, how to read each tab,
// prerequisites, auth setup on a new machine, and how to retarget clusters.
func (m Model) viewAbout() string {
	h := func(s string) string { return styCol.Render("  "+s) + "\n" }
	li := func(s string) string { return styDim.Render("    - ") + s + "\n" }
	code := func(s string) string {
		return lipgloss.NewStyle().Foreground(colGreen).Render("      "+s) + "\n"
	}
	p := func(s string) string { return "    " + styDim.Render(s) + "\n" }

	var b strings.Builder
	b.WriteString(m.hintLine())

	b.WriteString(h("What this is"))
	b.WriteString(p("A read-only TUI dashboard of cluster resource distribution. It only"))
	b.WriteString(p("issues get/list calls - it never creates, updates, or deletes anything."))
	b.WriteString("\n")

	b.WriteString(h("Tabs"))
	b.WriteString(li(styBold.Render("Nodes") + " - capacity vs reserved vs used, per node, with bars."))
	b.WriteString(li(styBold.Render("Pods") + " - every active pod: reservation vs live usage."))
	b.WriteString(li(styBold.Render("Req-vs-Used Gap") + " - biggest idle reservations first (shrink candidates)."))
	b.WriteString(li(styBold.Render("Cluster Totals") + " - allocatable vs requested vs used, plus headroom."))
	b.WriteString("\n")

	b.WriteString(h("Columns"))
	b.WriteString(li("CPUreq / MEMreq - guaranteed reservation the scheduler sets aside."))
	b.WriteString(li("CPUuse / MEMuse - current consumption (from metrics-server)."))
	b.WriteString(li("GAP - request minus usage. +amber = idle/shrinkable, -red = under-reserved."))
	b.WriteString(li("Bar colour - green <65%, amber 65-85%, red >=85% of allocatable."))
	b.WriteString("\n")

	b.WriteString(h("Prerequisites"))
	b.WriteString(li("A kubeconfig reachable from this machine with read access."))
	b.WriteString(li("metrics-server in-cluster for the 'used' columns (k3s ships it)."))
	b.WriteString("\n")

	b.WriteString(h("Auth on a new machine"))
	b.WriteString(p("1. Copy a kubeconfig that can reach the cluster, e.g.:"))
	b.WriteString(code("scp user@server:/etc/rancher/k3s/k3s.yaml ~/.kube/config"))
	b.WriteString(p("   then edit the server: line to the cluster's reachable IP/host."))
	b.WriteString(p("2. (Optional, least-privilege) apply docs/RBAC.md and use a"))
	b.WriteString(p("   token-bound kubeconfig instead of admin creds."))
	b.WriteString(p("3. Verify outside the app:  kubectl get nodes"))
	b.WriteString("\n")

	b.WriteString(h("Point at another cluster (portable)"))
	b.WriteString(code("capview --kubeconfig ~/.kube/prod.yaml --context prod-admin"))
	b.WriteString(p("Or save clusters in ~/.capview.yaml and use --cluster NAME."))
	b.WriteString(p("Full setup steps:  README.md and docs/SETUP.md.  Flags:  capview --help"))
	b.WriteString("\n")

	b.WriteString(h("Keys"))
	b.WriteString(li("tab / <  >  switch     1-5  jump     r  refresh now     q  quit"))
	return b.String()
}
