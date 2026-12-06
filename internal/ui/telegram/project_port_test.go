package telegram

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	"testing"
)

// portProjectStub answers the declared port and nothing else, so a project directory it
// reports cannot come from anywhere else.
type portProjectStub struct {
	dirs   []string
	merged []string
}

func (s *portProjectStub) Projects(ctx context.Context) ([]agent.ProjectMeta, error) {
	out := make([]agent.ProjectMeta, 0, len(s.dirs))
	for _, d := range s.dirs {
		out = append(out, agent.ProjectMeta{Dir: d})
	}
	return out, nil
}

func (s *portProjectStub) MergedProjects(ctx context.Context) ([]agent.ProjectMeta, error) {
	out := make([]agent.ProjectMeta, 0, len(s.merged))
	for _, d := range s.merged {
		out = append(out, agent.ProjectMeta{Dir: d})
	}
	return out, nil
}

// TestBridgeProjectReadsGoThroughTheDeclaredProjectPort is the bridge half of row 3.4,
// written red first. Measured on ddc06ae: every project directory a reader is offered
// comes from b.catalog - pi.SessionCatalogReader, the bridge's own ten-method reader -
// at the bridge's bot.go:1596, 2018, 2028, 2287 and 2440, before row 16.14 moved it, while the abstraction's
// project port (agent.ProjectSource, internal/agent/ports.go:75) is answered only by a
// fake inside internal/agent/agent_test.go. A port nobody reads through is vocabulary,
// not a boundary; the bridge has to read through it for the boundary to exist.
func TestBridgeProjectReadsGoThroughTheDeclaredProjectPort(t *testing.T) {
	b := &Bot{
		cfg:      &Settings{},
		tg:       &fakeTransport{},
		projects: seamProjects{source: &portProjectStub{dirs: []string{"/tmp/port-only"}, merged: []string{"/tmp/merged-port"}}},
	}

	if got := b.projectDirs(context.Background()); len(got) != 1 || got[0] != "/tmp/port-only" {
		t.Fatalf("projectDirs = %v, want the directory the declared project port reports", got)
	}
	if got := b.mergedProjectDirs(context.Background()); len(got) != 1 || got[0] != "/tmp/merged-port" {
		t.Fatalf("mergedProjectDirs = %v, want the merged set the declared project port reports", got)
	}
}

// TestProjectReadsWithoutTheProjectPortRefuseInsteadOfPanicking keeps the absence path
// the bridge is answerable for: a chat wired without the capability is told nothing and
// the journal says why, rather than the daemon dying on a nil port while a reader waits.
func TestProjectReadsWithoutTheProjectPortRefuseInsteadOfPanicking(t *testing.T) {
	b := &Bot{cfg: &Settings{}, tg: &fakeTransport{}}
	if got := b.projectDirs(context.Background()); len(got) != 0 {
		t.Fatalf("projectDirs without the port = %v, want nothing offered", got)
	}
	if got := b.mergedProjectDirs(context.Background()); len(got) != 0 {
		t.Fatalf("mergedProjectDirs without the port = %v, want nothing offered", got)
	}
}
