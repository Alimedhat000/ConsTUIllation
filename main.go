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
	"syscall"
	"time"
	"unsafe"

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
	maxMag                = 4
	useColor              = false
)

// dots[row][column] is the braille bit for that sub-pixel
var dots = [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}

type cell struct {
	bits rune
	top  *catalog.Star // brightest star in this cell
}

type canvas struct {
	w, h  int
	cells [][]cell
}

func newCanvas(w, h int) *canvas {
	rows := make([][]cell, h)
	for y := range rows {
		rows[y] = make([]cell, w)
	}
	return &canvas{w: w, h: h, cells: rows}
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
	ratio := flag.Float64("ratio", 1, "sky width/height ratio (1 = astroterm-style circle, 0.5625 = 9:16 squished)")
	flag.Parse()

	set := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { set[f.Name] = true })

	if !set["lat"] || !set["lon"] {
		loc, err := location.Detect()
		if err != nil {
			log.Fatalf("could not detect location, use -lat and -lon: %v", err)
		}
		*lat, *lon = loc.Lat, loc.Lon
		fmt.Println("Sky over", loc.City)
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

	if *ratio <= 0 {
		log.Fatal("-ratio must be positive")
	}

	rows, cols, cellAspect := terminalSize()
	h := int(math.Floor(float64(cols) / (cellAspect * *ratio)))
	if h > rows {
		h = rows
	}
	if h < 10 {
		h = 10
	}
	w := int(math.Round(float64(h) * cellAspect * *ratio))
	if w > cols {
		w = cols
	}
	if w < 5 {
		w = 5
	}

	padTop := (rows - h) / 2
	if padTop < 0 {
		padTop = 0
	}
	padLeft := (cols - w) / 2
	if padLeft < 0 {
		padLeft = 0
	}

	draw(stars, segs, obs, w, h, padTop, padLeft)
}

type winsize struct {
	Row, Col, Xpixel, Ypixel uint16
}

func terminalSize() (rows, cols int, cellAspect float64) {
	rows, cols, cellAspect = 45, 80, 2.0
	var ws winsize
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, os.Stdout.Fd(),
		uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws)))
	if errno != 0 || ws.Row == 0 || ws.Col == 0 {
		return
	}
	rows, cols = int(ws.Row), int(ws.Col)
	if ws.Xpixel > 0 && ws.Ypixel > 0 {
		aspect := (float64(ws.Ypixel) / float64(ws.Row)) / (float64(ws.Xpixel) / float64(ws.Col))
		if aspect > 0.5 && aspect < 5 {
			cellAspect = aspect
		}
	}
	return
}

func project(o sky.Observer, ra, dec float64, w, h int) (x, y int, visible bool) {
	alt, az := o.AltAz(ra, dec)
	if alt < 0 {
		return 0, 0, false
	}
	r := math.Tan((90 - alt) / 2 * math.Pi / 180) // 0 at zenith, 1 at horizon
	a := az * math.Pi / 180
	rx := float64(w) - 1   // sub-pixel half-width  (center = w)
	ry := float64(h*2) - 1 // sub-pixel half-height (center = h*2)
	// looking up: north at the top, east on the LEFT
	x = int(math.Round(float64(w) - r*rx*math.Sin(a)))
	y = int(math.Round(float64(h*2) - r*ry*math.Cos(a)))
	return x, y, true
}

func draw(stars []catalog.Star, segs []lines.Segment, obs sky.Observer, w, h, padTop, padLeft int) {
	c := newCanvas(w, h)
	indent := strings.Repeat(" ", padLeft)
	for range padTop {
		fmt.Println()
	}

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
			x, y, visible := project(obs, g.Ra1+t*(g.Ra2-g.Ra1), g.Dec1+t*(g.Dec2-g.Dec1), w, h)
			if !visible {
				prev = false
				continue
			}
			if prev {
				c.line(px, py, x, y)
			}
			px, py, prev = x, y, true
		}
	}

	for i := range stars {
		s := &stars[i]
		if s.Mag > maxMag {
			continue
		}

		px, py, visible := project(obs, s.RA, s.Dec, w, h)
		if !visible {
			continue
		}

		cell := &c.cells[py/4][px/2]
		cell.bits |= dots[py%4][px%2]

		if cell.top == nil || s.Mag < cell.top.Mag {
			cell.top = s
		}
	}

	for _, line := range c.cells {
		fmt.Print(indent)
		for _, cell := range line {
			if cell.top == nil {
				if cell.bits == 0 {
					fmt.Print(" ")
				} else if useColor {
					fmt.Printf("\033[90m%c\033[0m", 0x2800+cell.bits)
				} else {
					fmt.Printf("%c", 0x2800+cell.bits)
				}
				continue
			}

			sym := string(0x2800 + cell.bits)

			switch {
			case cell.top.Mag < 0:
				sym = "★"
			case cell.top.Mag < 1:
				sym = "✦"
			case cell.top.Mag < 2:
				sym = "•"
			case cell.top.Mag < 3:
				sym = "·"
			}
			if useColor {
				fmt.Printf("\033[%sm%s\033[0m", colorOf(cell.top.CI), sym)
			} else {
				fmt.Print(sym)
			}
		}
		fmt.Println()
	}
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
		c.plot(x0, y0)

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
