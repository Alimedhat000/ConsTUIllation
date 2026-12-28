```
       ______                ________  __________      __  _           
      ╱ ____╱___  ____  ____╱_  __╱ ╱ ╱ ╱  _╱ ╱ ╱___ _╱ ╱_(_)___  ____ 
     ╱ ╱   ╱ __ ╲╱ __ ╲╱ ___╱╱ ╱ ╱ ╱ ╱ ╱╱ ╱╱ ╱ ╱ __ `╱ __╱ ╱ __ ╲╱ __ ╲
    ╱ ╱___╱ ╱_╱ ╱ ╱ ╱ (__  )╱ ╱ ╱ ╱_╱ ╱╱ ╱╱ ╱ ╱ ╱_╱ ╱ ╱_╱ ╱ ╱_╱ ╱ ╱ ╱ ╱
    ╲____╱╲____╱_╱ ╱_╱____╱╱_╱  ╲____╱___╱_╱_╱╲__,_╱╲__╱_╱╲____╱_╱ ╱_╱ 
                                                                       
```

in the last few days i picked up stargazing as my new nerdy hobby so i wanted to make a small tui to sweep the dust of my brain and have some fun

it draws the sky above you: stars, constellation lines, the moon, and the naked-eye planets. the clock can run in real time or race ahead, and the maxmag slider changes how faint a star has to be before it shows up.

# ConsTUIllation

#### [mp4 of the demo](docs/sliders.mp4)
![Speed and maxmag sliders](docs/sliders.gif)

#### Sky over Alexandria
![Sky over Alexandria](docs/sky.png)

## Tech used

1. [Go](https://go.dev/)
2. [Bubble Tea](https://github.com/charmbracelet/bubbletea) v2, for the terminal UI, keys, mouse, and sliders
3. [HYG star database](https://www.astronexus.com/projects/hyg) v4.2
4. [d3-celestial](https://github.com/ofrohn/d3-celestial) constellation lines
5. [ipwho.is](https://ipwho.is/) for a first guess at your city, latitude, and longitude
6. JPL approximate elements for the moon and naked-eye planets

on first run it downloads the star catalog and constellation lines into `data/`.
pass `-lat` and `-lon` if you want to skip the location lookup.

```bash
go run .
go run . -lat 31.20 -lon 29.92
```

## Controls

| input | action |
| --- | --- |
| `←` `→` | pan heading |
| `↑` `↓` | jump one hour |
| `,` `.` | slower / faster |
| `space` | pause |
| `n` | back to now |
| `-` `[` / `+` `]` | lower / raise maxmag |
| `l` | constellation lines |
| `c` | star colors |
| mouse | drag the maxmag or speed slider, click Lines / Colors |
| `q` | quit |
