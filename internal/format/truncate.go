// Package format holds the rendering utilities more than one layer needs. Shortening a string is
// the oldest of them, and it arrived here as three local spellings in two packages rather than as
// one thing, so this file names the two contracts those spellings actually implemented instead of
// averaging them into a third.
package format

import (
	"strings"
)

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
	return strings.TrimRight(string(r[:max]), " 	") + sign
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
