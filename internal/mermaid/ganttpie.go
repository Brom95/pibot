package mermaid

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// The gantt and the pie are the last two families the inventory named: the gantt lays
// its tasks as bars over a time axis beneath their section headers, and the pie divides
// one circle by the shares it carries. Each gets its own layout and paint in both arts.

type ganttTask struct {
	name  string
	start float64
	dur   float64
}

type ganttSection struct {
	title string
	tasks []ganttTask
}

type ganttGraph struct {
	title    string
	sections []ganttSection
	minStart float64
	maxEnd   float64
}

type pieSlice struct {
	label string
	value float64
}

type pieGraph struct {
	title  string
	slices []pieSlice
	total  float64
}

// isGanttHeader answers whether a source opens a gantt chart.
func isGanttHeader(src string) bool {
	return opensWith(src, "gantt")
}

// isPieHeader answers whether a source opens a pie chart.
func isPieHeader(src string) bool {
	return opensWith(src, "pie")
}

// opensWith answers whether the first meaningful line carries the given header word.
func opensWith(src, word string) bool {
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		return strings.HasPrefix(strings.ToLower(line), word)
	}
	return false
}

// parseGantt reads a gantt chart: the title, the sections and the tasks beneath them.
func parseGantt(src string) (*ganttGraph, error) {
	g := &ganttGraph{}
	var cur *ganttSection
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "gantt") || strings.HasPrefix(lower, "dateformat ") ||
			strings.HasPrefix(lower, "axisformat ") || strings.HasPrefix(lower, "title ") {
			if strings.HasPrefix(lower, "title ") {
				g.title = strings.TrimSpace(line[6:])
			}
			continue
		}
		if strings.HasPrefix(lower, "section ") {
			cur = &ganttSection{title: strings.TrimSpace(line[8:])}
			g.sections = append(g.sections, *cur)
			cur = &g.sections[len(g.sections)-1]
			continue
		}
		i := strings.Index(line, ":")
		if i <= 0 {
			continue
		}
		name := strings.TrimSpace(line[:i])
		rest := line[i+1:]
		start, dur := 0.0, 0.0
		seenStart := false
		for _, part := range strings.Split(rest, ",") {
			v := parseGanttNumber(strings.TrimSpace(part))
			if v < 0 {
				continue
			}
			if !seenStart {
				start = v
				seenStart = true
				continue
			}
			dur = v
		}
		if dur <= 0 {
			dur = 1
		}
		t := ganttTask{name: name, start: start, dur: dur}
		if cur == nil {
			cur = &ganttSection{title: ""}
			g.sections = append(g.sections, *cur)
			cur = &g.sections[len(g.sections)-1]
		}
		cur.tasks = append(cur.tasks, t)
	}
	if len(g.sections) == 0 {
		return nil, fmt.Errorf("mermaid: no sections in the gantt")
	}
	for _, s := range g.sections {
		for _, t := range s.tasks {
			if t.start < g.minStart {
				g.minStart = t.start
			}
			if t.start+t.dur > g.maxEnd {
				g.maxEnd = t.start + t.dur
			}
		}
	}
	return g, nil
}

// parseGanttNumber reads a gantt number: a duration keeps its d and a plain number stands.
func parseGanttNumber(s string) float64 {
	s = strings.TrimSuffix(s, "d")
	s = strings.TrimSpace(s)
	if s == "" {
		return -1
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return -1
	}
	return v
}

// parsePie reads a pie chart: the title and the shares.
func parsePie(src string) (*pieGraph, error) {
	g := &pieGraph{}
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "pie") || strings.HasPrefix(lower, "title ") {
			if strings.HasPrefix(lower, "title ") {
				g.title = strings.TrimSpace(line[6:])
			}
			continue
		}
		i := strings.Index(line, ":")
		if i <= 0 {
			continue
		}
		label := strings.Trim(strings.TrimSpace(line[:i]), "\"")
		v, err := strconv.ParseFloat(strings.TrimSpace(line[i+1:]), 64)
		if err != nil || v <= 0 {
			continue
		}
		g.slices = append(g.slices, pieSlice{label: label, value: v})
		g.total += v
	}
	if len(g.slices) == 0 || g.total <= 0 {
		return nil, fmt.Errorf("mermaid: no shares in the pie")
	}
	return g, nil
}

// renderGanttASCII draws the gantt: the sections with their tasks, each task a bar over
// the time axis, and the axis itself beneath with its ends.
func renderGanttASCII(g *ganttGraph) string {
	nameW := 0
	for _, s := range g.sections {
		for _, t := range s.tasks {
			if runeLen(t.name) > nameW {
				nameW = runeLen(t.name)
			}
		}
	}
	span := math.Max(g.maxEnd-g.minStart, 1)
	bars := 36
	width := nameW + 2 + bars + 2
	var out strings.Builder
	if g.title != "" {
		out.WriteString(g.title + "\n")
	}
	for _, s := range g.sections {
		if s.title != "" {
			out.WriteString(strings.Repeat("─", nameW) + " " + s.title + "\n")
		}
		for _, t := range s.tasks {
			from := int((t.start - g.minStart) / span * float64(bars))
			to := from + max(int(t.dur/span*float64(bars)), 1)
			if to > bars {
				to = bars
			}
			bar := strings.Repeat("█", max(to-from, 1))
			out.WriteString(t.name + strings.Repeat(" ", nameW-runeLen(t.name)+2) + bar + "\n")
		}
	}
	out.WriteString(strings.Repeat("─", nameW+2+bars) + "\n")
	out.WriteString(fmt.Sprintf("%v%v%v\n",
		strconv.FormatFloat(g.minStart, 'f', -1, 64),
		strings.Repeat(" ", max(bars-runeLen(fmt.Sprint(int(g.minStart)))-runeLen(fmt.Sprint(int(g.maxEnd)))-2, 0)),
		strconv.FormatFloat(g.maxEnd, 'f', -1, 64)))
	_ = width
	return strings.TrimRight(out.String(), "\n")
}

// renderPieASCII draws the pie as its shares: each slice a label with a bar as wide as
// its share of the whole, beneath the title.
func renderPieASCII(g *pieGraph) string {
	var out strings.Builder
	if g.title != "" {
		out.WriteString(g.title + "\n")
	}
	for _, s := range g.slices {
		pct := s.value / g.total * 100
		bars := int(math.Round(pct / 5))
		if bars < 1 {
			bars = 1
		}
		out.WriteString(fmt.Sprintf("%s %4.0f%% %s\n", s.label, pct, strings.Repeat("█", bars)))
	}
	return strings.TrimRight(out.String(), "\n")
}
