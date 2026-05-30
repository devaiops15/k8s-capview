// Command capview (⎈ capview) is a read-only terminal dashboard for any
// Kubernetes cluster. It shows live resource distribution — per node, per pod,
// the request-vs-usage gap, and cluster totals — using your kubeconfig and
// metrics-server. It never mutates the cluster (get/list only).
//
// Portability: point it at a different cluster by changing the kubeconfig /
// context — never the source. Resolution precedence (high → low):
//
//	--kubeconfig / --context flags
//	KUBECONFIG / CAPVIEW_CONTEXT env
//	a saved cluster in ~/.capview.yaml (--cluster NAME, or its `default:`)
//	default kube resolution (~/.kube/config, current-context)
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/devaiops15/k8s-capview/internal/collector"
	"github.com/devaiops15/k8s-capview/internal/config"
	"github.com/devaiops15/k8s-capview/internal/ui"
)

const usage = `capview — read-only live cluster resource dashboard (TUI)

USAGE
  capview [flags]

WHAT IT DOES
  Connects to a Kubernetes cluster with your kubeconfig and renders a live,
  read-only dashboard of where CPU and RAM are allocated. Four views: per-node
  distribution, a per-pod table, the request-vs-usage gap (right-sizing
  signal), and cluster totals. Auto-refreshes every 5s. It only ever issues
  get/list calls — it never creates, updates, or deletes anything.

FLAGS
  --kubeconfig PATH   Path to kubeconfig. Default: $KUBECONFIG, then ~/.kube/config.
  --context NAME      kube context to use. Default: the kubeconfig current-context.
  --cluster NAME      Use a saved cluster from ~/.capview.yaml.
  --config PATH       Config file location. Default: ~/.capview.yaml.
  -h, --help          Show this help.

PORTABILITY — point at another cluster
  One-off:
    capview --kubeconfig /path/to/other.yaml --context prod-admin
  Saved clusters (~/.capview.yaml):
    default: homelab
    clusters:
      homelab: { kubeconfig: ~/.kube/config,        context: default }
      prod-eu: { kubeconfig: ~/.kube/prod-eu.yaml,  context: prod-eu-admin }
  Then:
    capview --cluster prod-eu

PREREQUISITES
  * A kubeconfig reachable from this machine with read access to the cluster.
  * metrics-server running in-cluster (k3s ships it). Without it, spec columns
    still render and "used" columns are blank with a footer warning.
  * Minimal RBAC if you want a dedicated identity: get/list on nodes, pods, and
    metrics.k8s.io. See docs/RBAC.md.

KEYS (in-app)
  tab / ← →   switch views        1-5   jump to a view
  r           refresh now         q     quit
  Open the "About" tab for column meanings and setup steps.
`

func main() {
	var fl config.Flags
	var configPath string
	var showHelp bool

	flag.StringVar(&fl.Kubeconfig, "kubeconfig", "", "path to kubeconfig")
	flag.StringVar(&fl.Context, "context", "", "kube context name")
	flag.StringVar(&fl.Cluster, "cluster", "", "saved cluster name from config file")
	flag.StringVar(&configPath, "config", config.DefaultConfigPath(), "path to capview config file")
	flag.BoolVar(&showHelp, "help", false, "show help")
	flag.BoolVar(&showHelp, "h", false, "show help (shorthand)")
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	flag.Parse()

	if showHelp {
		fmt.Print(usage)
		return
	}

	file, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}
	target := config.Resolve(fl, file)

	col, err := collector.New(target.KubeconfigPath, target.Context)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialise cluster client: %v\n", err)
		fmt.Fprintln(os.Stderr, "hint: check --kubeconfig / --context, or run with --help")
		os.Exit(1)
	}

	p := tea.NewProgram(ui.New(col, target.ClusterLabel), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "ui error: %v\n", err)
		os.Exit(1)
	}
}
