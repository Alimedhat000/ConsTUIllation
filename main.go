package main

import (
	"compress/gzip"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	hygURL  = "https://www.astronexus.com/downloads/catalogs/hygdata_v42.csv.gz"
	hygPath = "data/hyg.csv"
	hygSize = 34 * 1000 * 1000 // size in bytes
	width   = 120
	height  = 30
)

func main() {
	if err := ensureHYG(hygPath, hygURL); err != nil {
		log.Fatal(err)
	}
	// log.Print("HYG database ready at", hygPath)

	file, err := os.Open(hygPath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		log.Fatal(err)
	}

	col := map[string]int{}
	for i, name := range rows[0] {
		col[name] = i
	}

	var grid [height][]string
	for y := range grid {
		grid[y] = strings.Split(strings.Repeat(" ", width), "")
	}

	for _, row := range rows[1:] {
		magnitude, err1 := strconv.ParseFloat(row[col["mag"]], 64)    // the brightness or visual magnitude, th smaller the brighter
		rightAsention, err2 := strconv.ParseFloat(row[col["ra"]], 64) // in hours 0 , 24
		declanation, err3 := strconv.ParseFloat(row[col["dec"]], 64)  // in degrees from -90 , 90

		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}

		// igonre stars that we can't see with naked eye, and the sun duh!!
		if magnitude > 6 || row[col["proper"]] == "Sol" {
			continue
		}
		x := int((24 - rightAsention) / 24 * (width - 1)) // east is on the left in sky maps
		y := int((90 - declanation) / 180 * (height - 1))

		switch {
		case magnitude < 1.5:
			grid[y][x] = "@"
		case magnitude < 3:
			grid[y][x] = "*"
		case grid[y][x] == " ":
			grid[y][x] = "."
		}
	}

	for _, line := range grid {
		fmt.Println(strings.Join(line, ""))
	}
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
