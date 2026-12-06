package telegram

import "testing"

// TestIntrawordUnderscoresSurvive is the live shape of the defect: a tool name,
// a command name and an identifier each carry underscores that the conversion
// read as emphasis markup, so the names arrived with their underscores deleted.
// CommonMark §6.2 disallows intraword `_` emphasis for exactly this reason.
func TestIntrawordUnderscoresSurvive(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"tool name", "call mcp__ripwire__uses now", "call mcp__ripwire__uses now"},
		{"command name", "run /opsx_propose next", "run /opsx_propose next"},
		{"two commands", "/opsx_propose /opsx_apply done", "/opsx_propose /opsx_apply done"},
		{"identifier", "snake_case_name holds", "snake_case_name holds"},
		{"file name", "see internal/ui/telegram/bot_test.go here", "see internal/ui/telegram/bot_test.go here"},
	}
	for _, c := range cases {
		t.Run("strip prose "+c.name, func(t *testing.T) {
			if got := StripProseInline(c.in); got != c.want {
				t.Fatalf("StripProseInline(%q) = %q, want %q", c.in, got, c.want)
			}
		})
		t.Run("strip markdown "+c.name, func(t *testing.T) {
			if got := StripMarkdown(c.in); got != c.want {
				t.Fatalf("StripMarkdown(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

// TestGenuineEmphasisIsStillConverted keeps the marker semantics that already
// work: delimiters that are properly flanked still become formatted text.
func TestGenuineEmphasisIsStillConverted(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"This is __underline__ and _italic_ text", "This is underline and italic text"},
		{"__start__ of line", "start of line"},
		{"end of _emphasis_", "end of emphasis"},
		{"list: _one_ _two_", "list: one two"},
	}
	for _, c := range cases {
		if got := StripProseInline(c.in); got != c.want {
			t.Errorf("StripProseInline(%q) = %q, want %q", c.in, got, c.want)
		}
		if got := StripMarkdown(c.in); got != c.want {
			t.Errorf("StripMarkdown(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestUnderscoresAreEscapedWhenNotDelimiters is the MarkdownV2 half of the same
// rule: text that is not emphasis must carry escaped underscores so Telegram
// cannot invent an entity.
func TestUnderscoresAreEscapedWhenNotDelimiters(t *testing.T) {
	if got := ToTelegram("mcp__ripwire__uses"); got != `mcp\_\_ripwire\_\_uses` {
		t.Fatalf("ToTelegram intraword: got %q", got)
	}
	if got := ToTelegram("snake_case_name"); got != `snake\_case\_name` {
		t.Fatalf("ToTelegram identifier: got %q", got)
	}
	if got := ToTelegram("This is __underline__ text"); got != "This is __underline__ text" {
		t.Fatalf("ToTelegram genuine underline: got %q", got)
	}
	if got := ToTelegram("This is _italic_ text"); got != "This is _italic_ text" {
		t.Fatalf("ToTelegram genuine italic: got %q", got)
	}
}

// TestCodeSpanContentIsNotReparsed keeps code verbatim: the characters inside a
// code span are content, never markup.
func TestCodeSpanContentIsNotReparsed(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"see `mcp__ripwire__uses` here", "see mcp__ripwire__uses here"},
		{"a `x~y` b", "a x~y b"},
	}
	for _, c := range cases {
		if got := StripProseInline(c.in); got != c.want {
			t.Errorf("StripProseInline(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	// StripMarkdown goes one step further and removes the bold markers too, while
	// the code span content still survives verbatim.
	if got := StripMarkdown("bold *run* with `a__b`"); got != "bold run with a__b" {
		t.Errorf("StripMarkdown with code span = %q, want %q", got, "bold run with a__b")
	}
}

// TestEmphasisSpansAreReported checks the shared finder the conversion paths use
// so they cannot disagree about which underscore runs are delimiters.
func TestEmphasisSpansAreReported(t *testing.T) {
	got := EmphasisSpans("call mcp__ripwire__uses and __real__ _it_ here", "__")
	want := [][]int{{28, 36}}
	if !sameSpans(got, want) {
		t.Fatalf("EmphasisSpans(__) = %v, want %v", got, want)
	}
	got = EmphasisSpans("call mcp__ripwire__uses and __real__ _it_ here", "_")
	want = [][]int{{37, 41}}
	if !sameSpans(got, want) {
		t.Fatalf("EmphasisSpans(_) = %v, want %v", got, want)
	}
	if got := EmphasisSpans("`a__b__c` and __x__", "__"); !sameSpans(got, [][]int{{14, 19}}) {
		t.Fatalf("EmphasisSpans inside code: got %v", got)
	}
}

func sameSpans(a, b [][]int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i][0] != b[i][0] || a[i][1] != b[i][1] {
			return false
		}
	}
	return true
}
