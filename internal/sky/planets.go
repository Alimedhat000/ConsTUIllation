package sky

import (
	"math"
	"time"
)

type Body struct {
	Name, Symbol, Color string
	RA, Dec             float64 // hours, degrees
}

// • Heliocentric means centered on the Sun, geocentric on the Earth.
// • Ecliptic coordinates use the plane of Earth’s orbit as the floor.
// • Equatorial coordinates (RA/Dec) use the plane of Earth’s equator as the floor.

// J2000 is noon on january 2000
// J2000 value and change per Julian century: a, e, I, L, perihelion, node (JPL, 1800-2050).
type elements [6][2]float64

// these six numbers describe an ellipse and where the planet is on it.
// each is stored as a value at J2000, change per century so the current value is v0 + rate*time
//
// a, semi-major axis is the largest diameter of the ellipse
// e, eccentricity is how squashed the ellipse is 0  is a circle and
// inc, inclination is how tilted is it from the ecliptic
// L, mean longitude is where is the planet along the orbit
// Peri, longitude of perihelion which way does the closesy point to the sun face
// Node, ascending node where does it cross the ecliptic going north

const (
	iA    = iota // semi-major axis (AU)
	iE           // eccentricity
	iInc         // inclination to ecliptic (degrees)
	iL           // mean longitude (degrees)
	iPeri        // longitude of perihelion (degrees)
	iNode        // longitude of ascending node (degrees)
)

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

// helioEcliptic returns heliocentric ecliptic position in AU at T,
// where T is Julian centuries since J2000.0.
func (el elements) helioEcliptic(T float64) (x, y, z float64) {
	var v [6]float64
	for i := range v {
		v[i] = el[i][0] + el[i][1]*T
	}
	a, e, inc, node := v[iA], v[iE], v[iInc]*rad, v[iNode]*rad
	w := (v[iPeri] - v[iNode]) * rad         // argument of perihelion (angle from node to perhelion)
	M := math.Mod(v[iL]-v[iPeri], 360) * rad // mean anomaly the angle since perihelion(going through the closest point to the sun)

	E := M // eccentric anomaly, solved via Kepler's equation M = E - e*sin(E)
	for range 8 {
		E -= (E - e*math.Sin(E) - M) / (1 - e*math.Cos(E))
	}
	px, py := a*(math.Cos(E)-e), a*math.Sqrt(1-e*e)*math.Sin(E) // orbital-plane position

	// Rotate orbital plane into ecliptic coordinates by w, inc, and node.
	cw, sw := math.Cos(w), math.Sin(w)
	cn, sn := math.Cos(node), math.Sin(node)
	ci, si := math.Cos(inc), math.Sin(inc)
	x = (cw*cn-sw*sn*ci)*px + (-sw*cn-cw*sn*ci)*py
	y = (cw*sn+sw*cn*ci)*px + (-sw*sn+cw*cn*ci)*py
	z = sw*si*px + cw*si*py
	return x, y, z
}

// eclipticToEquatorial converts ecliptic Cartesian coordinates to
// right ascension (hours) and declination (degrees).
func eclipticToEquatorial(x, y, z float64) (ra, dec float64) {
	eps := 23.43928 * rad // mean obliquity at J2000: tilt between ecliptic and equator
	ye := y*math.Cos(eps) - z*math.Sin(eps)
	ze := y*math.Sin(eps) + z*math.Cos(eps)
	ra = math.Mod(math.Atan2(ye, x)/rad/15+24, 24)
	dec = math.Atan2(ze, math.Hypot(x, ye)) / rad
	return ra, dec
}

// moonEcliptic returns geocentric ecliptic longitude and latitude in degrees.
func moonEcliptic(T float64) (lon, lat float64) {
	sinDeg := func(deg0, degPerCentury float64) float64 {
		return math.Sin((deg0 + degPerCentury*T) * rad)
	}
	lon = 218.32 + 481267.881*T + 6.29*sinDeg(135.0, 477198.87) - 1.27*sinDeg(259.3, -413335.36) +
		0.66*sinDeg(235.7, 890534.22) + 0.21*sinDeg(269.9, 954397.74) - 0.19*sinDeg(357.5, 35999.05) - 0.11*sinDeg(186.5, 966404.03)
	lat = 5.13*sinDeg(93.3, 483202.02) + 0.28*sinDeg(228.2, 960400.89) - 0.28*sinDeg(318.3, 6003.15) - 0.17*sinDeg(217.6, -407332.21)
	return lon, lat
}

var moonPhases = [...]string{"🌑", "🌒", "🌓", "🌔", "🌕", "🌖", "🌗", "🌘"}

func moonPhase(T, moonLon float64) string {
	sunLon := 280.46646 + 36000.76983*T
	elongation := mod(moonLon-sunLon, 360) // angle from Sun to Moon seen from Earth
	return moonPhases[int(math.Round(elongation/45))%8]
}

// Bodies returns the Moon and the naked-eye planets at time t.
func Bodies(t time.Time) []Body {
	T := julianCenturies(t)
	lon, lat := moonEcliptic(T)
	l, b := lon*rad, lat*rad
	ra, dec := eclipticToEquatorial(math.Cos(b)*math.Cos(l), math.Cos(b)*math.Sin(l), math.Sin(b))
	out := make([]Body, 0, len(planets)+1)
	out = append(out, Body{Name: "Moon", Symbol: moonPhase(T, lon), Color: "97", RA: ra, Dec: dec})

	// Planet minus Earth heliocentric positions gives the direction from Earth to planet.
	ex, ey, ez := earth.helioEcliptic(T)
	for _, p := range planets {
		x, y, z := p.el.helioEcliptic(T)
		ra, dec := eclipticToEquatorial(x-ex, y-ey, z-ez)
		out = append(out, Body{Name: p.name, Symbol: "◉", Color: p.color, RA: ra, Dec: dec})
	}
	return out
}
