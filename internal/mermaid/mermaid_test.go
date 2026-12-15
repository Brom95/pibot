package mermaid

import (
	"strings"
	"testing"
)

// TestARenderDrawsBoxesArrowsAndEdgeWords pins the shape of the art: the node labels,
// the edge words, the box corners and the arrow head all stand in the picture, so a
// flowchart with a branch comes out as a readable diagram and not as loose text.
func TestARenderDrawsBoxesArrowsAndEdgeWords(t *testing.T) {
	src := "flowchart TD\n" +
		"    A[Читатель] --> B{Мост}\n" +
		"    B -->|да| C[Telegram]\n" +
		"    B -->|нет| D[Оффлайн]\n"
	art, err := Render(src)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	for _, want := range []string{"Читатель", "Мост", "Telegram", "Оффлайн", "да", "нет", "┌", "┐", "└", "┘", "│", "▼"} {
		if !strings.Contains(art, want) {
			t.Fatalf("the art lacks %q:\n%s", want, art)
		}
	}
}

// TestADecisionLabelSurvivesASecondMentionWithoutBrackets is the regression the port had
// to answer: a node named once with {label} and named again bare must keep its label, not
// fall back to its identity, so the decision reads Мост and never leaks the letter B.
func TestADecisionLabelSurvivesASecondMentionWithoutBrackets(t *testing.T) {
	src := "flowchart TD\n" +
		"    A --> B{Решение}\n" +
		"    B --> C[Дальше]\n"
	art, err := Render(src)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(art, "Решение") {
		t.Fatalf("the decision label was lost to its identity:\n%s", art)
	}
}

// TestAChainStacksTopDown says the layout runs the other way mermaid asks: the source of
// a chain sits above its target, so the reader reads the flow from the top down.
func TestAChainStacksTopDown(t *testing.T) {
	src := "flowchart TD\n" +
		"    Начало --> Середина\n" +
		"    Середина --> Конец\n"
	art, err := Render(src)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	top := strings.Index(art, "Начало")
	mid := strings.Index(art, "Середина")
	bottom := strings.Index(art, "Конец")
	if top < 0 || mid < 0 || bottom < 0 {
		t.Fatalf("a node of the chain is missing from the art:\n%s", art)
	}
	if !(top < mid && mid < bottom) {
		t.Fatalf("the chain does not stack top down (Начало=%d Середина=%d Конец=%d):\n%s", top, mid, bottom, art)
	}
}

// TestARenderRefusesASourceWithNoNodes says a fence that carries no node is an error the
// bridge can fall back on, not a picture of nothing.
func TestARenderRefusesASourceWithNoNodes(t *testing.T) {
	if _, err := Render("flowchart TD\n%% just a comment\n"); err == nil {
		t.Fatal("a source with no nodes was rendered instead of refused")
	}
}
