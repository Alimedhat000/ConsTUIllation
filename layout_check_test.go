package main

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Alimedhat000/ConsTUIllation/internal/sky"
)

func TestLayoutFullscreenFillsSky(t *testing.T) {
	m := model{ratio: 1.3, cols: 120, rows: 40}
	m.layout()
	if m.w >= m.cols || m.padLeft == 0 {
		t.Fatalf("circle layout should leave side margin, got w=%d pad=%d", m.w, m.padLeft)
	}
	circleW, circleH := m.w, m.h

	m.fullscreen = true
	m.layout()
	if m.w != 120 || m.h != 38 || m.padLeft != 0 {
		t.Fatalf("fullscreen layout = %dx%d pad %d, want 120x38 pad 0", m.w, m.h, m.padLeft)
	}
	if m.w <= circleW || m.h < circleH {
		t.Fatalf("fullscreen %dx%d should be larger than circle %dx%d", m.w, m.h, circleW, circleH)
	}
}

func TestSkipVisibleKeepsANSI(t *testing.T) {
	got := skipVisible("ab\033[31mcd", 3)
	if got != "\033[31md" {
		t.Fatalf("skipVisible = %q", got)
	}
}

func visiblePrefix(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			j := i + 1
			if j < len(s) && s[j] == '[' {
				j++
				for j < len(s) && (s[j] < '@' || s[j] > '~') {
					j++
				}
			}
			if j < len(s) {
				j++
			}
			i = j
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		b.WriteRune(r)
		i += size
	}
	return b.String()
}

func TestFullscreenSummaryFitsCorner(t *testing.T) {
	m := model{
		cols: 80, rows: 24, fullscreen: true, ratio: 1.3,
		place: "Alexandria", maxMag: 5.5, showColors: true,
		obs: sky.Observer{Lat: 31.2, Lon: 29.9, Time: time.Date(2026, 12, 28, 10, 9, 0, 0, time.UTC)},
	}
	m.layout()
	sum := m.infoSummary()
	if len(sum) != 3 {
		t.Fatalf("summary lines = %d", len(sum))
	}
	for _, line := range sum {
		if n := utf8.RuneCountInString(line); n == 0 || n > 36 {
			t.Fatalf("summary line width %d: %q", n, line)
		}
	}
	view := strings.Split(m.View().Content, "\n")
	for i, want := range sum {
		got := visiblePrefix(view[i])
		if !strings.HasPrefix(got, want) {
			t.Fatalf("row %d = %q, want prefix %q", i, got, want)
		}
		if utf8.RuneCountInString(got) != m.cols {
			t.Fatalf("row %d width %d, want %d", i, utf8.RuneCountInString(got), m.cols)
		}
	}
}
