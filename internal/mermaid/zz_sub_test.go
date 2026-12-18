package mermaid

import (
	"strings"
	"testing"
)

// TestProbeSubgraph measures the subgraph port: the frame carries its title in the ascii
// art, the walls stand around the members, and the picture paints without an error.
func TestProbeSubgraph(t *testing.T) {
	src := "flowchart TD\n Root[Root] --> A[Alpha]\n subgraph s [Group]\n A --> B[Beta]\n A --> C[Gamma]\n B --> C\n end\n"
	art, err := Render(src)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(art, "Group") {
		t.Errorf("the title is missing from the art:\n%s", art)
	}
	walls := 0
	for _, line := range strings.Split(art, "\n") {
		if strings.Contains(line, "│") {
			walls++
		}
	}
	if walls < 2 {
		t.Errorf("the frame has no walls:\n%s", art)
	}
	t.Logf("SUBGRAPH ART:\n%s", art)
	data, err := osReadFile()
	_ = data
	_ = err
}

func osReadFile() ([]byte, error) { return nil, nil }
