package mermaid

import (
	"strings"
)

// layoutFamilyASCII stands the bodies in rows of three: every body gains its size from
// its title and its rows, and the rows stack beneath one another with the gap a link
// elbow needs between them.
func layoutFamilyASCII(g *entGraph) {
	for _, b := range g.boxes {
		w := max(runeLen(b.title), 4)
		for _, r := range b.rows {
			if runeLen(r) > w {
				w = runeLen(r)
			}
		}
		b.w = w + 4
		b.h = len(b.rows) + 3
	}
	x, rowTop, rowH, count := 2, 2, 0, 0
	for _, b := range g.boxes {
		if count == 3 {
			rowTop += rowH + 4
			x = 2
			rowH = 0
			count = 0
		}
		b.x = x
		b.y = rowTop
		x += b.w + 6
		if b.h > rowH {
			rowH = b.h
		}
		count++
	}
	g.width = max(x, 8)
	g.height = rowTop + rowH + 4
}

// renderFamilyASCII draws the family picture: the bodies as boxes with their rows, the
// links between them in the kind their dialect draws, and the start and end markers for
// the state family.
func renderFamilyASCII(g *entGraph) string {
	grid := make([][]rune, g.height)
	for i := range grid {
		grid[i] = make([]rune, g.width)
		for j := range grid[i] {
			grid[i][j] = ' '
		}
	}
	for _, l := range g.links {
		drawEntLinkASCII(grid, g, l)
	}
	for _, b := range g.boxes {
		drawEntBoxASCII(grid, b)
	}
	for _, id := range g.starts {
		if b := g.byID[id]; b != nil {
			put(grid, b.y-1, b.x+b.w/2, '●')
		}
	}
	for _, id := range g.ends {
		if b := g.byID[id]; b != nil {
			put(grid, min(b.y+b.h, g.height-1), b.x+b.w/2, '◎')
		}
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

// drawEntBoxASCII draws one body: the top edge, the title, the separator when the body
// carries rows, the rows themselves and the bottom edge.
func drawEntBoxASCII(grid [][]rune, b *entBox) {
	for i := 1; i < b.w-1; i++ {
		put(grid, b.y, b.x+i, '─')
		put(grid, b.y+b.h-1, b.x+i, '─')
	}
	put(grid, b.y, b.x, '┌')
	put(grid, b.y, b.x+b.w-1, '┐')
	put(grid, b.y+b.h-1, b.x, '└')
	put(grid, b.y+b.h-1, b.x+b.w-1, '┘')
	title := []rune(b.title)
	start := b.x + 1 + (b.w-2-len(title))/2
	if start < b.x+1 {
		start = b.x + 1
	}
	for i, r := range title {
		put(grid, b.y+1, start+i, r)
	}
	row := b.y + 2
	if len(b.rows) > 0 {
		for i := 1; i < b.w-1; i++ {
			put(grid, row, b.x+i, '─')
		}
		put(grid, row, b.x, '├')
		put(grid, row, b.x+b.w-1, '┤')
		row++
	}
	for _, r := range b.rows {
		runes := []rune(r)
		for i, ch := range runes {
			put(grid, row, b.x+2+i, ch)
		}
		row++
	}
}

// drawEntLinkASCII draws one link in the kind its dialect draws: the elbow between the
// bodies and the head, diamond or cardinality words at the ends.
func drawEntLinkASCII(grid [][]rune, g *entGraph, l entLink) {
	from := g.byID[l.from]
	to := g.byID[l.to]
	if from == nil || to == nil {
		return
	}
	fcx := from.x + from.w/2
	fcy := from.y + from.h
	tcx := to.x + to.w/2
	tcy := to.y
	dash := '─'
	if l.kind == "depend" {
		dash = '┈'
	}
	midY := (fcy + tcy) / 2
	if from.y == to.y {
		// the same row: the link runs across between the walls
		lo, hi := from.x+from.w, to.x
		if lo > hi {
			lo, hi = to.x+to.w, from.x
		}
		rowY := from.y + from.h/2
		for c := lo; c <= hi; c++ {
			put(grid, rowY, c, dash)
		}
		putEntHeadASCII(grid, to, l, rowY, from)
		putEntCardASCII(grid, l, rowY, from, to)
		putEntWordASCII(grid, l, rowY-1, lo, hi)
		return
	}
	for r := fcy; r <= midY; r++ {
		put(grid, r, fcx, dash)
	}
	lo, hi := fcx, tcx
	if lo > hi {
		lo, hi = hi, lo
	}
	for c := lo; c <= hi; c++ {
		put(grid, midY, c, dash)
	}
	for r := min(midY, tcy); r < tcy; r++ {
		put(grid, r, tcx, dash)
	}
	putEntHeadASCII(grid, to, l, tcy, from)
	putEntCardASCII(grid, l, midY, from, to)
	putEntWordASCII(grid, l, midY-1, lo, hi)
}

// putEntWordASCII puts the link's word above the ride, centred on its span.
func putEntWordASCII(grid [][]rune, l entLink, row, lo, hi int) {
	if l.label == "" {
		return
	}
	start := lo + (hi-lo-runeLen(l.label))/2
	if start < lo {
		start = lo
	}
	for i, r := range []rune(l.label) {
		put(grid, row, start+i, r)
	}
}

// putEntHeadASCII puts the head the kind draws at the receiver: the open triangle of
// inheritance, the diamonds of composition and aggregation, the plain head of the rest.
func putEntHeadASCII(grid [][]rune, to *entBox, l entLink, row int, from *entBox) {
	dirRight := to.x > from.x
	head := '▶'
	if !dirRight {
		head = '◀'
	}
	switch l.kind {
	case "inherit":
		if dirRight {
			head = '▷'
		} else {
			head = '◁'
		}
	case "compose":
		head = '◆'
	case "aggregate":
		head = '◇'
	}
	if dirRight {
		put(grid, row, to.x-1, head)
	} else {
		put(grid, row, to.x+to.w, head)
	}
}

// putEntCardASCII puts the cardinality words an er link carries at its ends.
func putEntCardASCII(grid [][]rune, l entLink, row int, from, to *entBox) {
	if l.kind != "rel" {
		return
	}
	for i, r := range []rune(l.lcard) {
		put(grid, row, from.x-1-i, r)
	}
	for i, r := range []rune(l.rcard) {
		put(grid, row, to.x+to.w+1+i, r)
	}
}
