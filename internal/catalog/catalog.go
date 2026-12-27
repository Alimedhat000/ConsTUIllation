package catalog

import (
	"encoding/csv"
	"io"
	"os"
	"strconv"
)

type Star struct {
	Mag  float64
	RA   float64
	Dec  float64
	CI   float64
	Name string
}

func Load(path string) ([]Star, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	r := csv.NewReader(file)
	header, err := r.Read()
	if err != nil {
		return nil, err
	}
	col := make(map[string]int, len(header))
	for i, name := range header {
		col[name] = i
	}

	stars := make([]Star, 0, 120000)
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if row[col["proper"]] == "Sol" {
			continue
		}

		mag, err1 := strconv.ParseFloat(row[col["mag"]], 64)
		ra, err2 := strconv.ParseFloat(row[col["ra"]], 64)
		dec, err3 := strconv.ParseFloat(row[col["dec"]], 64)
		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}
		if row[col["ci"]] == "" {
			row[col["ci"]] = "0.5"
		}
		ci, err := strconv.ParseFloat(row[col["ci"]], 64)
		if err != nil {
			continue
		}

		stars = append(stars, Star{
			Mag:  mag,
			RA:   ra,
			Dec:  dec,
			CI:   ci,
			Name: row[col["proper"]],
		})
	}
	return stars, nil
}
