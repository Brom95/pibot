package telegram

import (
	"strings"
	"testing"
	"unicode/utf16"
)

// Telegram counts a command description in characters, which for it means UTF-16
// code units - the same unit the presentation code cuts descriptions to
// CommandDescriptionMaxLen with. AdvertRefusal is the transport's check of an
// advert against the bounds it declares, so it has to count the way Telegram
// counts: a description of two hundred characters outside ASCII is 400 bytes worth of
// text and 200 Telegram characters, and refusing it is the transport rejecting
// something its own reader would happily advertise.
func TestAdvertRefusalCountsCharactersTheWayTelegramCountsThem(t *testing.T) {
	multiByte := strings.Repeat("çéïöüáéí", 25) // 200 characters outside ASCII, 400 bytes
	c := Command{Command: "describe", Description: multiByte}
	if got := len(multiByte); got < 300 {
		t.Fatalf("the fixture is %d bytes, which does not separate bytes from characters", got)
	}
	if units := len(utf16.Encode([]rune(multiByte))); units > CommandDescriptionMaxLen {
		t.Fatalf("the fixture is %d Telegram characters, which no longer shows the difference", units)
	}
	if reason := AdvertRefusal(c); reason != "" {
		t.Fatalf("AdvertRefusal refused an advert Telegram would take: %s (fixture: %d Telegram characters, %d bytes)", reason, len(utf16.Encode([]rune(multiByte))), len(multiByte))
	}
	tooLong := strings.Repeat("é", CommandDescriptionMaxLen+1)
	if reason := AdvertRefusal(Command{Command: "describe", Description: tooLong}); reason == "" {
		t.Fatalf("AdvertRefusal took an advert Telegram would refuse: %d Telegram characters over the limit of %d", len(utf16.Encode([]rune(tooLong))), CommandDescriptionMaxLen)
	}
}
