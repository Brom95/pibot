package manager

import (
	"strings"
)

// The two shortening contracts this centre answers, moved here from the transitional formatting
// leaf this project has now deleted (row 16.12 of layered-module-architecture). They arrive here rather than
// into the interface side because each budget is a decision about what a reader is shown, and the
// centre is the package that owns such decisions; the interface side reaches them over the edge to
// the centre it already has, and no third copy appears.
//
// Row 9.1 dissolved the four local spellings these replaced - two of them under the same name with
// two different budgets - and refused to average them into a third contract. The distinction between
// the two below is the reason both remain: one shortens content and lets the mark that says "there
// was more" sit outside the budget, the other keeps the whole result inside a budget somebody else
// decided.

// TruncateContent keeps at most max runes of the string itself and then adds the sign, so the
// result may be one sign longer than max. Trailing spaces and tabs are dropped before the sign:
// an ellipsis after a space reads as a rendering accident.
//
// This is the contract the bridge used for a menu description and a session title, and the one the
// harness used for the first-message label of a session (its truncate40 was this function with max
// written into its name). A reader of a menu is looking at content, and the mark that says "there
// was more" is allowed to sit outside the budget because it is not content.
func TruncateContent(s string, max int, sign string) string {
	if max <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return strings.TrimRight(string(r[:max]), " \t") + sign
}

// TruncateTotal keeps the whole result - content and sign together - within max runes, reserving
// room for the sign instead of adding it on top. When max cannot hold the sign at all, the string
// is cut to max runes with no sign rather than returned longer than the budget it was given.
//
// This is the contract the harness used for a thinking block: a summary is written into a block
// whose size someone else decided, and a block that overflows its own bound is the failure this
// form exists to prevent. It is not the same promise as TruncateContent, which is why both remain
// and neither is renamed into the other.
func TruncateTotal(s string, max int, sign string) string {
	if max <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	cost := len([]rune(sign))
	if max <= cost {
		return string(r[:max])
	}
	return string(r[:max-cost]) + sign
}
