package ui

import (
	"context"
	"sort"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/devaiops15/k8s-capview/internal/collector"
)

type tab int

const (
	tabNodes tab = iota
	tabPods
	tabGap
	tabTotals
	tabAbout
	tabCount
)

var tabNames = []string{"Nodes", "Pods", "Req-vs-Used Gap", "Cluster Totals", "About"}

const refreshInterval = 5 * time.Second

// snapshotMsg carries a fresh poll result (or an error) into Update.
type snapshotMsg struct {
	snap collector.Snapshot
	err  error
}
type tickMsg struct{}

// Model is the Bubble Tea root model.
type Model struct {
	col      *collector.Collector
	cluster  string // label shown in the header
	snap     collector.Snapshot
	err      error
	active   tab
	width    int
	height   int
	loading  bool
	lastOK   string // timestamp of last successful poll
	pollSeq  int    // count of successful polls (drives "connecting…" vs "live")
}

// New builds the UI model around a read-only collector. clusterLabel names the
// target cluster in the header (e.g. a saved-cluster name or the context).
func New(col *collector.Collector, clusterLabel string) Model {
	return Model{col: col, cluster: clusterLabel, loading: true}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.poll(), tick())
}

// poll runs one read-only snapshot off the UI thread.
func (m Model) poll() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		snap, err := m.col.Snapshot(ctx)
		return snapshotMsg{snap: snap, err: err}
	}
}

func tick() tea.Cmd {
	return tea.Tick(refreshInterval, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "tab", "right", "l":
			m.active = (m.active + 1) % tabCount
			return m, nil
		case "shift+tab", "left", "h":
			m.active = (m.active - 1 + tabCount) % tabCount
			return m, nil
		case "1", "2", "3", "4", "5":
			if t := tab(msg.String()[0] - '1'); t < tabCount {
				m.active = t
			}
			return m, nil
		case "r":
			m.loading = true
			return m, m.poll()
		}

	case snapshotMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.err = nil
			m.snap = msg.snap
			m.lastOK = time.Now().Format("15:04:05")
			m.pollSeq++
		}
		return m, nil

	case tickMsg:
		return m, tea.Batch(m.poll(), tick())
	}
	return m, nil
}

func (m Model) View() string {
	if m.width == 0 {
		return "starting..."
	}
	// Show the branded splash until the first successful poll lands (or an
	// early error), so launch feels intentional rather than a blank flash.
	if m.pollSeq == 0 && m.err == nil {
		return splash(m.width)
	}
	header := m.renderHeader()
	tabs := m.renderTabs()

	var body string
	switch m.active {
	case tabNodes:
		body = m.viewNodes()
	case tabPods:
		body = m.viewPods()
	case tabGap:
		body = m.viewGap()
	case tabTotals:
		body = m.viewTotals()
	case tabAbout:
		body = m.viewAbout()
	}

	footer := m.renderFooter()
	return lipgloss.JoinVertical(lipgloss.Left, header, tabs, rule(m.width), body, "", footer)
}

func (m Model) renderHeader() string {
	left := styHeader.Render("  "+AppName) +
		styDim.Render("  -  read-only live resource dashboard")
	right := m.connBadge() + styDim.Render("  cluster ") +
		styBold.Render(m.cluster) + styDim.Render("  -  "+m.lastOK)
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + lipgloss.NewStyle().Width(gap).Render("") + right
}

// connBadge shows the live connection state as an ASCII marker + word.
func (m Model) connBadge() string {
	switch {
	case m.err != nil:
		return lipgloss.NewStyle().Foreground(colRed).Render("[*] reconnecting ")
	case m.pollSeq == 0:
		return lipgloss.NewStyle().Foreground(colAmber).Render("[*] connecting ")
	default:
		return lipgloss.NewStyle().Foreground(colGreen).Render("[*] live ")
	}
}

func (m Model) renderTabs() string {
	parts := make([]string, len(tabNames))
	for i, name := range tabNames {
		s := lipgloss.NewStyle().Padding(0, 2)
		if tab(i) == m.active {
			s = s.Bold(true).Foreground(lipgloss.Color("0")).Background(colHead)
		} else {
			s = s.Foreground(colDim)
		}
		parts[i] = s.Render(name)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

func (m Model) renderFooter() string {
	help := styDim.Render(" [tab/<>] switch   [1-5] jump   [r] refresh   [q] quit   (open About for help) ")
	warn := ""
	if m.err != nil {
		warn = lipgloss.NewStyle().Foreground(colRed).Render(" ERROR: " + m.err.Error())
	} else if m.snap.Warning != "" {
		warn = lipgloss.NewStyle().Foreground(colAmber).Render(" [!] " + m.snap.Warning)
	}
	return help + warn
}

// sortedPodsByMemGap returns pods ordered by largest idle reservation first
// (the right-sizing signal). Pods without metrics sort last.
func sortedPodsByMemGap(pods []collector.PodResource) []collector.PodResource {
	out := make([]collector.PodResource, len(pods))
	copy(out, pods)
	sort.Slice(out, func(i, j int) bool {
		return out[i].MemGapMi() > out[j].MemGapMi()
	})
	return out
}
