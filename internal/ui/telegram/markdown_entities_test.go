package telegram

import "strings"
import "testing"

func TestToTelegramBold(t *testing.T) {
	got := ToTelegram("This is **bold** text")
	if got != "This is *bold* text" {
		t.Fatalf("got %q", got)
	}
}

func TestToTelegramBoldSingleAsterisk(t *testing.T) {
	got := ToTelegram("Note *emphasised* note")
	if got != "Note *emphasised* note" {
		t.Fatalf("got %q, want %q", got, "Note *emphasised* note")
	}
}

func TestToTelegramBoldDoubleAsterisk(t *testing.T) {
	got := ToTelegram("Note **emphasised** note")
	if got != "Note *emphasised* note" {
		t.Fatalf("got %q, want %q", got, "Note *emphasised* note")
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
	want := "Use _italic_ and *bold* with \\\\ backslash and 100% value"
	if got != want {
		t.Fatalf("ToTelegram = %q, want %q", got, want)
	}
}

func TestStripMarkdown(t *testing.T) {
	got := StripMarkdown("## Heading\n\n- item **one**\n- item two\n\nUse `go build ./...` now\n\nSee [docs](https://example.com).")
	want := "Heading\n\nitem one\nitem two\n\nUse go build ./... now\n\nSee docs."
	if got != want {
		t.Fatalf("StripMarkdown = %q, want %q", got, want)
	}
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

func TestChunkPreservesCodeBlock(t *testing.T) {
	text := "Run:\n\n```nim\nconsole.log(\"Hello, World!\");\n```\n\nDone!"
	chunks := Chunk(text, 10)
	// The code block must stay intact as a single chunk, not be split or joined with spaces.
	foundCodeBlock := false
	for _, c := range chunks {
		if strings.Contains(c, "```nim\nconsole.log(\"Hello, World!\");\n```") {
			foundCodeBlock = true
		}
	}
	if !foundCodeBlock {
		t.Fatalf("code block not preserved intact in chunks: %v", chunks)
	}
}

func TestToTelegramFencedCodeWithLanguage(t *testing.T) {
	got := ToTelegram("Run:\n\n```nim\nconsole.log(\"Hello, World!\");\n```\n\nDone!")
	want := "Run:\n\n```nim\nconsole.log(\"Hello, World!\");\n```\n\nDone\\!"
	if got != want {
		t.Fatalf("ToTelegram = %q, want %q", got, want)
	}
}

func TestToTelegramFencedCodeWithoutLanguage(t *testing.T) {
	got := ToTelegram("Run:\n\n```\nplain code\n```")
	want := "Run:\n\n```\nplain code\n```"
	if got != want {
		t.Fatalf("ToTelegram = %q, want %q", got, want)
	}
}
