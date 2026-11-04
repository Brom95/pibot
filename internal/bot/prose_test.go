package bot

import (
	"strings"
	"testing"

	tui "github.com/brom/pibot/internal/ui/telegram"
)

// richTextOf flattens the rich text a paragraph block carries so a test can read
// the characters the user would see.
func proseRunText(t *testing.T, v any) string {
	t.Helper()
	switch x := v.(type) {
	case string:
		return x
	case []any:
		var b strings.Builder
		for _, run := range x {
			switch r := run.(type) {
			case string:
				b.WriteString(r)
			case map[string]any:
				b.WriteString(proseRunText(t, r["text"]))
			default:
				t.Fatalf("unexpected rich text run %T", run)
			}
		}
		return b.String()
	default:
		t.Fatalf("unexpected rich text %T", v)
		return ""
	}
}

// TestProseRichTextKeepsUnderscoreNames is the live defect: the rich prose path
// delivered a tool name with its underscores removed, because the markers were
// stripped out of an identifier.
func TestProseRichTextKeepsUnderscoreNames(t *testing.T) {
	in := tui.ToTelegram("Use mcp__ripwire__uses and /opsx_propose here")
	got := proseRunText(t, tui.ProseRichText(in))
	for _, want := range []string{"mcp__ripwire__uses", "/opsx_propose"} {
		if !strings.Contains(got, want) {
			t.Fatalf("tui.ProseRichText(%q) = %q, want it to contain %q", in, got, want)
		}
	}
	if strings.Contains(got, "\\") {
		t.Fatalf("proseRichText left escape backslashes in %q", got)
	}
}

// TestProseRichTextKeepsCodeSpanContent keeps a code span verbatim through the
// rich conversion.
func TestProseRichTextKeepsCodeSpanContent(t *testing.T) {
	in := tui.ToTelegram("call `mcp__ripwire__uses` now")
	got := proseRunText(t, tui.ProseRichText(in))
	if !strings.Contains(got, "mcp__ripwire__uses") {
		t.Fatalf("tui.ProseRichText(%q) = %q, want the code text verbatim", in, got)
	}
	if strings.Contains(got, "`") {
		t.Fatalf("proseRichText left code backticks in %q", got)
	}
}

// TestProseRichTextUnescapesLiteralUnderscore covers the order the conversion
// must keep: markdown is stripped while the escapes still mark which characters
// are literals, so an escaped underscore survives as one underscore.
func TestProseRichTextUnescapesLiteralUnderscore(t *testing.T) {
	got := proseRunText(t, tui.ProseRichText(`foo\_bar\_baz`))
	if got != "foo_bar_baz" {
		t.Fatalf("tui.ProseRichText(`foo\\_bar\\_baz`) = %q, want %q", got, "foo_bar_baz")
	}
}

// TestProseRichTextStillFormatsBoldUnderline keeps the formatting that works
// today: genuine delimiters are consumed and never leak as markers.
func TestProseRichTextStillFormatsBoldUnderline(t *testing.T) {
	got := proseRunText(t, tui.ProseRichText(tui.ToTelegram("This is __underline__ and *bold* text")))
	if got != "This is underline and bold text" {
		t.Fatalf("proseRichText markers leak: %q", got)
	}
}
