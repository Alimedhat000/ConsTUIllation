package main

import (
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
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
	hygFile               = "hyg.csv"
	constelationLinesFile = "lines.json"
	hygMinSize            = 33 * 1000 * 1000 // minimum valid size in bytes (v4.2 is ~33.9 MB)
)

var version = "dev"

func main() {
	lat := flag.Float64("lat", 0, "latitude")
	lon := flag.Float64("lon", 0, "longitude")
	ratio := flag.Float64("ratio", 1.3, "sky width/height ratio (1 = circle, 0.5625 = 9:16 squished)")
	dataDir := flag.String("data-dir", defaultDataDir(), "directory for downloaded star catalog and constellation lines")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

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
	}
	if *ratio <= 0 {
		log.Fatal("-ratio must be positive")
	}

	obs := sky.Observer{Lat: *lat, Lon: *lon, Time: time.Now()}

	hygPath := filepath.Join(*dataDir, hygFile)
	constelationLinesPath := filepath.Join(*dataDir, constelationLinesFile)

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

func defaultDataDir() string {
	if cache, err := os.UserCacheDir(); err == nil {
		return filepath.Join(cache, "constuillation", "data")
	}
	return "data"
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
