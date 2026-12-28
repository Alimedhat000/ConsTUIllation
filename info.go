package main

import (
	"fmt"
	"math"
	"strings"
)

const infoW = 30

func boxTop(inner string) string {
	r := []rune(inner)
	if len(r) > infoW-2 {
		r = r[:infoW-2]
	}
	return "┌" + string(r) + strings.Repeat("─", infoW-2-len(r)) + "┐"
}

func boxRow(text string) string {
	r := []rune(text)
	if len(r) > infoW-4 {
		r = r[:infoW-4]
	}
	return "│ " + string(r) + strings.Repeat(" ", infoW-4-len(r)) + " │"
}

func (m model) infoBox() []string {
	ns, ew := 'N', 'E'
	if m.obs.Lat < 0 {
		ns = 'S'
	}
	if m.obs.Lon < 0 {
		ew = 'W'
	}
	lst := m.obs.LST()
	linesState, colorsState := "OFF", "OFF"
	if m.showLines {
		linesState = "ON"
	}
	if m.showColors {
		colorsState = "ON"
	}
	city := m.place
	if city == "" {
		city = "—"
	}

	return []string{
		boxTop("─ Sky Info"),
		boxRow("City: " + city),
		boxRow(fmt.Sprintf("Lat/Lon: %.2f°%c %.2f°%c", math.Abs(m.obs.Lat), ns, math.Abs(m.obs.Lon), ew)),
		boxRow("Time: " + m.obs.Time.UTC().Format("2006-01-02 15:04 UTC")),
		boxRow(fmt.Sprintf("LST: %02dh %02dm", int(lst), int(math.Mod(lst, 1)*60))),
		boxRow(fmt.Sprintf("Heading: %.0f°", m.heading)),
		boxRow(fmt.Sprintf("Mag<=%.1f Lines%s Colors%s", m.maxMag, linesState, colorsState)),
		"└" + strings.Repeat("─", infoW-2) + "┘",
	}
}

func (m model) infoSummary() []string {
	ns, ew := 'N', 'E'
	if m.obs.Lat < 0 {
		ns = 'S'
	}
	if m.obs.Lon < 0 {
		ew = 'W'
	}
	city := m.place
	if city == "" {
		city = "—"
	}
	lines := []string{
		city,
		fmt.Sprintf("%.1f°%c %.1f°%c  %s UTC", math.Abs(m.obs.Lat), ns, math.Abs(m.obs.Lon), ew, m.obs.Time.UTC().Format("15:04")),
		fmt.Sprintf("mag %.1f  hd %.0f°", m.maxMag, m.heading),
	}
	maxW := m.cols
	if maxW <= 0 || maxW > 36 {
		maxW = 36
	}
	for i, line := range lines {
		r := []rune(line)
		if len(r) > maxW {
			lines[i] = string(r[:maxW])
		}
	}
	return lines
}
