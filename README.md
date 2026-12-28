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

## Install

download the archive for your platform from the [latest release](https://github.com/Alimedhat000/ConsTUIllation/releases/latest):

| OS | Archive | Run |
| --- | --- | --- |
| Windows (x64 / ARM64) | `constuillation_v*_windows_amd64.zip` (or `arm64`) | unzip, then run `constuillation.exe` in Windows Terminal |
| Linux (x64 / ARM64) | `constuillation_v*_linux_amd64.tar.gz` (or `arm64`) | `tar -xzf constuillation_v*_linux_amd64.tar.gz && ./constuillation` |

on windows, use [Windows Terminal](https://apps.microsoft.com/detail/9n0dx20hk701) (built into windows 11) for braille stars, colors, and mouse controls. `checksums.txt` on the release page has sha256 hashes for every archive.

with go installed you can also just do `go install github.com/Alimedhat000/ConsTUIllation@latest`.

## Run

on first run it downloads the star catalog (~34 MB) and constellation lines into the user cache:

| OS | Location |
| --- | --- |
| Linux | `~/.cache/constuillation/data` (or `$XDG_CACHE_HOME/constuillation/data`) |
| Windows | `%LocalAppData%\constuillation\data` |

internet is only needed on the first run. pass `-data-dir` to use another folder, and `-lat` / `-lon` to skip the location lookup.

```bash
go run .
go run . -lat 31.20 -lon 29.92
./constuillation -data-dir ./data -lat 31.20 -lon 29.92
./constuillation -version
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
