package telegram

// The statusline as message structure: the header run above a message body, the footer block below it,
// how content is composed between them, and how an already applied statusline is stripped so a draft
// carries one pair instead of one pair per update.

import (
	"strings"
)

// StatusEmoji returns the emoji cue for a run state: running ⏳, idle ✅,
// stopped 🛑. The project cue is 📁 and is appended by StatusLine.
func StatusEmoji(state string) string {
	switch state {
	case "running":
		return "⏳"
	case "stopped":
		return "🛑"
	default:
		return "✅"
	}
}

// StatusLine renders the compact one-line status: "<emoji> <state> · <project>",
// falling back to "<emoji> <state>" when no project is bound.
func StatusLine(state string, project string) string {
	line := StatusEmoji(state) + " " + state
	if project != "" {
		line += " · " + project
	}
	return line
}

// ProjectName extracts a short project name from a directory path (the last
// path component), used to keep the Footer statusline compact.
func ProjectName(dir string) string {
	if dir == "" {
		return ""
	}
	name := strings.Trim(dir, "/")
	if idx := strings.LastIndex(name, "/"); idx >= 0 {
		name = name[idx+1:]
	}
	if name == "" {
		return dir
	}
	return name
}

// StatusLineParts is one chat's statusline split into the two regions a rich
// message can carry: the Header run that sits above the message body (one small
// plain paragraph plus the divider rule directly under it) and the Footer block
// that sits below it. A region is Empty when no enabled element is positioned
// there, and both are Empty when the statusline is off or has nothing to show.
type StatusLineParts struct {
	Header []map[string]any
	Footer []map[string]any
}

// Empty reports whether the statusline contributes no block at all.
func (p StatusLineParts) Empty() bool {
	return len(p.Header) == 0 && len(p.Footer) == 0
}

// Compose lays out "statusline Header run, content, statusline Footer". The
// content Blocks are kept untouched and in their original order: Compose never
// inspects their types, because no content block may be a statusline marker. It
// first folds the report footers the content accumulated, so a message carries
// one report Footer however many report Blocks it holds.
func (p StatusLineParts) Compose(content []map[string]any) []map[string]any {
	content = FoldReportFooters(content)
	if p.Empty() {
		return content
	}
	Blocks := make([]map[string]any, 0, len(p.Header)+len(content)+len(p.Footer))
	Blocks = append(Blocks, p.Header...)
	Blocks = append(Blocks, content...)
	Blocks = append(Blocks, p.Footer...)
	return Blocks
}

// Refresh re-applies the statusline to Blocks accumulated across updates: the
// statusline applied before is stripped and the current one is put back in its
// place, so a draft keeps one Header run and one Footer instead of stacking one
// pair per update. Agent-authored Blocks survive untouched wherever they sit.
// When the statusline is off nothing is stripped at all, so no content block can
// be consumed as statusline marker.
func (p StatusLineParts) Refresh(Blocks []map[string]any) []map[string]any {
	if p.Empty() {
		return Blocks
	}
	return p.Compose(StripStatusLine(Blocks))
}

// StripStatusLine removes the statusline structure from an accumulated block
// list. The Header is the LEADING run of Blocks up to and including the first
// divider; the Footer is EVERY Footer block, wherever it sits. A draft appends
// new content after the Footer an earlier update put at the end, so that Footer
// ends up in the middle of the accumulated list: trimming only the tail would
// strand it and the message would carry one Footer per block instead of one
// Footer per message. A list that does not begin with a statusline paragraph
// followed by its divider has no Header run and its content is returned whole.
//
// This is the reading for a caller that does not say whether the bridge laid a header: it assumes one was laid.
// Since row 5.2 of render-agent-markdown-whole-in-telegram, an answer can carry a divider of its own - the rule an
// agent drew on a line of their own - so a caller that knows better asks with StripStatusLineWhen, and nothing is
// cut from an answer that has no header to give back.
func StripStatusLine(Blocks []map[string]any) []map[string]any {
	return StripStatusLineWhen(Blocks, true)
}

// StripStatusLineWhen removes the statusline structure when the caller says whether a header run was laid at all.
// The header run is the leading paragraph and the divider directly under it, and it is the boundary because the
// bridge wrote it, not because it happens to be the first divider in the list: an answer whose own first blocks
// are a paragraph and a rule keeps them when no header was laid (measured on 2026-11-16 while row 5.2 was being
// written, where the old reading took those two blocks off a refused answer that had no statusline at all).
func StripStatusLineWhen(Blocks []map[string]any, headerLaid bool) []map[string]any {
	Start := 0
	if headerLaid {
		for i, blk := range Blocks {
			if blk["type"] == "divider" {
				Start = i + 1
				break
			}
			if i > 0 || blk["type"] != "paragraph" {
				break
			}
		}
	}
	out := make([]map[string]any, 0, len(Blocks)-Start)
	for _, blk := range Blocks[Start:] {
		if blk["type"] == "footer" {
			continue
		}
		out = append(out, blk)
	}
	return out
}
