package tune

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// LoadCheck asks the engine itself whether a candidate configuration file is readable. It runs the pi binary
// in rpc mode against a scratch agent home that carries the candidate, with no prompt and no model request, so
// the check costs a process start and not a turn on the single engine slot. The engine reads its configuration
// when the extension loads at process start, which is measured (tasks row 6.3), so no session is needed to make
// it read the file.
type LoadCheck struct {
	PiBinary string
	Timeout  time.Duration
}

// EngineVerdict is what the engine said about the file it read. Warnings carries the text the engine wrote,
// once per message: the same fault arrives twice on this machine, once on stderr from the vendor loader and once
// as a notify request pi shows the reader.
type EngineVerdict struct {
	Home     string
	Binary   string
	Warnings []string
	Elapsed  time.Duration
	TimedOut bool
}

// buildScratchHome copies the shape of the home the engine reads today: the candidate configuration, the two
// files pi reads at start-up, and the npm tree the engine extension sits in. Without the npm tree the extension
// never loads and the check would report a clean file it never read.
func buildScratchHome(agentHome AgentHome, candidate []byte) (string, error) {
	scratch, err := os.MkdirTemp("", "pibot-tune-check-")
	if err != nil {
		return "", fmt.Errorf("cannot make the scratch agent home for the engine load check: %w", err)
	}
	configDir := filepath.Join(scratch, "pi-blackhole")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		_ = os.RemoveAll(scratch)
		return "", fmt.Errorf("cannot make the configuration directory of the scratch home: %w", err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "pi-blackhole-config.json"), candidate, 0o600); err != nil {
		_ = os.RemoveAll(scratch)
		return "", fmt.Errorf("cannot write the candidate into the scratch home: %w", err)
	}
	for _, name := range []string{"settings.json", "models.json"} {
		from := filepath.Join(agentHome.Dir, name)
		if !isDir(from) && !fileExists(from) {
			continue
		}
		if err := copyFile(from, filepath.Join(scratch, name)); err != nil {
			_ = os.RemoveAll(scratch)
			return "", err
		}
	}
	npm := filepath.Join(agentHome.Dir, "npm")
	if isDir(npm) {
		if err := os.Symlink(npm, filepath.Join(scratch, "npm")); err != nil {
			_ = os.RemoveAll(scratch)
			return "", fmt.Errorf("cannot link the npm tree the engine extension sits in: %w", err)
		}
	}
	return scratch, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// Run starts the check process and carries back what the engine said. A candidate that does not parse is not a
// run failure: the verdict is the point of the run.
func (c LoadCheck) Run(agentHome AgentHome, candidate []byte) (EngineVerdict, error) {
	if c.PiBinary == "" {
		return EngineVerdict{}, fmt.Errorf("the engine load check has no pi binary to run")
	}
	if !fileExists(c.PiBinary) {
		return EngineVerdict{}, fmt.Errorf("the engine load check cannot run %s: it is not a file I can start", c.PiBinary)
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 40 * time.Second
	}
	scratch, err := buildScratchHome(agentHome, candidate)
	if err != nil {
		return EngineVerdict{}, err
	}
	defer os.RemoveAll(scratch)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.PiBinary, "--mode", "rpc")
	cmd.Dir = scratch
	cmd.Env = append(os.Environ(), "PI_CODING_AGENT_DIR="+scratch)
	cmd.Stdin = strings.NewReader("")
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	runErr := cmd.Run()
	verdict := EngineVerdict{Home: scratch, Binary: c.PiBinary, Elapsed: time.Since(start)}
	if runErr != nil && ctx.Err() == nil && !strings.Contains(runErr.Error(), "signal:") {
		return verdict, fmt.Errorf("the engine load check could not complete with %s: %w", c.PiBinary, runErr)
	}
	verdict.TimedOut = ctx.Err() != nil
	verdict.Warnings = engineWarnings(stdout.String(), stderr.String())
	return verdict, nil
}

// engineWarnings picks the engine own sentences out of what the process wrote. The vendor loader warns on stderr
// with a blackhole prefix, and the same fault arrives as a notify request on the rpc stream.
func engineWarnings(stdoutText, stderrText string) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(text string) {
		text = strings.TrimSpace(text)
		if text == "" {
			return
		}
		marker := "blackhole:"
		index := strings.Index(text, marker)
		if index < 0 {
			return
		}
		body := strings.TrimSpace(text[index+len(marker):])
		if body == "" || seen[body] {
			return
		}
		seen[body] = true
		out = append(out, marker+" "+body)
	}
	for _, line := range strings.Split(stderrText, "\n") {
		add(line)
	}
	for _, line := range strings.Split(stdoutText, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var request struct {
			Type       string `json:"type"`
			Method     string `json:"method"`
			Message    string `json:"message"`
			NotifyType string `json:"notifyType"`
		}
		if err := json.Unmarshal([]byte(line), &request); err != nil {
			continue
		}
		if request.Type != "extension_ui_request" || request.Method != "notify" {
			continue
		}
		add(request.Message)
	}
	return out
}

// newWarnings names only the warnings the candidate added, because a warning the file already causes is the
// reader own problem: the tuner reports it instead of blaming it on a write it has not done yet.
func NewWarnings(baseline, candidate []string) []string {
	known := map[string]bool{}
	for _, line := range baseline {
		known[line] = true
	}
	out := []string{}
	for _, line := range candidate {
		if !known[line] {
			out = append(out, line)
		}
	}
	return out
}

// resolvePiBinary names which input produced the path it chose: the flag, PATH, or the file named in order.
func ResolvePiBinary(flagged string, home AgentHome) (string, string, error) {
	if flagged != "" {
		if !fileExists(flagged) {
			return "", "", fmt.Errorf("the -pi flag names %s, which is not a file the tuner can start", flagged)
		}
		return flagged, "the -pi flag", nil
	}
	if path, err := exec.LookPath("pi"); err == nil {
		return path, "PATH", nil
	}
	tried := []string{}
	for _, candidate := range []string{filepath.Join(home.Dir, "bin", "pi"), filepath.Join(home.Dir, "..", "bin", "pi")} {
		tried = append(tried, candidate)
		if fileExists(candidate) {
			return candidate, "the pi home it sits in", nil
		}
	}
	if home.Dir != "" {
		if path, err := exec.LookPath(filepath.Join(home.Dir, "bin", "pi")); err == nil {
			return path, "the pi home it sits in", nil
		}
	}
	return "", "", fmt.Errorf("the tuner found no pi binary to run the engine load check: it looked on PATH and at %s", strings.Join(tried, ", "))
}

// EngineCheckReport is the reader-facing text of one check run.
func EngineCheckReport(label string, verdict EngineVerdict) string {
	lines := []string{}
	lines = append(lines, fmt.Sprintf("engine load check (%s): ran %s against the scratch home %s in %s", label, verdict.Binary, verdict.Home, verdict.Elapsed.Round(100*time.Millisecond)))
	if verdict.TimedOut {
		lines = append(lines, "the check window closed before the process ended on its own; the lines it wrote before the window closed are carried here")
	}
	if len(verdict.Warnings) == 0 {
		lines = append(lines, "the engine named no warning about this file")
		return strings.Join(lines, "\n")
	}
	lines = append(lines, fmt.Sprintf("the engine named %d warning line(s) about this file:", len(verdict.Warnings)))
	for _, line := range verdict.Warnings {
		lines = append(lines, "  - "+line)
	}
	return strings.Join(lines, "\n")
}
