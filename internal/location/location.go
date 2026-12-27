package location

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type Location struct {
	Success bool    `json:"success"`
	City    string  `json:"city"`
	Lat     float64 `json:"latitude"`
	Lon     float64 `json:"longitude"`
}

func Detect() (Location, error) {
	var l Location
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("https://ipwho.is/")
	if err != nil {
		return l, err
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&l); err != nil {
		return l, err
	}
	if !l.Success {
		return l, errors.New("location lookup failed")
	}
	return l, nil
}
