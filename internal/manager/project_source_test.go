package manager

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
)

// TestManagerAnswersTheDeclaredProjectSourcePort is row 3.4's port half, first half,
// written red before any implementation. Measured on ddc06ae: agent.ProjectSource
// (internal/agent/ports.go:75) is answered by nobody in the tree - the only place it
// appears besides its declaration is the seam-guard fake in internal/agent/agent_test.go -
// while the bridge reads every project directory through pi.SessionCatalogReader
// (internal/pi/ports.go:42), a ten-method fat reader the boundary guard cannot see
// through as a port. The row asks the reads to travel behind the declared ports, so the
// centre has to answer the port it already has the facts for.
//
// The port answers with agent.ProjectMeta, which carries a directory and nothing else:
// a label for a reader is the interface layer's wording and a session count is a
// session listing's answer, so neither belongs here (internal/agent/session.go:56).
func TestManagerAnswersTheDeclaredProjectSourcePort(t *testing.T) {
	// The compile-time half: a centre that stops answering the port stops compiling.
	var source agent.ProjectSource = (*Manager)(nil)
	_ = source

	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	if err := os.MkdirAll(filepath.Join(sessionsDir, "--media-x-project"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionsDir, "--media-x-project", "2026-10-23.jsonl"),
		[]byte("{\"type\":\"session\",\"id\":\"abc\",\"cwd\":\"/tmp/proj\"}\n"), 0o644); err != nil {
		t.Fatalf("write session: %v", err)
	}

	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	m.SetSessionRecords(agentpi.SessionStore{Dir: sessionsDir})

	projects, err := m.Projects(context.Background())
	if err != nil {
		t.Fatalf("Projects: %v", err)
	}
	if len(projects) != 1 || projects[0].Dir != "/tmp/proj" {
		t.Fatalf("Projects = %+v, want the one directory the agent store holds", projects)
	}

	merged, err := m.MergedProjects(context.Background())
	if err != nil {
		t.Fatalf("MergedProjects: %v", err)
	}
	if len(merged) != 1 || merged[0].Dir != "/tmp/proj" {
		t.Fatalf("MergedProjects = %+v, want the merged set the centre keeps", merged)
	}
}

// TestProjectsCarriesOnlyTheDirectoryThePortCarries keeps the port honest about what it
// does not know here: a directory, and no reader-facing label borrowed from the bridge.
func TestProjectsCarriesOnlyTheDirectoryThePortCarries(t *testing.T) {
	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	if err := os.MkdirAll(filepath.Join(sessionsDir, "--a"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionsDir, "--a", "s.jsonl"), []byte("{\"cwd\":\"/tmp/one\"}\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	m.SetSessionRecords(agentpi.SessionStore{Dir: sessionsDir})

	projects, err := m.Projects(context.Background())
	if err != nil {
		t.Fatalf("Projects: %v", err)
	}
	if len(projects) != 1 || projects[0].Dir != "/tmp/one" {
		t.Fatalf("Projects = %+v, want exactly one agent.ProjectMeta carrying only a Dir", projects)
	}
}
