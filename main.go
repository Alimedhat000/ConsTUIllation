package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Alimedhat000/ConsTUIllation/internal/catalog"
	"github.com/Alimedhat000/ConsTUIllation/internal/lines"
)

const (
	hygURL                = "https://www.astronexus.com/downloads/catalogs/hygdata_v42.csv.gz"
	constelationLinesURL  = "https://raw.githubusercontent.com/ofrohn/d3-celestial/master/data/constellations.lines.json"
	hygPath               = "data/hyg.csv"
	constelationLinesPath = "data/lines.json"
	hygSize               = 34 * 1000 * 1000 // size in bytes
	width                 = 180
	height                = 45
	maxMag                = 5
	useColor              = false
)

// dots[row][column] is the braille bit for that sub-pixel
var dots = [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}

type cell struct {
	bits rune
	top  *catalog.Star // brightest star in this cell
}

func main() {
	if err := ensureHYG(hygPath, hygURL); err != nil {
		log.Fatal(err)
	}
	if err := ensureConstellationLines(constelationLinesPath, constelationLinesURL); err != nil {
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

	draw(stars, segs)
}

func project(ra, dec float64) (int, int) {
	return int((24 - ra) / 24 * (width*2 - 1)),
		int((90 - dec) / 180 * (height*4 - 1))
}

func draw(stars []catalog.Star, segs []lines.Segment) {
	var grid [height][width]cell

	for _, g := range segs {
		if math.Abs(g.Ra1-g.Ra2) > 12 {
			continue // crosses the map edge, skip for now
		}
		x0, y0 := project(g.Ra1, g.Dec1)
		x1, y1 := project(g.Ra2, g.Dec2)
		drawLine(&grid, x0, y0, x1, y1)
	}

	for i := range stars {
		s := &stars[i]
		if s.Mag > maxMag {
			continue
		}

		px, py := project(s.RA, s.Dec)

		c := &grid[py/4][px/2]
		c.bits |= dots[py%4][px%2]

		if c.top == nil || s.Mag < c.top.Mag {
			c.top = s
		}
	}

	for _, line := range grid {
		for _, c := range line {
			if c.top == nil {
				if c.bits == 0 {
					fmt.Print(" ")
				} else {
					fmt.Printf("\033[90m%c\033[0m", 0x2800+c.bits)
				}
				continue
			}

			sym := string(0x2800 + c.bits)

			switch {
			case c.top.Mag < 0:
				sym = "★"
			case c.top.Mag < 1:
				sym = "✦"
			case c.top.Mag < 2:
				sym = "•"
			case c.top.Mag < 3:
				sym = "·"
			}
			if useColor {
				fmt.Printf("\033[%sm%s\033[0m", colorOf(c.top.CI), sym)
			} else {
				fmt.Print(sym)
			}
		}
		fmt.Println("")
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func drawLine(grid *[height][width]cell, x0, y0, x1, y1 int) {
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
		if x0 >= 0 && x0 < width*2 && y0 >= 0 && y0 < height*4 {
			grid[y0/4][x0/2].bits |= dots[y0%4][x0%2]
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

func ensureHYG(path, url string) error {
	if info, err := os.Stat(path); err == nil {
		if info.Size() < hygSize {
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

	gz, err := gzip.NewReader(resp.Body)
	if err != nil {
		return fmt.Errorf("read gzip stream: %w", err)
	}
	defer gz.Close()

	tmp, err := os.CreateTemp(dir, "hyg-*.csv")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	n, err := io.Copy(tmp, gz)
	if err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if n == 0 {
		tmp.Close()
		return fmt.Errorf("download %s: empty csv", url)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func ensureConstellationLines(path, url string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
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

	tmp, err := os.CreateTemp(dir, "constellations-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	n, err := io.Copy(tmp, resp.Body)
	if err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if n == 0 {
		tmp.Close()
		return fmt.Errorf("download %s: empty csv", url)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
