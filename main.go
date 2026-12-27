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
	maxMag                = 6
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

func draw(stars []catalog.Star, segs []lines.Segment) {
	var grid [height][width]cell

	for i := range stars {
		s := &stars[i]
		if s.Mag > maxMag {
			continue
		}

		px := int((24 - s.RA) / 24 * (width*2 - 1))
		py := int((90 - s.Dec) / 180 * (height*4 - 1))

		c := &grid[py/4][px/2]
		c.bits |= dots[py%4][px%2]

		if c.top == nil || s.Mag < c.top.Mag {
			c.top = s
		}
	}

	for _, g := range segs {
		if math.Abs(g.Ra1-g.Ra2) > 12 {
			continue // crosses the map edge, skip for now
		}
		// sample each line at 200 segments and change the sub-pixel that touches it
		for i := 0; i <= 200; i++ {
			t := float64(i) / 200
			ra := g.Ra1 + t*(g.Ra2-g.Ra1)
			dec := g.Dec1 + t*(g.Dec2-g.Dec1)
			px := int((24 - ra) / 24 * (width*2 - 1))
			py := int((90 - dec) / 180 * (height*4 - 1))
			grid[py/4][px/2].bits |= dots[py%4][px%2]
		}
	}

	for _, line := range grid {
		names := ""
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
			if c.top.Mag < 1.5 {
				sym = "★"
				names += "  " + c.top.Name
			} else if c.top.Mag < 3 {
				sym = "•"
			}
			fmt.Printf("\033[%sm%s\033[0m", colorOf(c.top.CI), sym)
		}
		fmt.Println(names)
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
