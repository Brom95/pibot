package tune

import (
	"io"
	"strings"
)

func bytesReader(raw []byte) *byteSliceReader { return &byteSliceReader{data: raw} }

// byteSliceReader exists so ReadEngineConfig can hand the file bytes to json.Decoder without importing the
// bytes package into the file that owns the reading rules.
type byteSliceReader struct {
	data []byte
	pos  int
}

func (r *byteSliceReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

// keysInFileOrder lists the top-level keys in the order the file carries them, by counting braces outside
// strings. A rewrite that reorders the keys of a configuration file makes a diff unreadable for the person
// who hand edited it, and this tuner is pointed at a file a person edits by hand.
func keysInFileOrder(raw []byte, doc map[string]any) []string {
	out := []string{}
	seen := map[string]bool{}
	depth := 0
	inString := false
	escaped := false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if c == jsonBackslash {
				escaped = true
				continue
			}
			if c == jsonQuote {
				inString = false
			}
			continue
		}
		switch c {
		case jsonOpenBrace, jsonCloseBracket:
			if c == jsonOpenBrace {
				depth++
				continue
			}
		case jsonCloseBrace:
			depth--
			continue
		case jsonQuote:
			if depth != 1 {
				continue
			}
			name, next, ok := readJSONString(raw, i)
			if !ok {
				continue
			}
			j := next
			for j < len(raw) && isJSONSpace(raw[j]) {
				j++
			}
			if j < len(raw) && raw[j] == jsonColon {
				if _, known := doc[name]; known && !seen[name] {
					seen[name] = true
					out = append(out, name)
				}
				i = next - 1
				continue
			}
			inString = true
			continue
		}
	}
	for key := range doc {
		if !seen[key] {
			out = append(out, key)
		}
	}
	return out
}

// readJSONString reads one JSON string that starts at index i and returns its decoded text and the index
// just past its closing quote.
func readJSONString(raw []byte, i int) (string, int, bool) {
	res := strings.Builder{}
	escaped := false
	for j := i + 1; j < len(raw); j++ {
		c := raw[j]
		if escaped {
			res.WriteByte(c)
			escaped = false
			continue
		}
		if c == jsonBackslash {
			escaped = true
			continue
		}
		if c == jsonQuote {
			return res.String(), j + 1, true
		}
		res.WriteByte(c)
	}
	return "", i, false
}

func isJSONSpace(c byte) bool {
	return c == jsonSpace || c == jsonTab || c == jsonNewline || c == jsonCarriageReturn
}
