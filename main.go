package main

import (
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/Alimedhat000/ConsTUIllation/internal/catalog"
	"github.com/Alimedhat000/ConsTUIllation/internal/lines"
	"github.com/Alimedhat000/ConsTUIllation/internal/location"
	"github.com/Alimedhat000/ConsTUIllation/internal/sky"
)

const (
	hygURL                = "https://www.astronexus.com/downloads/catalogs/hygdata_v42.csv.gz"
	constelationLinesURL  = "https://raw.githubusercontent.com/ofrohn/d3-celestial/master/data/constellations.lines.json"
	hygPath               = "data/hyg.csv"
	constelationLinesPath = "data/lines.json"
	hygMinSize            = 33 * 1000 * 1000 // minimum valid size in bytes (v4.2 is ~33.9 MB)
)

type renderOpts struct {
	heading    float64
	maxMag     float64
	showLines  bool
	showColors bool
	info       []string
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

func (c *canvas) plot(px, py int) {
	if px < 0 || px >= c.w*2 || py < 0 || py >= c.h*4 {
		return
	}
	cell := &c.cells[py/4][px/2]
	cell.bits |= dots[py%4][px%2]
}

func main() {
	lat := flag.Float64("lat", 0, "latitude")
	lon := flag.Float64("lon", 0, "longitude")
	ratio := flag.Float64("ratio", 1.3, "sky width/height ratio (1 = circle, 0.5625 = 9:16 squished)")
	flag.Parse()

	set := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { set[f.Name] = true })
	var loc location.Location
	if !set["lat"] || !set["lon"] {
		var err error
		loc, err = location.Detect()
		if err != nil {
			log.Fatalf("could not detect location, use -lat and -lon: %v", err)
		}
		*lat, *lon = loc.Lat, loc.Lon
		// fmt.Println("Sky over", )
	}
	if *ratio <= 0 {
		log.Fatal("-ratio must be positive")
	}

	obs := sky.Observer{Lat: *lat, Lon: *lon, Time: time.Now()}

	if err := ensureAsset(hygPath, hygURL, hygMinSize, true); err != nil {
		log.Fatal(err)
	}
	if err := ensureAsset(constelationLinesPath, constelationLinesURL, 0, false); err != nil {
		log.Fatal(err)
	}

	stars, err := catalog.Load(hygPath)
	if err != nil {
		log.Fatal(err)
	}

	segs, err := lines.Load(constelationLinesPath)
	if err != nil {
		log.Fatal(err)
	}

	p := tea.NewProgram(model{
		stars:      stars,
		segs:       segs,
		obs:        obs,
		ratio:      *ratio,
		maxMag:     5.5,
		showLines:  true,
		showColors: true,
		place:      loc.City,
	})
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}

func project(o sky.Observer, ra, dec, heading float64, w, h int) (x, y int, visible bool) {
	alt, az := o.AltAz(ra, dec)
	if alt < 0 {
		return 0, 0, false
	}
	r := math.Tan((90 - alt) / 2 * math.Pi / 180) // 0 at zenith, 1 at horizon
	a := (az + heading) * math.Pi / 180
	rx := float64(w) - 1   // sub-pixel half-width  (center = w)
	ry := float64(h*2) - 1 // sub-pixel half-height (center = h*2)
	// looking up: north at the top, east on the LEFT
	x = int(math.Round(float64(w) - r*rx*math.Sin(a)))
	y = int(math.Round(float64(h*2) - r*ry*math.Cos(a)))
	return x, y, true
}

var tints = []string{"38;5;114", "38;5;213", "38;5;81", "38;5;215", "38;5;147", "38;5;203"}

func Draw(stars []catalog.Star, segs []lines.Segment, obs sky.Observer, w, h, padTop, padLeft int, opts renderOpts) string {
	c := newCanvas(w, h)
	indent := strings.Repeat(" ", padLeft)
	var b strings.Builder

	// for range padTop {
	// 	b.WriteByte('\n')
	// }

	const steps = 40
	if opts.showLines {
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
				x, y, visible := project(obs, g.Ra1+t*(g.Ra2-g.Ra1), g.Dec1+t*(g.Dec2-g.Dec1), opts.heading, w, h)
				if !visible {
					prev = false
					continue
				}
				if prev {
					c.line(px, py, x, y)
				}
				px, py, prev = x, y, true
			}
			ends := [2][2]float64{{g.Ra1, g.Dec1}, {g.Ra2, g.Dec2}}
			for _, e := range ends {
				x, y, ok := project(obs, e[0], e[1], opts.heading, w, h)
				if ok {
					c.cells[y/4][x/2].node = true
				}
			}
		}
	}

	for i := range stars {
		s := &stars[i]
		if s.Mag > opts.maxMag {
			continue
		}

		px, py, visible := project(obs, s.RA, s.Dec, opts.heading, w, h)
		if !visible {
			continue
		}

		cell := &c.cells[py/4][px/2]

		if cell.top == nil || s.Mag < cell.top.Mag {
			cell.top = s
		}
	}

	rx, ry := float64(w-1), float64(h*2-1)
	for d := 0; d < 360; d += 3 {
		a := float64(d) * math.Pi / 180
		x := int(math.Round(float64(w) - rx*math.Sin(a)))
		y := int(math.Round(float64(h*2) - ry*math.Cos(a)))
		c.cells[y/4][x/2].edge = true
	}
	for i, name := range "NESW" {
		a := (float64(i*90) + opts.heading) * math.Pi / 180
		x := int(math.Round(float64(w) - rx*math.Sin(a)))
		y := int(math.Round(float64(h*2) - ry*math.Cos(a)))
		c.cells[y/4][x/2].label = name
		c.cells[y/4][x/2].color = "96"

	}

	name := func(x, y int, s, color string) bool {
		return c.text(x+2, y, s, color) || c.text(x-1-len([]rune(s)), y, s, color)
	}

	for _, p := range sky.Bodies(obs.Time) {
		if px, py, ok := project(obs, p.RA, p.Dec, opts.heading, w, h); ok {
			x, y := px/2, py/4
			if c.cells[y][x].skip {
				continue
			}
			sym := []rune(p.Symbol)[0]
			if sym >= 0x1F000 { // wide emoji occupy two terminal columns
				if x+1 >= w {
					continue
				}
				c.cells[y][x] = cell{label: sym, color: p.Color}
				c.cells[y][x+1] = cell{skip: true}
				if !c.text(x+3, y, p.Name, p.Color) {
					c.text(x-1-len([]rune(p.Name)), y, p.Name, p.Color)
				}
			} else {
				c.cells[y][x].label, c.cells[y][x].color = sym, p.Color
				name(x, y, p.Name, p.Color)
			}
		}
	}

	for i, s := range stars {
		if s.Name == "" || s.Mag > 1.5 || s.Mag > opts.maxMag {
			continue
		}
		if px, py, ok := project(obs, s.RA, s.Dec, opts.heading, w, h); ok {
			color := tints[i%len(tints)]
			if name(px/2, py/4, s.Name, color) {
				c.cells[py/4][px/2].tint = color
			}
		}
	}

	for y, line := range c.cells {
		bright := func(i int) bool {
			return i >= 0 && i < len(line) && line[i].top != nil && line[i].top.Mag < 3
		}
		b.WriteString(indent)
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
				if opts.showColors && cell.top != nil {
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
				if opts.showColors {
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
		if y < h-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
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

func ensureAsset(path, url string, minSize int64, gzipped bool) error {
	if info, err := os.Stat(path); err == nil {
		if info.Size() >= minSize {
			return nil
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: unexpected status %s", url, resp.Status)
	}

	var src io.Reader = resp.Body
	if gzipped {
		gz, err := gzip.NewReader(resp.Body)
		if err != nil {
			return fmt.Errorf("read gzip stream: %w", err)
		}
		defer gz.Close()
		src = gz
	}

	tmp, err := os.CreateTemp(dir, filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	n, err := io.Copy(tmp, src)
	if err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if n == 0 || n < minSize {
		tmp.Close()
		return fmt.Errorf("download %s: short file (%d bytes)", url, n)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
