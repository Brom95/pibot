package mermaid

import (
	"fmt"
	"strings"
)

// The sequence diagram model: the participants stand in a row at the top of the picture,
// their lifelines fall beneath them, and the messages ride the rows below as arrows
// between the lifelines. A note wraps the lifelines it names. This is the sequence
// family's own layout and paint, apart from the flowchart tree.

type seqActor struct {
	id    string
	label string
	x     int // the column the lifeline stands on
	w     int // the width of the actor box
}

type seqMsg struct {
	from   string
	to     string
	label  string
	dotted bool
	cross  bool
	self   bool
	y      int // the row the arrow rides
}

type seqNote struct {
	actors []string
	text   string
	y      int // the row the note box stands on
}

// seqEvent keeps the order the source wrote: a message or a note in the row it rides.
type seqEvent struct {
	isNote bool
	msg    seqMsg
	note   seqNote
}

type seqGraph struct {
	actors []*seqActor
	byID   map[string]*seqActor
	events []seqEvent
	lastY  int
	width  int
}

// isSequenceHeader answers whether a source opens a sequence diagram.
func isSequenceHeader(src string) bool {
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		return strings.HasPrefix(strings.ToLower(line), "sequencediagram")
	}
	return false
}

// seqArrows names the arrows the sequence family draws, longest first so the two dash
// arrows are not read as their shorter kin.
var seqArrows = []struct {
	text   string
	dotted bool
	cross  bool
}{
	{"-->>", true, false},
	{"->>", false, false},
	{"--x", true, true},
	{"-x", false, true},
	{"-->", true, false},
	{"->", false, false},
}

// parseSequence reads a sequence diagram: the participants, the messages between them and
// the notes over their lifelines.
func parseSequence(src string) (*seqGraph, error) {
	g := &seqGraph{byID: map[string]*seqActor{}}
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "sequencediagram") || strings.HasPrefix(lower, "autonumber") ||
			strings.HasPrefix(lower, "activate ") || strings.HasPrefix(lower, "deactivate ") ||
			strings.HasPrefix(lower, "loop ") || strings.HasPrefix(lower, "alt ") ||
			strings.HasPrefix(lower, "else") || lower == "end" || strings.HasPrefix(lower, "title ") {
			continue
		}
		if strings.HasPrefix(lower, "participant ") || strings.HasPrefix(lower, "actor ") {
			prefix := "participant "
			if strings.HasPrefix(lower, "actor ") {
				prefix = "actor "
			}
			id, label := splitAs(strings.TrimSpace(line[len(prefix):]))
			if id != "" {
				g.ensureActor(id, label)
			}
			continue
		}
		if strings.HasPrefix(lower, "note ") {
			if note, ok := parseSeqNote(g, line); ok {
				g.events = append(g.events, seqEvent{isNote: true, note: note})
			}
			continue
		}
		if msg, ok := parseSeqMsg(g, line); ok {
			g.events = append(g.events, seqEvent{msg: msg})
		}
	}
	if len(g.actors) == 0 {
		return nil, fmt.Errorf("mermaid: no participants")
	}
	return g, nil
}

// splitAs reads "id as label" or a bare identity.
func splitAs(rest string) (id, label string) {
	if i := strings.Index(strings.ToLower(rest), " as "); i >= 0 {
		return strings.TrimSpace(rest[:i]), strings.TrimSpace(rest[i+4:])
	}
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return "", ""
	}
	return fields[0], fields[0]
}

// ensureActor finds or creates the participant an identity names.
func (g *seqGraph) ensureActor(id, label string) *seqActor {
	if a, ok := g.byID[id]; ok {
		if label != "" {
			a.label = label
		}
		return a
	}
	if label == "" {
		label = id
	}
	a := &seqActor{id: id, label: label, w: max(runeLen(label)+4, 6)}
	g.byID[id] = a
	g.actors = append(g.actors, a)
	return a
}

// parseSeqMsg reads one message line: the sender, the arrow, the receiver and the word.
func parseSeqMsg(g *seqGraph, line string) (seqMsg, bool) {
	for _, ar := range seqArrows {
		i := strings.Index(line, ar.text)
		if i <= 0 {
			continue
		}
		from := strings.TrimSpace(line[:i])
		rest := line[i+len(ar.text):]
		to, label := rest, ""
		if j := strings.Index(rest, ":"); j >= 0 {
			to = rest[:j]
			label = strings.TrimSpace(rest[j+1:])
		}
		to = strings.TrimSpace(to)
		if from == "" || to == "" {
			return seqMsg{}, false
		}
		g.ensureActor(from, "")
		g.ensureActor(to, "")
		return seqMsg{from: from, to: to, label: label, dotted: ar.dotted, cross: ar.cross, self: from == to}, true
	}
	return seqMsg{}, false
}

// parseSeqNote reads a note line: the lifelines it wraps and the text it carries.
func parseSeqNote(g *seqGraph, line string) (seqNote, bool) {
	rest := strings.TrimSpace(line[len("note "):])
	lower := strings.ToLower(rest)
	var actors []string
	switch {
	case strings.HasPrefix(lower, "over "):
		rest = strings.TrimSpace(rest[5:])
	case strings.HasPrefix(lower, "left of "):
		rest = strings.TrimSpace(rest[8:])
	case strings.HasPrefix(lower, "right of "):
		rest = strings.TrimSpace(rest[9:])
	default:
		return seqNote{}, false
	}
	text := ""
	if j := strings.Index(rest, ":"); j >= 0 {
		text = strings.TrimSpace(rest[j+1:])
		rest = rest[:j]
	}
	for _, part := range strings.Split(rest, ",") {
		id := strings.TrimSpace(part)
		if id == "" {
			continue
		}
		g.ensureActor(id, "")
		actors = append(actors, id)
	}
	if len(actors) == 0 {
		return seqNote{}, false
	}
	return seqNote{actors: actors, text: text}, true
}

func runeLen(s string) int { return len([]rune(s)) }

// layoutSeqASCII gives every participant its column and every event its row: the actor
// boxes stand in the top band, the lifelines fall beneath them and the events ride the
// rows in the order the source wrote them.
func layoutSeqASCII(g *seqGraph) {
	cursor := 2
	for _, a := range g.actors {
		a.x = cursor + a.w/2
		cursor = a.x + a.w/2 + 6
	}
	g.width = cursor
	y := 5
	for i := range g.events {
		if g.events[i].isNote {
			g.events[i].note.y = y
			y += 2
			continue
		}
		m := g.events[i].msg
		m.y = y
		g.events[i].msg = m
		y += 2
		if m.self {
			y += 1
		}
	}
	g.lastY = y
}

// renderSeqASCII draws the sequence picture in box-drawing art: the actor boxes in the top
// band, the lifelines beneath them, the arrows between the lifelines with their heads and
// the words above the rides, and the notes as framed rows over their lifelines.
func renderSeqASCII(g *seqGraph) string {
	height := g.lastY + 2
	grid := make([][]rune, height)
	for i := range grid {
		grid[i] = make([]rune, max(g.width, 8))
		for j := range grid[i] {
			grid[i][j] = ' '
		}
	}
	for _, a := range g.actors {
		drawSeqActor(grid, a)
		for r := 4; r < g.lastY; r++ {
			put(grid, r, a.x, '│')
		}
	}
	for _, ev := range g.events {
		if ev.isNote {
			drawSeqNote(grid, g, ev.note)
			continue
		}
		drawSeqMsg(grid, g, ev.msg)
	}
	var out strings.Builder
	for _, row := range grid {
		line := strings.TrimRight(string(row), " ")
		if line == "" && out.Len() == 0 {
			continue
		}
		out.WriteString(line)
		out.WriteString("\n")
	}
	return strings.TrimRight(out.String(), "\n")
}

// drawSeqActor draws one participant as the three row box the flowchart boxes wear.
func drawSeqActor(grid [][]rune, a *seqActor) {
	left := a.x - a.w/2
	for i := 1; i < a.w-1; i++ {
		put(grid, 1, left+i, '─')
		put(grid, 3, left+i, '─')
	}
	put(grid, 1, left, '┌')
	put(grid, 1, left+a.w-1, '┐')
	put(grid, 3, left, '└')
	put(grid, 3, left+a.w-1, '┘')
	put(grid, 2, left, '│')
	put(grid, 2, left+a.w-1, '│')
	label := []rune(a.label)
	if len(label) > a.w-2 {
		label = label[:a.w-2]
	}
	start := left + 1 + (a.w-2-len(label))/2
	for i, r := range label {
		put(grid, 2, start+i, r)
	}
}

// drawSeqMsg draws one message: the arrow between the two lifelines with its head at the
// receiver and the word above the ride; a self message loops beside its own lifeline.
func drawSeqMsg(grid [][]rune, g *seqGraph, m seqMsg) {
	from := g.byID[m.from]
	to := g.byID[m.to]
	dash := '─'
	if m.dotted {
		dash = '┈'
	}
	if m.self {
		for i := 1; i < 6; i++ {
			put(grid, m.y, from.x+i, dash)
		}
		put(grid, m.y, from.x+6, '┐')
		put(grid, m.y+1, from.x+6, '│')
		for i := 1; i < 6; i++ {
			put(grid, m.y+2, from.x+i, dash)
		}
		put(grid, m.y+2, from.x+6, '┘')
		head := '◄'
		if m.cross {
			head = '×'
		}
		put(grid, m.y+2, from.x, head)
		putWord(grid, m.label, m.y-1, from.x+8)
		return
	}
	if to.x > from.x {
		for c := from.x + 1; c <= to.x-2; c++ {
			put(grid, m.y, c, dash)
		}
		head := '▶'
		if m.cross {
			head = '×'
		}
		put(grid, m.y, to.x-1, head)
		putWord(grid, m.label, m.y-1, (from.x+to.x)/2-runeLen(m.label)/2)
		return
	}
	for c := to.x + 2; c <= from.x-1; c++ {
		put(grid, m.y, c, dash)
	}
	head := '◄'
	if m.cross {
		head = '×'
	}
	put(grid, m.y, to.x+1, head)
	putWord(grid, m.label, m.y-1, (from.x+to.x)/2-runeLen(m.label)/2)
}

// putWord writes a message word at a column, cut at the picture's edge.
func putWord(grid [][]rune, word string, row, col int) {
	for i, r := range []rune(word) {
		put(grid, row, col+i, r)
	}
}

// drawSeqNote draws one note as a framed row over the lifelines it names.
func drawSeqNote(grid [][]rune, g *seqGraph, n seqNote) {
	minX, maxX := 0, 0
	for i, id := range n.actors {
		a := g.byID[id]
		if a == nil {
			continue
		}
		if i == 0 {
			minX = a.x - 2
			maxX = a.x + 2
			continue
		}
		if a.x-2 < minX {
			minX = a.x - 2
		}
		if a.x+2 > maxX {
			maxX = a.x + 2
		}
	}
	if maxX-minX < runeLen(n.text)+4 {
		need := runeLen(n.text) + 4
		mid := (minX + maxX) / 2
		minX = mid - need/2
		maxX = mid + need/2
	}
	for c := minX; c <= maxX; c++ {
		put(grid, n.y, c, '─')
	}
	put(grid, n.y, minX, '┌')
	put(grid, n.y, maxX, '┐')
	start := minX + 2 + (maxX-minX-2-runeLen(n.text))/2
	if start < minX+1 {
		start = minX + 1
	}
	for i, r := range []rune(n.text) {
		put(grid, n.y, start+i, r)
	}
}
