package format

import "testing"

func TestToTelegramBold(t *testing.T) {
	got := ToTelegram("This is **bold** text")
	if got != "This is *bold* text" {
		t.Fatalf("got %q", got)
	}
}

func TestToTelegramItalic(t *testing.T) {
	got := ToTelegram("This is _italic_ text")
	if got != "This is _italic_ text" {
		t.Fatalf("got %q", got)
	}
}

func TestToTelegramUnderline(t *testing.T) {
	got := ToTelegram("This is __underline__ text")
	if got != "This is __underline__ text" {
		t.Fatalf("got %q", got)
	}
}

func TestToTelegramStrikethrough(t *testing.T) {
	got := ToTelegram("This is ~strike~ text")
	if got != "This is ~strike~ text" {
		t.Fatalf("got %q", got)
	}
}

func TestToTelegramSpoiler(t *testing.T) {
	got := ToTelegram("This is ||spoiler|| text")
	if got != "This is ||spoiler|| text" {
		t.Fatalf("got %q", got)
	}
}

func TestToTelegramCode(t *testing.T) {
	got := ToTelegram("Use `go build ./...` now")
	if got != "Use `go build ./...` now" {
		t.Fatalf("got %q", got)
	}
}

func TestToTelegramLink(t *testing.T) {
	got := ToTelegram("See [docs](https://example.com) here")
	if got != "See [docs](https://example.com) here" {
		t.Fatalf("got %q", got)
	}
}

func TestToTelegramEscaping(t *testing.T) {
	got := ToTelegram("Use _italic_ and **bold** with \\ backslash and 100% value")
	t.Logf("escaped: %q", got)
}

func TestChunk(t *testing.T) {
	chunks := Chunk("hello world", 5)
	if len(chunks) != 2 || chunks[0] != "hello" || chunks[1] != "world" {
		t.Fatalf("chunks: %v", chunks)
	}
	long := "a\nb\nc"
	chunks = Chunk(long, 2)
	if len(chunks) != 3 || chunks[0] != "a" || chunks[1] != "b" || chunks[2] != "c" {
		t.Fatalf("chunks: %v", chunks)
	}
}
