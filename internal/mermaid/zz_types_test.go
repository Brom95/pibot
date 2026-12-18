package mermaid

import "testing"

// TestProbeTypes measures which diagram types the parser accepts: each source is
// parsed and rendered, and the probe prints the verdict per type.
func TestProbeTypes(t *testing.T) {
	srcs := map[string]string{
		"flowchart": "flowchart TD\n A --> B\n B --> C\n C --> A\n",
		"graph":     "graph LR\n A --> B\n",
		"subgraph":  "flowchart TD\n subgraph s\n A --> B\n end\n",
		"sequence":  "sequenceDiagram\n A->>B: hi\n",
		"class":     "classDiagram\n A <|-- B\n",
		"state":     "stateDiagram-v2\n [*] --> A\n A --> [*]\n",
		"er":        "erDiagram\n A ||--o{ B : has\n",
		"gantt":     "gantt\n title t\n section s\n a :0, 1d\n",
		"pie":       "pie\n \"A\": 1\n",
		"mindmap":   "mindmap\n root((x))\n child\n",
		"timeline":  "timeline\n title t\n 2020 : a\n",
		"gitgraph":  "gitGraph\n commit\n",
		"shapes":    "flowchart TD\n A((c)) --> B[[s]] --> C(((x)))\n",
		"chain":     "flowchart TD\n A --> B --> C\n",
		"dotted":    "flowchart TD\n A -.-> B\n A ==> C\n",
	}
	for name, src := range srcs {
		_, err := Render(src)
		if err != nil {
			t.Logf("TYPE %-10s err: %v", name, err)
			continue
		}
		t.Logf("TYPE %-10s ok", name)
	}
}
