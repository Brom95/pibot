package mermaid

import (
	"strings"
	"testing"
)

// TestProbeTypes2 measures what the parser draws per type: the art's non-empty
// lines and whether the node labels stand in it.
func TestProbeTypes2(t *testing.T) {
	srcs := map[string]string{
		"flowchart": "flowchart TD\n A --> B\n B --> C\n C --> A\n",
		"sequence":  "sequenceDiagram\n A->>B: hi\n",
		"class":     "classDiagram\n A <|-- B\n",
		"state":     "stateDiagram-v2\n [*] --> A\n",
		"er":        "erDiagram\n A ||--o{ B : has\n",
		"gantt":     "gantt\n title t\n section s\n a :0, 1d\n",
		"pie":       "pie\n \"A\": 1\n",
		"subgraph":  "flowchart TD\n subgraph s\n A --> B\n end\n",
		"shapes":    "flowchart TD\n A((c)) --> B[[s]]\n",
		"dotted":    "flowchart TD\n A -.-> B\n A ==> C\n",
	}
	for name, src := range srcs {
		art, err := Render(src)
		lines := 0
		for _, l := range strings.Split(art, "\n") {
			if strings.TrimSpace(l) != "" {
				lines++
			}
		}
		t.Logf("ART %-10s lines=%d err=%v", name, lines, err)
	}
}
