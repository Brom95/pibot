package telegram

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// ScriptResult is one documented script or shell tool result, taken apart into the parts the reader
// is owed: whether the step finished, how long it ran, how many parts of output it produced, the
// console lines, the error, and - for a shell call whose output was cut - where the full text lives.
//
// It carries no field for the script itself. The script is the input of the call, not a part of its
// result, and a presentation that invented one here would be guessing at structure the documented
// result does not carry.
type ScriptResult struct {
	Tool          string
	Completed     bool
	WallTime      string
	Items         []string
	Console       string
	Error         string
	OutputFile    string
	OutputFileSet bool
}

// PartCount is what a collapsed line says about how much output the step produced.
func (r ScriptResult) PartCount() int { return len(r.Items) }

var (
	scriptOutcome = regexp.MustCompile(`Script completed|Script failed|Script aborted`)
	wallTimeLine  = regexp.MustCompile(`(?m)^Wall time (.+)$`)
	partMarker    = regexp.MustCompile(`(?m)^==> ([a-z_ ]+) (\d+)/(\d+) <==`)
	consoleMarker = regexp.MustCompile(`(?m)^==> console_output <==`)
	errorLine     = regexp.MustCompile(`(?m)^Script error:`)
)

// ParseScriptResult reads a tool result the presentation knows how to read apart. It returns not-ok
// for a tool it does not know, and for any shape it cannot attribute to a documented part, so the
// caller keeps today rendering rather than inventing one.
func ParseScriptResult(toolName, resultText string) (ScriptResult, bool) {
	switch toolName {
	case "codemode":
		return parseCodemode(resultText)
	case "bash":
		return parseShell(resultText)
	}
	return ScriptResult{}, false
}

func parseCodemode(text string) (ScriptResult, bool) {
	outcome := scriptOutcome.FindString(text)
	if outcome == "" {
		return ScriptResult{}, false
	}
	res := ScriptResult{Tool: "codemode", Completed: outcome == "Script completed"}
	if m := wallTimeLine.FindStringSubmatch(text); m != nil {
		res.WallTime = strings.TrimSpace(m[1])
	}

	body := text
	if i := strings.Index(text, "Output:"); i >= 0 {
		body = text[i+len("Output:"):]
	}
	if m := errorLine.FindStringIndex(body); m != nil {
		res.Error = strings.TrimSpace(body[m[0]:])
		body = body[:m[0]]
	}

	sections := splitOnMarkers(body)
	if len(sections) == 0 {
		if trimmed := strings.TrimSpace(body); trimmed != "" {
			res.Items = append(res.Items, trimmed)
		}
	}
	for _, sec := range sections {
		if sec.kind == "console_output" {
			res.Console = strings.TrimSpace(sec.text)
			continue
		}
		if trimmed := strings.TrimSpace(sec.text); trimmed != "" {
			res.Items = append(res.Items, trimmed)
		}
	}
	if res.Completed && len(res.Items) == 0 && res.Console == "" && res.Error == "" {
		return ScriptResult{}, false
	}
	return res, true
}

type resultSection struct {
	kind string
	text string
}

// splitOnMarkers cuts a result body into the sections its markers name and consumes the markers:
// the reader is owed the payload of each section, never the bookkeeping the result uses to number
// them. A body without markers is not a documented multi-part result and comes back empty.
func splitOnMarkers(body string) []resultSection {
	var indexes [][]int
	for _, re := range []*regexp.Regexp{partMarker, consoleMarker} {
		indexes = append(indexes, re.FindAllStringIndex(body, -1)...)
	}
	if len(indexes) == 0 {
		return nil
	}
	for i := 1; i < len(indexes); i++ {
		for j := i; j > 0 && indexes[j][0] < indexes[j-1][0]; j-- {
			indexes[j], indexes[j-1] = indexes[j-1], indexes[j]
		}
	}
	sections := make([]resultSection, 0, len(indexes))
	for i, idx := range indexes {
		end := len(body)
		if i+1 < len(indexes) {
			end = indexes[i+1][0]
		}
		kind := "text"
		if consoleMarker.MatchString(body[idx[0]:idx[1]]) {
			kind = "console_output"
		} else if sub := partMarker.FindStringSubmatch(body[idx[0]:idx[1]]); sub != nil {
			kind = sub[1]
		}
		sections = append(sections, resultSection{kind: kind, text: body[idx[1]:end]})
	}
	return sections
}

type shellResultJSON struct {
	ExitCode        *int     `json:"exit_code"`
	Output          string   `json:"output"`
	Truncated       *bool    `json:"truncated"`
	FullOutputPath  *string  `json:"full_output_path"`
	WallTimeSeconds *float64 `json:"wall_time_seconds"`
}

// parseShell reads a shell result by its documented keys. Anything that does not decode into them
// is not a shape this presentation is written for.
func parseShell(text string) (ScriptResult, bool) {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "{") {
		return ScriptResult{}, false
	}
	var parsed shellResultJSON
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return ScriptResult{}, false
	}
	if parsed.ExitCode == nil && parsed.Output == "" {
		return ScriptResult{}, false
	}
	res := ScriptResult{Tool: "bash"}
	res.Completed = parsed.ExitCode != nil && *parsed.ExitCode == 0
	if parsed.WallTimeSeconds != nil {
		res.WallTime = fmt.Sprintf("%g", *parsed.WallTimeSeconds) + " seconds"
	}
	if out := strings.TrimSpace(parsed.Output); out != "" {
		res.Items = append(res.Items, out)
	}
	if parsed.FullOutputPath != nil && *parsed.FullOutputPath != "" {
		res.OutputFile = *parsed.FullOutputPath
		res.OutputFileSet = true
	}
	if parsed.Truncated != nil && *parsed.Truncated && !res.OutputFileSet {
		res.Error = "output was cut and the result names no file holding the full text"
	}
	if len(res.Items) == 0 && res.Error == "" && res.OutputFile == "" {
		return ScriptResult{}, false
	}
	return res, true
}
