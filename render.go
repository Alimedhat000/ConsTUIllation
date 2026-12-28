package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/Alimedhat000/ConsTUIllation/internal/catalog"
	"github.com/Alimedhat000/ConsTUIllation/internal/lines"
	"github.com/Alimedhat000/ConsTUIllation/internal/sky"
)

const rad = math.Pi / 180

type renderOpts struct {
	heading    float64
	maxMag     float64
	showLines  bool
	showColors bool
}

// dots[row][column] is the braille bit for that sub-pixel
var dots = [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}

type cell struct {
	bits  rune
	top   *catalog.Star // brightest star in this cell
	label rune
	edge  bool
	node  bool
	skip  bool // second column of a two-column glyph in the previous cell
	color string
	tint  string
}

type canvas struct {
	w, h, step int
	cells      [][]cell
}

func newCanvas(w, h int) *canvas {
	rows := make([][]cell, h)
	for y := range rows {
		rows[y] = make([]cell, w)
	}
	return &canvas{w: w, h: h, cells: rows}
}

func (c *canvas) text(x, y int, s, color string) bool {
	r := []rune(s)
	if y < 0 || y >= c.h || x < 0 || x+len(r) > c.w {
		return false
	}
	for i := range r { // don't cover other labels or bright stars
		cl := c.cells[y][x+i]
		if cl.label != 0 || cl.skip || (cl.top != nil && cl.top.Mag < 3) {
			return false
		}
	}
	for i, ch := range r {
		c.cells[y][x+i].label, c.cells[y][x+i].color = ch, color
	}
	return true
}

func (c *canvas) labelBeside(x, y int, s, color string) bool {
	return c.text(x+2, y, s, color) || c.text(x-1-len([]rune(s)), y, s, color)
}

func (c *canvas) plot(px, py int) {
	if px < 0 || px >= c.w*2 || py < 0 || py >= c.h*4 {
		return
	}
	cell := &c.cells[py/4][px/2]
	cell.bits |= dots[py%4][px%2]
}

func (c *canvas) line(x0, y0, x1, y1 int) {
	dx := abs(x1 - x0)
	dy := abs(y1 - y0)

	sx := -1
	if x0 < x1 {
		sx = 1
	}

	sy := -1
	if y0 < y1 {
		sy = 1
	}

	err := dx - dy

	for {
		c.step++
		if c.step%3 == 0 {
			c.plot(x0, y0)
		}

		if x0 == x1 && y0 == y1 {
			break
		}

		e2 := 2 * err

		if e2 > -dy {
			err -= dy
			x0 += sx
		}

		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func project(o sky.Observer, ra, dec, heading float64, w, h int) (x, y int, visible bool) {
	alt, az := o.AltAz(ra, dec)
	if alt < 0 {
		return 0, 0, false
	}
	r := math.Tan((90 - alt) / 2 * rad) // 0 at zenith, 1 at horizon
	a := (az + heading) * rad
	rx := float64(w) - 1   // sub-pixel half-width  (center = w)
	ry := float64(h*2) - 1 // sub-pixel half-height (center = h*2)
	// looking up: north at the top, east on the LEFT
	x = int(math.Round(float64(w) - r*rx*math.Sin(a)))
	y = int(math.Round(float64(h*2) - r*ry*math.Cos(a)))
	return x, y, true
}

var tints = []string{"38;5;114", "38;5;213", "38;5;81", "38;5;215", "38;5;147", "38;5;203"}

func draw(stars []catalog.Star, segs []lines.Segment, obs sky.Observer, w, h int, opts renderOpts) string {
	c := newCanvas(w, h)
	if opts.showLines {
		c.drawLines(segs, obs, opts.heading)
	}
	c.drawStars(stars, obs, opts.maxMag, opts.heading)
	c.drawHorizon(opts.heading)
	c.drawBodies(obs, opts.heading)
	c.drawStarLabels(stars, obs, opts.maxMag, opts.heading)
	return c.render(opts.showColors)
}

func (c *canvas) drawLines(segs []lines.Segment, obs sky.Observer, heading float64) {
	const steps = 40
	for _, g := range segs {
		if g.Ra2-g.Ra1 > 12 {
			g.Ra2 -= 24
		} else if g.Ra1-g.Ra2 > 12 {
			g.Ra2 += 24
		}
		var px, py int
		var prev bool
		for i := 0; i <= steps; i++ {
			t := float64(i) / steps
			x, y, visible := project(obs, g.Ra1+t*(g.Ra2-g.Ra1), g.Dec1+t*(g.Dec2-g.Dec1), heading, c.w, c.h)
			if !visible {
				prev = false
				continue
			}
			if prev {
				c.line(px, py, x, y)
			}
			px, py, prev = x, y, true
		}
		for _, e := range [2][2]float64{{g.Ra1, g.Dec1}, {g.Ra2, g.Dec2}} {
			x, y, ok := project(obs, e[0], e[1], heading, c.w, c.h)
			if ok {
				c.cells[y/4][x/2].node = true
			}
		}
	}
}

func (c *canvas) drawStars(stars []catalog.Star, obs sky.Observer, maxMag, heading float64) {
	for i := range stars {
		s := &stars[i]
		if s.Mag > maxMag {
			continue
		}
		px, py, visible := project(obs, s.RA, s.Dec, heading, c.w, c.h)
		if !visible {
			continue
		}
		cl := &c.cells[py/4][px/2]
		if cl.top == nil || s.Mag < cl.top.Mag {
			cl.top = s
		}
	}
}

func (c *canvas) drawHorizon(heading float64) {
	w, h := c.w, c.h
	rx, ry := float64(w-1), float64(h*2-1)
	for d := 0; d < 360; d += 3 {
		a := float64(d) * rad
		x := int(math.Round(float64(w) - rx*math.Sin(a)))
		y := int(math.Round(float64(h*2) - ry*math.Cos(a)))
		c.cells[y/4][x/2].edge = true
	}
	for i, name := range "NESW" {
		a := (float64(i*90) + heading) * rad
		x := int(math.Round(float64(w) - rx*math.Sin(a)))
		y := int(math.Round(float64(h*2) - ry*math.Cos(a)))
		c.cells[y/4][x/2].label = name
		c.cells[y/4][x/2].color = "96"
	}
}

func (c *canvas) drawBodies(obs sky.Observer, heading float64) {
	for _, p := range sky.Bodies(obs.Time) {
		if px, py, ok := project(obs, p.RA, p.Dec, heading, c.w, c.h); ok {
			x, y := px/2, py/4
			cl := &c.cells[y][x]
			if cl.skip || cl.label >= 0x1F000 {
				continue
			}
			sym := []rune(p.Symbol)[0]
			if sym >= 0x1F000 { // wide emoji occupy two terminal columns
				if x+1 >= c.w {
					continue
				}
				c.cells[y][x] = cell{label: sym, color: p.Color}
				c.cells[y][x+1] = cell{skip: true}
				if !c.text(x+3, y, p.Name, p.Color) {
					c.text(x-1-len([]rune(p.Name)), y, p.Name, p.Color)
				}
			} else {
				cl.label, cl.color = sym, p.Color
				c.labelBeside(x, y, p.Name, p.Color)
			}
		}
	}
}

func (c *canvas) drawStarLabels(stars []catalog.Star, obs sky.Observer, maxMag, heading float64) {
	for i := range stars {
		s := &stars[i]
		if s.Name == "" || s.Mag > 1.5 || s.Mag > maxMag {
			continue
		}
		if px, py, ok := project(obs, s.RA, s.Dec, heading, c.w, c.h); ok {
			color := tints[i%len(tints)]
			if c.labelBeside(px/2, py/4, s.Name, color) {
				c.cells[py/4][px/2].tint = color
			}
		}
	}
}

func (c *canvas) render(showColors bool) string {
	var b strings.Builder
	for y, line := range c.cells {
		bright := func(i int) bool {
			return i >= 0 && i < len(line) && line[i].top != nil && line[i].top.Mag < 3
		}
		for x, cell := range line {
			switch {
			case cell.skip:
			case cell.label != 0:
				fmt.Fprintf(&b, "\033[%sm%c\033[0m", cell.color, cell.label)
			case cell.tint != "":
				sym := "●"
				if cell.node {
					sym = "○"
				}
				fmt.Fprintf(&b, "\033[%sm%s\033[0m", cell.tint, sym)
			case cell.node:
				if showColors && cell.top != nil {
					fmt.Fprintf(&b, "\033[%sm○\033[0m", colorOf(cell.top.CI))
				} else {
					b.WriteString("○")
				}
			case cell.top != nil:
				sym := "·"
				switch m := cell.top.Mag; {
				case m < 0:
					sym = "★"
				case m < 1:
					sym = "✦"
				case m < 2:
					sym = "•"
				case m < 3:
					sym = "·"
				}
				if showColors {
					fmt.Fprintf(&b, "\033[%sm%s\033[0m", colorOf(cell.top.CI), sym)
				} else {
					b.WriteString(sym)
				}
			case cell.edge:
				b.WriteString("\033[33m∘\033[0m")
			case cell.bits != 0 && !bright(x-1) && !bright(x+1):
				fmt.Fprintf(&b, "\033[2;34m%c\033[0m", 0x2800+cell.bits)
			default:
				b.WriteByte(' ')
			}
		}
		if y < c.h-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func colorOf(ci float64) string {
	switch {
	case ci < 0.3:
		return "94" // blue
	case ci > 1.0:
		return "91" // red
	case ci > 0.6:
		return "93" // yellow
	}
	return "97" // white
}
