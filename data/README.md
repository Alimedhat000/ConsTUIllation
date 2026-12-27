# HYG Database v4.2 — Field Reference

`hyg.csv` is the [HYG star catalog v4.2](https://www.astronexus.com/projects/hyg), a merge of the Hipparcos, Yale Bright Star, and Gliese catalogs. One row per star (119,626 rows), with the field names shown here as the first line. Row `id=0` is `Sol` (the Sun). Blank fields mean unknown.

## Catalog cross-IDs and names

| Field | Meaning |
|---|---|
| `id` | Sequential HYG primary key |
| `hip`, `hd`, `hr`, `gl` | ID in Hipparcos, Henry Draper, Harvard Revised / Yale Bright Star, Gliese-Jahreiss catalogs |
| `bf` | Combined Bayer/Flamsteed designation, e.g. `21Alp And` |
| `proper` | IAU proper name, e.g. `Sirius`, `Barnard's Star` |
| `bayer`, `flam`, `con` | Bayer Greek letter, Flamsteed number, 3-letter IAU constellation |

## Position and motion (J2000)

| Field | Meaning |
|---|---|
| `ra`, `dec` | Right ascension (hours), declination (degrees) |
| `rarad`, `decrad` | Same, in radians |
| `dist` | Distance in parsecs (×3.262 for light-years); ≥100000 means missing/dubious parallax |
| `pmra`, `pmdec` | Proper motion in mas/year |
| `pmrarad`, `pmdecrad` | Proper motion in radians/year |
| `rv` | Radial velocity in km/s |
| `x`, `y`, `z` | Equatorial Cartesian position in parsecs (Sun at origin; +X toward vernal equinox, +Z toward north celestial pole) |
| `vx`, `vy`, `vz` | Cartesian velocity in parsecs/year, derived from proper motion and `rv` |

## Brightness, physics, multiplicity

| Field | Meaning |
|---|---|
| `mag` | Apparent visual magnitude (smaller = brighter; naked eye ≈ ≤6) |
| `absmag` | Absolute magnitude (brightness at 10 pc) |
| `spect` | Spectral type, e.g. `G2V`, `K3V` |
| `ci` | Color index B−V (blue/white ≈ 0 or negative; red ≈ 1+) |
| `lum` | Luminosity in solar units |
| `comp`, `comp_primary`, `base` | Multiple-star system links (currently only Gliese stars) |
| `var`, `var_min`, `var_max` | Variable-star designation and approximate magnitude range |

