package telegram

// What a finished call says about itself, read out of the result the agent side carried. This is not
// the rendering: the text of a call's result reaches the reader whole (openspec change
// show-tool-calls-whole-while-they-run, Decision 4), and what is read here is only what the collapsed
// line needs in order not to lie - above all, whether what the reader is looking at is the whole
// result or a window onto a longer one.
//
// The live shapes are recorded in this change's probes/README.md. They are not the documented shapes,
// and this file is written against the ones that arrive.

import (
	"encoding/json"
	"regexp"
	"strings"
)

// ToolResultShape is what a result reports about itself. Every field is the result's own claim, read
// from the field that actually carries it; nothing here is inferred from how the text reads.
type ToolResultShape struct {
	// Completed is the result's own answer to whether the step made it. The block carries a second
	// answer - the flag the agent side put on the finished call - and the collapsed line carries the failure
	// mark if either of the two does.
	Completed bool
	// WallTime is the step's own wording of how long it ran, when it words one. The duration the
	// agent side measured is the first source; this is the second, and it travels as written.
	WallTime string
	// Truncated says the text of this result is a window onto a longer one.
	Truncated bool
	// OutputFile is where the result itself says the whole text is kept, and OutputFileSet says it
	// said so at all: an empty OutputFile with the flag set is a result that named nothing, and the
	// line the reader gets must not point at nothing.
	OutputFile    string
	OutputFileSet bool
	// Text is what the result says, as distinct from how it is carried: the content items the agent
	// side reports the result with, one after another, with none of them dropped and nothing between
	// them added. TextFromEnvelope says this text was taken out of that carrying rather than being the
	// text the block already holds.
	Text             string
	TextFromEnvelope bool
}

var (
	scriptOutcome = regexp.MustCompile(`Script completed|Script failed|Script aborted`)
	wallTimeLine  = regexp.MustCompile(`(?m)^Wall time (.+)$`)
	// exitLine is how a plain-text shell result says how the command ended, and windowMarker is how a
	// shell result whose output was cut names the file the whole text was written to. Both are read
	// from the text because in the plain shape there is nowhere else to read them from.
	exitLine     = regexp.MustCompile(`(?m)(?:Command exited with code|exit code) (\d+)`)
	windowMarker = regexp.MustCompile(`(?m)^\[… output: (.+?)\]$`)
)

// ReadToolResultShape reads what a finished call's result reports about itself. ok is false when the
// text carries no such report at all - a result that says nothing about itself is shown whole, with
// a collapsed line built from what the agent side measured rather than from a guess here.
//
// Two shapes arrive and both are read: the object the agent side actually reports with, and the plain
// text its documentation describes. The object is tried first because the object is what the runs of
// 2026-11-10 carried.
func ReadToolResultShape(toolName, resultText string) (ToolResultShape, bool) {
	if env, ok := decodeResultEnvelope(resultText); ok {
		return env.shape(toolName), true
	}
	switch toolName {
	case "codemode":
		return textShape(resultText, true), true
	case "bash":
		return textShape(resultText, false), true
	}
	// A tool this reader has no rule for reports nothing it can be asked about: its result is shown
	// whole by the block all the same, and the collapsed line is built from what the agent side
	// measured rather than from a guess made here.
	return ToolResultShape{}, false
}

// resultEnvelope is the object the agent side reports a finished call with. Only the fields this
// presentation has a rule for are read; a field it has no rule for is left alone rather than guessed
// at. `details.calls` is one of those: the calls a script made reach the run as actions of their own
// and would be shown twice if this file read them again.
type resultEnvelope struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StructuredContent *struct {
		Truncated       *bool    `json:"truncated"`
		ExitCode        *int     `json:"exit_code"`
		WallTimeSeconds *float64 `json:"wall_time_seconds"`
		FullOutputPath  *string  `json:"full_output_path"`
	} `json:"structuredContent"`
	Details *struct {
		FullOutputPath string `json:"fullOutputPath"`
		Truncation     *struct {
			Truncated *bool   `json:"truncated"`
			By        *string `json:"truncatedBy"`
		} `json:"truncation"`
	} `json:"details"`
	IsError *bool `json:"isError"`
}

// decodeResultEnvelope accepts an object carrying content items, which is the shape the agent side
// reports with.
func decodeResultEnvelope(text string) (*resultEnvelope, bool) {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "{") || !strings.Contains(trimmed, `"content"`) {
		return nil, false
	}
	var env resultEnvelope
	if err := json.Unmarshal([]byte(trimmed), &env); err != nil {
		return nil, false
	}
	if len(env.Content) == 0 {
		return nil, false
	}
	return &env, true
}

// text returns the result's own text: the content items in the order the agent side reported them,
// joined with their line breaks kept. Nothing in them is dropped and nothing is added between them -
// the parts of a codemode result carry their own «==> text 1/2 <==» markers and the console its own
// markup, and those are pi's words about the step rather than this interface's, so they travel.
func (e *resultEnvelope) text() string {
	parts := make([]string, 0, len(e.Content))
	for _, item := range e.Content {
		if item.Text != "" {
			parts = append(parts, item.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// shape reads the envelope's own claims. The two questions the collapsed line is asked of a result
// have more than one field that could answer them, and the fields disagree - so each is answered from
// the field the measurements say is the one that speaks.
//
// Measured 2026-11-10 on a shell call whose output was cut to the last 2 000 of 4 000 lines:
// structuredContent.truncated read FALSE and no structuredContent.full_output_path key existed, while
// details.truncation.truncated read true and details.fullOutputPath named the file. A line reading
// the documented keys alone would have called a 2 000-line window the whole result.
func (e *resultEnvelope) shape(toolName string) ToolResultShape {
	shape := ToolResultShape{Completed: true, Text: e.text(), TextFromEnvelope: true}
	if e.IsError != nil && *e.IsError {
		shape.Completed = false
	}
	if toolName == "bash" && e.StructuredContent != nil && e.StructuredContent.ExitCode != nil && *e.StructuredContent.ExitCode != 0 {
		shape.Completed = false
	}
	if e.Details != nil && e.Details.Truncation != nil && e.Details.Truncation.Truncated != nil {
		shape.Truncated = *e.Details.Truncation.Truncated
	} else if e.StructuredContent != nil && e.StructuredContent.Truncated != nil {
		shape.Truncated = *e.StructuredContent.Truncated
	}
	if e.Details != nil && e.Details.FullOutputPath != "" {
		shape.OutputFile, shape.OutputFileSet = e.Details.FullOutputPath, true
	} else if e.StructuredContent != nil && e.StructuredContent.FullOutputPath != nil && *e.StructuredContent.FullOutputPath != "" {
		shape.OutputFile, shape.OutputFileSet = *e.StructuredContent.FullOutputPath, true
	}
	// The step's own words about its length, when it has any: the outcome header of a script result
	// carries them, and the header travels as a content item.
	for _, item := range e.Content {
		if m := wallTimeLine.FindStringSubmatch(item.Text); m != nil {
			shape.WallTime = strings.TrimSpace(m[1])
			break
		}
		if scriptOutcome.MatchString(item.Text) && !strings.Contains(item.Text, "Script completed") {
			shape.Completed = false
		}
	}
	return shape
}

// textShape reads the documented plain-text shape, which is what a result looks like when it arrives
// as prose: an outcome header, the step's own wall time, and for a failed step an exit line. A shell
// window whose whole text was written to a file says so in a marker at the end of its text, and that
// marker is the pointer the reader is owed.
func textShape(text string, isScript bool) ToolResultShape {
	shape := ToolResultShape{Completed: true, Text: text}
	if m := wallTimeLine.FindStringSubmatch(text); m != nil {
		shape.WallTime = strings.TrimSpace(m[1])
	}
	if isScript {
		if scriptOutcome.MatchString(text) && !strings.Contains(text, "Script completed") {
			shape.Completed = false
		}
		return shape
	}
	if m := exitLine.FindStringSubmatch(text); m != nil {
		shape.Completed = m[1] == "0"
	}
	if m := windowMarker.FindStringSubmatch(text); m != nil {
		shape.Truncated = true
		shape.OutputFile, shape.OutputFileSet = strings.TrimSpace(m[1]), true
	}
	return shape
}
