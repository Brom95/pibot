package translate

import "strings"

// splitProseRun cuts one prose run into pieces no longer than maxBytes, and the pieces rejoin to the source
// byte for byte. The order the design named is kept: a paragraph boundary first, then the end of a sentence,
// and nothing smaller than that. A unit that is itself longer than the budget - one unbroken word, one
// sentence with no end mark - is kept whole rather than chopped: an oversized piece is the service's own
// named refusal (measured on this machine: a 24120-character source answered HTTP 400), while a cut word is
// how a translation starts inventing things.
//
// Row 2.1 of a-long-answer-is-translated-in-chunks-or-says-so. Code is not in here at all: segments already
// separated prose from fenced blocks, and a piece of this function never carries a fence.
func splitProseRun(text string, maxBytes int) []string {
	if maxBytes <= 0 || len(text) <= maxBytes {
		return []string{text}
	}
	var pieces []string
	current := ""
	for _, paragraph := range paragraphBlocks(text) {
		if len(paragraph) > maxBytes {
			if current != "" {
				pieces = append(pieces, current)
				current = ""
			}
			pieces = append(pieces, sentenceBlocks(paragraph, maxBytes)...)
			continue
		}
		if current != "" && len(current)+len(paragraph) > maxBytes {
			pieces = append(pieces, current)
			current = ""
		}
		current += paragraph
	}
	if current != "" {
		pieces = append(pieces, current)
	}
	return pieces
}

// paragraphBlocks splits at blank lines and keeps the separators with the block that precedes them, so the
// blocks concatenate back into the source exactly.
func paragraphBlocks(text string) []string {
	blocks := strings.Split(text, "\n\n")
	for index := 0; index < len(blocks)-1; index++ {
		blocks[index] += "\n\n"
	}
	return blocks
}

// sentenceBlocks splits one oversized paragraph at sentence ends, keeping the end mark and the spaces that
// follow it with the sentence that owns them, and packs the sentences into pieces within the budget. A
// sentence longer than the budget stays one piece: it has no boundary to cut at.
func sentenceBlocks(text string, maxBytes int) []string {
	sentences := sentenceUnits(text)
	if len(sentences) == 1 {
		return []string{text}
	}
	var pieces []string
	current := ""
	for _, sentence := range sentences {
		if current != "" && len(current)+len(sentence) > maxBytes {
			pieces = append(pieces, current)
			current = ""
		}
		current += sentence
	}
	if current != "" {
		pieces = append(pieces, current)
	}
	return pieces
}

// sentenceUnits cuts at . ! ? ; and carries the spaces that follow each end mark along with it.
func sentenceUnits(text string) []string {
	var units []string
	start := 0
	for index := 0; index < len(text); index++ {
		switch text[index] {
		case '.', '!', '?', ';':
			end := index + 1
			for end < len(text) && (text[end] == ' ' || text[end] == '\t') {
				end++
			}
			units = append(units, text[start:end])
			start = end
			index = end - 1
		}
	}
	if start < len(text) {
		units = append(units, text[start:])
	}
	return units
}
