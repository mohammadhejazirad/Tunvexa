package ui

import (
	"fmt"
	"strings"
	"tunvexa/internal/engine"
)

type rates struct{ down, up float64 }

func (m *model) observe(s engine.State) {
	old := m.state
	m.state = s
	a, b := old.Traffic, s.Traffic
	if old.ID != s.ID || a == nil || b == nil || b.Download < a.Download || b.Upload < a.Upload {
		m.history = nil
		return
	}
	dt := b.Sample.Sub(a.Sample).Seconds()
	if dt <= 0 {
		return
	}
	m.history = append(m.history, rates{float64(b.Download-a.Download) / dt, float64(b.Upload-a.Upload) / dt})
	if len(m.history) > 60 {
		m.history = m.history[1:]
	}
}
func units(n float64) string {
	for _, unit := range []string{"B", "kB", "MB", "GB", "TB"} {
		if n < 1000 || unit == "TB" {
			return fmt.Sprintf("%.1f %s", n, unit)
		}
		n /= 1000
	}
	return ""
}
func (m *model) traffic(w, h int) []string {
	t := m.state.Traffic
	down, up := "-", "-"
	if len(m.history) > 0 {
		last := m.history[len(m.history)-1]
		down, up = units(last.down)+"/s", units(last.up)+"/s"
	}
	row := m.paint("DOWN  "+down, mint, surface, true) + "      " + m.paint("UP  "+up, indigo, surface, true)
	rows := []string{row, fmt.Sprintf("Total %s received   %s sent", units(float64(t.Download)), units(float64(t.Upload)))}
	if !m.reduce && h >= 8 && len(m.history) > 0 {
		glyphs := []rune("▁▂▃▄▅▆▇█")
		if m.ascii {
			glyphs = []rune(".:-=+*#@")
		}
		var peak float64
		for _, v := range m.history {
			peak = max(peak, v.down, v.up)
		}
		bar := func(up bool) string {
			var b strings.Builder
			for _, v := range m.history {
				x := v.down
				if up {
					x = v.up
				}
				b.WriteRune(glyphs[int(7*x/max(1, peak))])
			}
			return b.String()
		}
		rows = append(rows, "", m.paint("Down  "+bar(false), mint, surface, false), m.paint("Up    "+bar(true), indigo, surface, false))
	}
	return m.panel("TRAFFIC / INCLUDES PROBES", rows, w, h)
}
