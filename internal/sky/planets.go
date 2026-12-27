package sky

import (
	"math"
	"time"
)

type Body struct {
	Name, Symbol, Color string
	RA, Dec             float64 // hours, degrees
}

// J2000 value and change per century: a, e, I, L, perihelion, node (JPL, 1800-2050)
type elements [6][2]float64

var earth = elements{{1.00000261, 0.00000562}, {0.01671123, -0.00004392}, {-0.00001531, -0.01294668}, {100.46457166, 35999.37244981}, {102.93768193, 0.32327364}, {0, 0}}

var planets = []struct {
	name, color string
	el          elements
}{
	{"Mercury", "37", elements{{0.38709927, 0.00000037}, {0.20563593, 0.00001906}, {7.00497902, -0.00594749}, {252.25032350, 149472.67411175}, {77.45779628, 0.16047689}, {48.33076593, -0.12534081}}},
	{"Venus", "93", elements{{0.72333566, 0.00000390}, {0.00677672, -0.00004107}, {3.39467605, -0.00078890}, {181.97909950, 58517.81538729}, {131.60246718, 0.00268329}, {76.67984255, -0.27769418}}},
	{"Mars", "91", elements{{1.52371034, 0.00001847}, {0.09339410, 0.00007882}, {1.84969142, -0.00813131}, {-4.55343205, 19140.30268499}, {-23.94362959, 0.44441088}, {49.55953891, -0.29257343}}},
	{"Jupiter", "33", elements{{5.20288700, -0.00011607}, {0.04838624, -0.00013253}, {1.30439695, -0.00183714}, {34.39644051, 3034.74612775}, {14.72847983, 0.21252668}, {100.47390909, 0.20469106}}},
	{"Saturn", "33", elements{{9.53667594, -0.00125060}, {0.05386179, -0.00050991}, {2.48599187, 0.00193609}, {49.95424423, 1222.49362201}, {92.59887831, -0.41897216}, {113.66242448, -0.28867794}}},
}

// position around the Sun, in ecliptic coordinates
func (el elements) position(T float64) (x, y, z float64) {
	var v [6]float64
	for i := range v {
		v[i] = el[i][0] + el[i][1]*T
	}
	a, e, inc, node := v[0], v[1], v[2]*rad, v[5]*rad
	w := (v[4] - v[5]) * rad
	M := math.Mod(v[3]-v[4], 360) * rad

	E := M
	for range 8 { // solve Kepler's equation
		E -= (E - e*math.Sin(E) - M) / (1 - e*math.Cos(E))
	}
	px, py := a*(math.Cos(E)-e), a*math.Sqrt(1-e*e)*math.Sin(E)

	cw, sw := math.Cos(w), math.Sin(w)
	cn, sn := math.Cos(node), math.Sin(node)
	ci, si := math.Cos(inc), math.Sin(inc)
	x = (cw*cn-sw*sn*ci)*px + (-sw*cn-cw*sn*ci)*py
	y = (cw*sn+sw*cn*ci)*px + (-sw*sn+cw*cn*ci)*py
	z = sw*si*px + cw*si*py
	return
}

func equatorial(x, y, z float64) (ra, dec float64) {
	eps := 23.43928 * rad
	ye := y*math.Cos(eps) - z*math.Sin(eps)
	ze := y*math.Sin(eps) + z*math.Cos(eps)
	ra = math.Mod(math.Atan2(ye, x)/rad/15+24, 24)
	dec = math.Atan2(ze, math.Hypot(x, ye)) / rad
	return
}

func moon(T float64) (ra, dec float64) {
	s := func(a, b float64) float64 { return math.Sin((a + b*T) * rad) }
	lon := 218.32 + 481267.881*T + 6.29*s(135.0, 477198.87) - 1.27*s(259.3, -413335.36) +
		0.66*s(235.7, 890534.22) + 0.21*s(269.9, 954397.74) - 0.19*s(357.5, 35999.05) - 0.11*s(186.5, 966404.03)
	lat := 5.13*s(93.3, 483202.02) + 0.28*s(228.2, 960400.89) - 0.28*s(318.3, 6003.15) - 0.17*s(217.6, -407332.21)
	l, b := lon*rad, lat*rad
	return equatorial(math.Cos(b)*math.Cos(l), math.Cos(b)*math.Sin(l), math.Sin(b))
}

func moonPhase(T float64) string {
	s := func(a, b float64) float64 {
		return math.Sin((a + b*T) * rad)
	}

	moonLon := 218.32 + 481267.881*T +
		6.29*s(135.0, 477198.87) -
		1.27*s(259.3, -413335.36) +
		0.66*s(235.7, 890534.22) +
		0.21*s(269.9, 954397.74) -
		0.19*s(357.5, 35999.05) -
		0.11*s(186.5, 966404.03)

	sunLon := 280.46646 + 36000.76983*T

	elongation := math.Mod(moonLon-sunLon+360, 360)

	phases := []string{
		"🌑", "🌒", "🌓", "🌔",
		"🌕", "🌖", "🌗", "🌘",
	}

	index := int(math.Round(elongation/45)) % 8

	return phases[index]
}

// Bodies returns the Moon and the naked-eye planets at time t.
func Bodies(t time.Time) []Body {
	T := (float64(t.Unix())/86400 + 2440587.5 - 2451545.0) / 36525
	ra, dec := moon(T)
	out := []Body{{"Moon", moonPhase(T), "97", ra, dec}}

	ex, ey, ez := earth.position(T)
	for _, p := range planets {
		x, y, z := p.el.position(T)
		ra, dec := equatorial(x-ex, y-ey, z-ez)
		out = append(out, Body{p.name, "◉", p.color, ra, dec})
	}
	return out
}
