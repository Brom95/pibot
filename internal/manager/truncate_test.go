package manager

import "testing"

// TestTruncateContentKeepsRunesAndAddsItsSignOutsideTheBudget pins what the two bridge spellings
// and the harness's truncate40 did, including the parts a byte-counting implementation would get
// wrong: runes are the unit, so a multi-byte title is cut at a character boundary and never in the
// middle of one.
func TestTruncateContentKeepsRunesAndAddsItsSignOutsideTheBudget(t *testing.T) {
	cases := []struct {
		in   string
		max  int
		want string
	}{
		{"plain", 10, "plain"},
		{"plain", 5, "plain"},
		{"abcdefghij", 8, "abcdefgh…"},
		{"abcdefg  	", 7, "abcdefg…"},
		{"héllo wörld", 7, "héllo w…"},
		{"😀😀😀😀", 3, "😀😀😀…"},
		{"", 3, ""},
		{"abc", 0, "abc"},
	}
	for _, c := range cases {
		if got := TruncateContent(c.in, c.max, "…"); got != c.want {
			t.Errorf("TruncateContent(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
	}
	if got := TruncateContent("abcdefghij", 40, "…"); got != "abcdefghij" {
		t.Errorf("the 40-symbol session-label shape must leave a short title alone, got %q", got)
	}
	if got := len([]rune(TruncateContent("abcdefghij", 8, "…"))); got != 9 {
		t.Errorf("the sign sits outside the content budget: %d runes, want 9", got)
	}
}

// TestTruncateTotalReservesRoomForItsSignInsideTheBudget pins the thinking-block shape: the total
// never exceeds max, the sign replaces content rather than extending it, and a budget too small for
// the sign cuts the string instead of overflowing it.
func TestTruncateTotalReservesRoomForItsSignInsideTheBudget(t *testing.T) {
	cases := []struct {
		in   string
		max  int
		want string
	}{
		{"plain", 10, "plain"},
		{"abcdefghij", 8, "abcde..."},
		{"abcdefghij", 3, "abc"},
		{"abcdefghij", 2, "ab"},
		{"héllo wörld", 8, "héllo..."},
		{"", 5, ""},
		{"abc", 0, "abc"},
	}
	for _, c := range cases {
		if got := TruncateTotal(c.in, c.max, "..."); got != c.want {
			t.Errorf("TruncateTotal(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
	}
	for _, c := range []struct {
		in  string
		max int
	}{
		{"abcdefghij", 8},
		{"abcdefghij", 4},
		{"héllo wörld", 6},
	} {
		if got := TruncateTotal(c.in, c.max, "..."); len([]rune(got)) > c.max {
			t.Errorf("TruncateTotal(%q, %d) = %q, which is %d runes and breaks its own budget", c.in, c.max, got, len([]rune(got)))
		}
	}
}
