package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Shared palette. Greens=healthy, amber=watch, red=pressure.
var (
	colGreen = lipgloss.Color("42")
	colAmber = lipgloss.Color("214")
	colRed   = lipgloss.Color("196")
	colDim   = lipgloss.Color("244")
	colHead  = lipgloss.Color("39")

	styHeader = lipgloss.NewStyle().Bold(true).Foreground(colHead)
	styDim    = lipgloss.NewStyle().Foreground(colDim)
	styBold   = lipgloss.NewStyle().Bold(true)
	styCol    = lipgloss.NewStyle().Bold(true).Foreground(colHead) // table column headers
	styHint   = lipgloss.NewStyle().Italic(true).Foreground(colDim) // one-liner explanations
)

// All rendered glyphs in this file are plain ASCII so the dashboard looks the
// same on every terminal (Linux/macOS/Windows), regardless of font or Unicode
// support. (Go-source comments may use non-ASCII; only Render()ed strings matter.)

// rule draws a horizontal separator line across the given width.
func rule(width int) string {
	if width < 1 {
		width = 1
	}
	return styDim.Render(strings.Repeat("-", width))
}

// underline draws a header underline of n columns (for clean-rule tables).
func underline(n int) string {
	return styDim.Render(strings.Repeat("-", n))
}

// fmtCPU renders milli-cores as "1.20" cores, or "850m" under a core.
func fmtCPU(m int64) string {
	if m < 0 {
		return "  -  "
	}
	if m >= 1000 {
		return fmt.Sprintf("%.2f", float64(m)/1000)
	}
	return fmt.Sprintf("%dm", m)
}

// fmtMem renders mebibytes as Gi when >=1024, else Mi.
func fmtMem(mi int64) string {
	if mi < 0 {
		return "  -  "
	}
	if mi >= 1024 {
		return fmt.Sprintf("%.1fGi", float64(mi)/1024)
	}
	return fmt.Sprintf("%dMi", mi)
}

// pct returns part/whole as a percentage, guarding divide-by-zero.
func pct(part, whole int64) int {
	if whole <= 0 {
		return 0
	}
	return int(float64(part) / float64(whole) * 100)
}

// colorForPct picks the bar colour by utilisation band.
func colorForPct(p int) lipgloss.Color {
	switch {
	case p >= 85:
		return colRed
	case p >= 65:
		return colAmber
	default:
		return colGreen
	}
}

// bar draws a width-wide meter where `req` and `used` are overlaid on a
// `cap` track: filled portion = requested, and the percentage label reflects
// the requested fraction (the scheduling-relevant number).
func bar(req, capacity int64, width int) string {
	p := pct(req, capacity)
	filled := p * width / 100
	if filled > width {
		filled = width
	}
	c := colorForPct(p)
	full := lipgloss.NewStyle().Foreground(c).Render(strings.Repeat("#", filled))
	empty := styDim.Render(strings.Repeat("-", width-filled))
	return fmt.Sprintf("%s%s %3d%%", full, empty, p)
}

// padR right-pads s to n runes (truncating with a trailing ~ if too long).
func padR(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		if n <= 1 {
			return string(r[:n])
		}
		return string(r[:n-1]) + "~"
	}
	return s + strings.Repeat(" ", n-len(r))
}
