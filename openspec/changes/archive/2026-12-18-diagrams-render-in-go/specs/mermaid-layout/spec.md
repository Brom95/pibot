# mermaid-layout

## ADDED Requirements

### Requirement: Every family the inventory named paints in Go
The renderer SHALL paint the families the inventory named - flowcharts with subgraphs, sequence diagrams, and the class, state, er, gantt and pie families - each with its own layout and paint in both the ascii art and the PNG, and a diagram type it does not paint SHALL answer an error so the bridge falls back to the text fence.

#### Scenario: A diagram type the renderer does not paint
- **WHEN** a mermaid fence opens with a diagram type the Go renderer does not paint
- **THEN** the render answers an error and the bridge delivers the fence as text

#### Scenario: A gantt and a pie
- **WHEN** a fence opens gantt or pie
- **THEN** the gantt bars ride the axis in proportion to their duration and the pie slices divide the circle by their shares, in both arts
