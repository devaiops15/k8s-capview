package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// AppName is the branded application name shown in the header. It uses only
// plain ASCII so it renders identically on every terminal (Linux, macOS,
// Windows) regardless of font or Unicode support. ">_" evokes a shell prompt.
const AppName = ">_ capview"

const appTagline = "live Kubernetes resource & right-sizing view  --  read-only"

// asciiBanner is a figlet-style wordmark for the startup splash. Pure ASCII
// (letters drawn from _ | / \ ( ) ' .) — guaranteed to render anywhere.
const asciiBanner = `
   ___    __    ____  _   _  ____  ____  _    _
  / __)  /__\  (  _ \( \/ )(_  _)( ___)( \/\/ )
 ( (__  /(__)\  )___/ \  /  _)(_  )__)  )    (
  \___)(__)(__)(__)    \/  (____)(____)(__/\__)
`

// asciiBorder is an explicit ASCII box border (no Unicode box-drawing chars),
// so the splash frame looks right even on terminals/fonts that can't render
// the rounded/normal lipgloss borders.
var asciiBorder = lipgloss.Border{
	Top:         "-",
	Bottom:      "-",
	Left:        "|",
	Right:       "|",
	TopLeft:     "+",
	TopRight:    "+",
	BottomLeft:  "+",
	BottomRight: "+",
}

// splash is the startup banner shown until the first snapshot lands. It is the
// "verbose app name" view: the ASCII wordmark, the full tagline, and a status
// line — all centered in an ASCII-bordered box.
func splash(width int) string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("39")).
		Render(strings.Trim(asciiBanner, "\n"))

	name := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("39")).
		Render("c a p v i e w")

	sub := lipgloss.NewStyle().
		Foreground(colDim).
		Render(appTagline)

	connecting := lipgloss.NewStyle().
		Foreground(colAmber).
		Render("connecting to cluster ...")

	hint := lipgloss.NewStyle().
		Foreground(colDim).
		Render("press  q  to quit")

	box := lipgloss.NewStyle().
		Border(asciiBorder).
		BorderForeground(lipgloss.Color("39")).
		Padding(1, 4).
		Align(lipgloss.Center).
		Render(strings.Join([]string{title, name, "", sub, "", connecting, hint}, "\n"))

	if width < 1 {
		return box
	}
	return lipgloss.Place(width, lipgloss.Height(box)+2, lipgloss.Center, lipgloss.Center, box)
}
