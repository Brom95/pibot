package telegram

// The resolver that reads the markdown the agent wrote, before anything else can be drawn from it.
//
// Measured in this checkout on 2026-11-16: the prose path stripped markers in passes and minted bold from one
// spelling only, so `**x**` became bold through a normalisation step while a code span, an italic run inside a
// bold run, or a link were taken out as markers with no run behind them. Row 4.1 of
// openspec/changes/render-agent-markdown-whole-in-telegram asks for the resolver first: runs minted from raw
// markdown, a span resolved by recursing into it, and a marker the rules decline left in the text.

import (
	"reflect"
	"testing"
)

func TestTheResolverMintsRunsAndRecurses(t *testing.T) {
	// The double spelling, which the old path reached only by rewriting it into the single one first.
	if got := InlineRich("**x**"); !reflect.DeepEqual(got, map[string]any{"type": "bold", "text": "x"}) {
		t.Fatalf("`**x**` resolves to %#v, want one bold run of x", got)
	}
	// The single spelling, which is what the agent writes when it thinks in Telegram's own markers.
	if got := InlineRich("*x*"); !reflect.DeepEqual(got, map[string]any{"type": "bold", "text": "x"}) {
		t.Fatalf("`*x*` resolves to %#v, want one bold run of x", got)
	}
	// A span is resolved by recursing into it: the italic run sits inside the bold one, and the words the
	// agent wrote around it stay beside it in the bold run.
	nested := InlineRich("**bold _it_**")
	want := map[string]any{"type": "bold", "text": []any{"bold ", map[string]any{"type": "italic", "text": "it"}}}
	if !reflect.DeepEqual(nested, want) {
		t.Fatalf("`**bold _it_**` resolves to\n%#v\nwant\n%#v", nested, want)
	}
	// A marker the rules decline is not a marker: the text arrives with its underscores, because the agent
	// wrote them and nothing in the sentence makes them delimiters.
	plain := InlineRich("_ not emphasis _")
	if s, ok := plain.(string); !ok || s != "_ not emphasis _" {
		t.Fatalf("`_ not emphasis _` resolves to %#v, want the plain text with its underscores", plain)
	}
	// And a marker the agent escaped is the character it wrote, not a delimiter.
	esc := InlineRich(`a \*literal asterisk\* here`)
	s, ok := esc.(string)
	if !ok || s != "a *literal asterisk* here" {
		t.Fatalf("an escaped marker resolves to %#v, want its character with the backslash gone", esc)
	}
}
