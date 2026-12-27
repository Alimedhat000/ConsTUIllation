package sky

import (
	"math"
	"time"
)

const rad = math.Pi / 180

type Observer struct {
	Lat, Lon float64 // degrees, north and east positive
	Time     time.Time
}

// LST returns the local sidereal time in hours.
func (o Observer) LST() float64 {
	d := float64(o.Time.Unix())/86400 + 2440587.5 - 2451545.0
	return math.Mod(18.697374558+24.06570982441908*d+o.Lon/15, 24)
}

// AltAz takes RA in hours and Dec in degrees, returns degrees.
func (o Observer) AltAz(ra, dec float64) (alt, az float64) {
	d := float64(o.Time.Unix())/86400 + 2440587.5 - 2451545.0
	lst := 18.697374558 + 24.06570982441908*d + o.Lon/15 // hours
	h := (lst - ra) * 15 * rad
	lat, de := o.Lat*rad, dec*rad

	alt = math.Asin(math.Sin(de)*math.Sin(lat) + math.Cos(de)*math.Cos(lat)*math.Cos(h))
	az = math.Atan2(-math.Cos(de)*math.Sin(h),
		math.Sin(de)*math.Cos(lat)-math.Cos(de)*math.Cos(h)*math.Sin(lat))
	return alt / rad, math.Mod(az/rad+360, 360)
}
