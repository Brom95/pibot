package telegram

import (
	"strings"
)

// The content marker vocabulary, moved here by 4.4: every universal content kind carries exactly one
// marker, minted in one place rather than retyped by a delivery path, so the same kind reads the same
// way in the draft, the buffer message, the final answer and the batch safety net. Each glyph is one
// code point with no variation selector, and the byte length of a marker is what the rich-text budget
// reserves for it.

// ThinkingHeading is the heading text of a rendered thinking block; the thinking
// content itself is carried as the block's body (nested content blocks). The
// heading carries the thinking emoji so the reasoning trail reads as a
// distinct, expandable thought.
const ThinkingHeading = "🧠 Thinking"

// ToolSummaryPrefix marks a rendered tool action block inside a details block,
// so thinking blocks can be told apart from tool action blocks.
const ToolSummaryPrefix = "🔧 "

// The content marker vocabulary maps every universal content kind to exactly
// one marker: prose "💬 ", thinking "🧠 Thinking", tool action "🔧 ", report
// "📋 Report" and section anchor "🔖 ". A marker is minted by these constants
// and by MarkProse / MarkSection below and is never retyped inline by a delivery
// path, so the same kind reads the same way in the draft, the buffer message,
// the final answer and the batch safety net. Each glyph is a single code point
// with no variation selector: ProseMarker is 5 bytes, which is the room the
// rich-text budget reserves for it.
const (
	// ProseMarker marks a common (prose) paragraph message.
	ProseMarker = "💬 "
	// SectionMarker marks a run's section anchor, which is a body-size
	// paragraph rather than a heading block.
	SectionMarker = "🔖 "
	// ReportSummary is the details summary of a report block.
	ReportSummary = "📋 Report"
)

// ContentMarkers lists every vocabulary marker. It is the single place that
// knows what "already marked" means, so a block can never end up carrying two
// markers of the same or of two different kinds.
var ContentMarkers = []string{ReportSummary, ThinkingHeading, ProseMarker, SectionMarker, ToolSummaryPrefix}

// HasContentMarker reports whether text already starts with a vocabulary
// marker, which is how the prefix helpers stay idempotent.
func HasContentMarker(text string) bool {
	for _, marker := range ContentMarkers {
		if strings.HasPrefix(text, marker) {
			return true
		}
	}
	return false
}

// MarkProse prepends the prose marker to prose text exactly once. Text that
// already carries any vocabulary marker is returned untouched, so a paragraph
// that passes through several delivery stages is marked once, and a paragraph
// that is not prose (a section anchor, for example) is never given the prose
// marker.
func MarkProse(text string) string {
	if strings.TrimSpace(text) == "" || HasContentMarker(text) {
		return text
	}
	return ProseMarker + text
}

// MarkSection prepends the section marker to a run's section anchor text. Like
// MarkProse it is idempotent, so an anchor that reaches another delivery stage
// is not marked twice.
func MarkSection(text string) string {
	if strings.TrimSpace(text) == "" || HasContentMarker(text) {
		return text
	}
	return SectionMarker + text
}

// MarkProseBlock applies the prose marker to a rendered paragraph block, plain
// or rich text, and reports whether it marked anything. It is the recognition
// predicate and the mint point in one: a block that already carries a
// vocabulary marker keeps the kind it was minted with, so the sites that only
// have a rendered block (replayed buffer state, for example) decide what is
// prose by reading the marker constants instead of a literal, and no block ever
// ends up carrying two markers.
func MarkProseBlock(block map[string]any) bool {
	if block == nil || block["type"] != "paragraph" {
		return false
	}
	switch v := block["text"].(type) {
	case string:
		if HasContentMarker(v) {
			return false
		}
		block["text"] = ProseMarker + v
		return true
	case []any:
		if len(v) == 0 {
			return false
		}
		if plain, ok := v[0].(string); ok {
			if HasContentMarker(plain) {
				return false
			}
			v[0] = ProseMarker + plain
			return true
		}
		// Rich text that opens with a styled run: the marker goes in front of
		// it as its own plain run.
		block["text"] = append([]any{ProseMarker}, v...)
		return true
	}
	return false
}

// MarkProseMessage marks a common message. When every block of a rendered
// message is a paragraph the message is common prose, so its first paragraph
// carries the prose marker and the rest of the paragraphs are the continuation
// of the same prose. A document-style message (headings, lists, code, tables)
// keeps the structure the agent wrote and is not force-marked.
func MarkProseMessage(blocks []map[string]any) {
	for _, block := range blocks {
		if block == nil || block["type"] != "paragraph" {
			return
		}
	}
	for _, block := range blocks {
		if MarkProseBlock(block) {
			return
		}
	}
}

// ProseStreamBlock renders interim prose as a marked paragraph stream block.
// It is the one place the draft's prose paragraph is minted, so every prose
// paragraph the stream carries arrives marked and no delivery stage has to add
// the marker itself.
func ProseStreamBlock(text string) map[string]any {
	return map[string]any{"type": "paragraph", "text": ProseRichText(ToTelegram(MarkProse(text)))}
}
