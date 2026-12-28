package main

import (
	"fmt"
	"math"
	"strings"
)

const (
	minMag     = 0.0
	maxMag     = 8.0
	speedX     = 46
	speedW     = 17
	magStep    = 0.5
	sliderW    = 24
	linesBtnW  = len("[ Lines: OFF ]")
	colorsBtnW = len("[ Colors: OFF ]")
)

func (m model) sliderX() int { return len("Maxmag ") }

func (m model) linesBtnX() int  { return 0 }
func (m model) colorsBtnX() int { return linesBtnW + 2 }

func (m model) controlsView() string {
	slot := int(math.Round((m.maxMag - minMag) / (maxMag - minMag) * float64(sliderW-1)))
	bar := make([]rune, sliderW)
	for i := range bar {
		bar[i] = '─'
	}
	if slot >= 0 && slot < sliderW {
		bar[slot] = '●'
	}
	slider := fmt.Sprintf("Maxmag %s %4.1f", string(bar), m.maxMag)

	linesState, colorsState := "OFF", "OFF"
	if m.showLines {
		linesState = "ON"
	}
	if m.showColors {
		colorsState = "ON"
	}
	buttons := fmt.Sprintf("[ Lines: %-3s ]  [ Colors: %-3s ]  ←/→ pan · ↑/↓ time · ,/. speed · space pause · f full · n now · q quit",
		linesState, colorsState)

	sb := []rune(strings.Repeat("─", speedW))
	sb[m.speed*(speedW-1)/(len(speeds)-1)] = '●'

	return slider + "    Speed " + string(sb) + " " + speedNames[m.speed] + "\n" + buttons
}

func (m *model) setMagFromX(x int) {
	pos := x - m.sliderX()
	if pos < 0 {
		pos = 0
	}
	if pos >= sliderW {
		pos = sliderW - 1
	}
	mag := minMag + float64(pos)/(sliderW-1)*(maxMag-minMag)
	m.maxMag = math.Round(mag/magStep) * magStep
}

func (m *model) handleClick(x, y int) {
	if y == m.rows-2 {
		m.setSlider(x)
		return
	}
	if y != m.rows-1 {
		return
	}
	if x >= m.linesBtnX() && x < m.linesBtnX()+linesBtnW {
		m.showLines = !m.showLines
	}
	if x >= m.colorsBtnX() && x < m.colorsBtnX()+colorsBtnW {
		m.showColors = !m.showColors
	}
}

func (m *model) clampMag() {
	if m.maxMag < minMag {
		m.maxMag = minMag
	}
	if m.maxMag > maxMag {
		m.maxMag = maxMag
	}
}

func (m *model) setSlider(x int) {
	if x < speedX {
		m.setMagFromX(x)
		return
	}
	step := float64(speedW-1) / float64(len(speeds)-1)
	i := int(math.Round(float64(x-speedX) / step))
	m.speed = min(len(speeds)-1, i)
}
