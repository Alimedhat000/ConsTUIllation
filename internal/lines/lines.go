package lines

import (
	"encoding/json"
	"math"
	"os"
)

type Segment struct {
	Ra1, Dec1, Ra2, Dec2 float64
}

func Load(path string) ([]Segment, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var file struct {
		Features []struct {
			Geometry struct {
				Coordinates [][][2]float64
			}
		}
	}

	// parse the json file
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}

	var segs []Segment

	for _, feat := range file.Features {
		for _, line := range feat.Geometry.Coordinates {
			for i := 1; i < len(line); i++ {

				a, b := line[i-1], line[i]
				segs = append(segs, Segment{
					inHours(a[0]),
					a[1],
					inHours(b[0]),
					b[1],
				})
			}
		}
	}

	return segs, nil
}

// the files uses degrees from -180 to 180, hyg uses hours from 0 to 24
func inHours(lon float64) float64 {
	return math.Mod(lon+360, 360) / 15
}
