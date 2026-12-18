package mermaid

import "testing"

func TestProbeDump(t *testing.T) {
	art, err := Render("sequenceDiagram\n A->>B: hi\n")
	t.Logf("SEQ ART:\n%s\nERR=%v", art, err)
}
