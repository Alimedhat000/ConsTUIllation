package main

import (
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/Alimedhat000/ConsTUIllation/internal/catalog"
	"github.com/Alimedhat000/ConsTUIllation/internal/lines"
	"github.com/Alimedhat000/ConsTUIllation/internal/sky"
)

type model struct {
	stars           []catalog.Star
	segs            []lines.Segment
	obs             sky.Observer
	heading         float64
	ratio           float64
	maxMag          float64
	showLines       bool
	showColors      bool
	place           string
	w, h            int // canvas size in character cells
	cols, rows      int // terminal size in character cells
	padTop, padLeft int
	offset          time.Duration
	speed           int
	lastTick        time.Time
}

var (
	speeds     = []float64{0, 1, 60, 600, 3600} // sky seconds per real second
	speedNames = []string{"paused", "real time", "1 min/s", "10 min/s", "1 h/s"}
)

type tickMsg time.Time

func tick(speed float64) tea.Cmd {
	d := time.Second
	if speed > 1 {
		d = 100 * time.Millisecond // smooth only when needed
	}
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd { return tick(speeds[m.speed]) }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.cols, m.rows = msg.Width, msg.Height
		skyRows := max(3, m.rows-2) // info box + separator + footer
		infoW := 8
		maxW := max(5, m.cols-infoW-1) // leave room for the info box
		// physical ratio = w / (h * cellAspect) = m.ratio
		m.h = max(3, min(skyRows, int(math.Floor(float64(maxW)/(2*m.ratio)))))
		m.w = min(msg.Width, max(5, int(math.Round(float64(m.h)*2*m.ratio))))
		m.padLeft = max(infoW+1, (m.cols-m.w)/2)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "left":
			m.heading -= 10
		case "right":
			m.heading += 10
		case "up":
			m.offset += time.Hour
			m.obs.Time = time.Now().Add(m.offset)
		case "down":
			m.offset -= time.Hour
			m.obs.Time = time.Now().Add(m.offset)
		case ",":
			m.speed = max(0, m.speed-1)
		case ".":
			m.speed = min(len(speeds)-1, m.speed+1)
		case "space":
			if m.speed == 0 {
				m.speed = 1
			} else {
				m.speed = 0
			}
		case "n": // back to now
			m.offset, m.speed = 0, 1
			m.obs.Time = time.Now()
		case "-", "[":
			m.maxMag -= magStep
			m.clampMag()
		case "+", "]":
			m.maxMag += magStep
			m.clampMag()
		case "l":
			m.showLines = !m.showLines
		case "c":
			m.showColors = !m.showColors
		}
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			m.handleClick(msg.X, msg.Y)
		}
	case tea.MouseMotionMsg:
		if msg.Button == tea.MouseLeft && msg.Y == m.rows-2 {
			m.setSlider(msg.X)
		}
	case tickMsg:
		now := time.Time(msg)
		if !m.lastTick.IsZero() {
			dt := now.Sub(m.lastTick)
			m.offset += time.Duration(float64(dt) * (speeds[m.speed] - 1))
		}
		m.lastTick = now
		m.obs.Time = now.Add(m.offset)
		return m, tick(speeds[m.speed])
	}
	return m, nil
}

func (m model) View() tea.View {
	s := ""
	if m.w > 0 && m.rows >= 3 {
		info := m.infoBox()
		skyLines := strings.Split(Draw(m.stars, m.segs, m.obs, m.w, m.h, 0, 0, renderOpts{
			heading:    m.heading,
			maxMag:     m.maxMag,
			showLines:  m.showLines,
			showColors: m.showColors,
		}), "\n")
		top := max(0, (m.rows-2-len(skyLines))/2)

		var b strings.Builder
		for i := range m.rows - 2 {
			pad := m.padLeft
			if i < len(info) && m.padLeft >= infoW {
				b.WriteString(info[i])
				pad -= infoW
			}
			if j := i - top; j >= 0 && j < len(skyLines) {
				b.WriteString(strings.Repeat(" ", max(0, pad)))
				b.WriteString(skyLines[j])
			}
			b.WriteByte('\n')
		}
		b.WriteString(m.controlsView())
		s = b.String()
	}
	v := tea.NewView(s)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}
