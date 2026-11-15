package pi

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// forbiddenUnder imports the adapter may never have, whatever else it may need:
// the shrinking bridge it was extracted from, the interface layer that sits above
// the centre, the centre itself, and the hub the centre fans output through. The
// rule is about direction — this package answers asks about a conversation or a
// run inside one, and it has no business knowing conversations, projects or
// readers exist.
var forbiddenUnder = []string{
	"pibot/internal/pi",
	"github.com/brom/pibot/internal/pi",
	"pibot/internal/ui/telegram",
	"github.com/brom/pibot/internal/ui/telegram",
	"pibot/internal/manager",
	"github.com/brom/pibot/internal/manager",
	"pibot/internal/hub",
	"github.com/brom/pibot/internal/hub",
	"pibot/internal/ui",
	"github.com/brom/pibot/internal/ui",
	"pibot/internal/telegram",
	"github.com/brom/pibot/internal/telegram",
	"pibot/internal/telegramui",
	"github.com/brom/pibot/internal/telegramui",
}

// allowedUnder imports the adapter is permitted to have from this module: the
// public contract every layer shares, and the agent abstraction whose ports this
// package implements.
var allowedUnder = []string{
	"pibot/internal/contract",
	"github.com/brom/pibot/internal/contract",
	"pibot/internal/agent",
	"github.com/brom/pibot/internal/agent",
}

// TestAdapterPackageImportsOnlyWhatItMay reads this package's own source rather
// than its link graph, so it holds while the bridge still imports this package
// during the move (a link-graph check would also see the bridge's side and read
// the transition as a violation). A file here that reaches for the bridge, the
// centre or the interface layer fails by name, which is what keeps the boundary
// from decaying back into the shape internal/pi had.
func TestAdapterPackageImportsOnlyWhatItMay(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read package directory: %v", err)
	}
	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		checked++
		fileset := token.NewFileSet()
		parsed, err := parser.ParseFile(fileset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, spec := range parsed.Imports {
			path := strings.Trim(strings.Trim(spec.Path.Value, `"`), "`")
			for _, forbidden := range forbiddenUnder {
				if path == forbidden || strings.HasPrefix(path, forbidden+"/") {
					t.Errorf("%s imports %q, which this adapter may not import", name, path)
				}
			}
			if !strings.Contains(path, "pibot/internal/") {
				continue
			}
			permitted := false
			for _, allowed := range allowedUnder {
				if path == allowed || strings.HasPrefix(path, allowed+"/") {
					permitted = true
					break
				}
			}
			if !permitted {
				t.Errorf("%s imports %q: this adapter may import internal/contract and internal/agent from this module, and nothing else", name, path)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no non-test source files found in the adapter package: the guard would pass vacuously")
	}
}

// TestAdapterPackageNamesNothingInTheCentresVocabulary guards the one overlap the
// split has to survive a whole group of moves: names this package declares are
// pi's own or adapter machinery, and the centre's vocabulary — the conversation,
// the project, the registry, the queue — is declared by other packages and
// reaches this one only through internal/agent and internal/contract. It checks
// the same file set as the import guard, and it names what would collide.
func TestAdapterPackageNamesNothingInTheCentresVocabulary(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read package directory: %v", err)
	}
	// Names the centre owns: an adapter that declared one of these would be
	// deciding which conversation a machine serves, which is never its ask.
	centre := map[string]string{
		"Manager":            "the centre owns the registry of sessions per conversation",
		"Registry":           "the centre owns the registry of sessions per conversation",
		"ChatState":          "the centre owns what a conversation remembers",
		"ConversationKey":    "a conversation is the centre's concept",
		"ConversationState":  "a conversation is the centre's concept",
		"Project":            "a project is the centre's concept",
		"ProjectCatalog":     "the centre owns projects and their lifecycle",
		"ProjectRegistry":    "the centre owns projects and their lifecycle",
		"Queue":              "the centre owns what a conversation queues",
		"Ledger":             "the centre owns the delivery ledger",
		"DetailStore":        "the centre owns how much of a run a reader sees",
		"DetailLevel":        "the centre owns how much of a run a reader sees",
		"DetailLevels":       "the centre owns how much of a run a reader sees",
		"StatusLine":         "the centre owns what a reader may ask to see",
		"StatusLineSettings": "the centre owns what a reader may ask to see",
		"AgentCommand":       "the centre owns the command list a reader sees",
		"Harness":            "the bridge seam being deleted, never an adapter's own name",
		"OutputHub":          "the hub belongs to the centre's output fan",
		"AgentHub":           "the hub belongs to the centre's output fan",
		"SessionEntry":       "the centre's listing vocabulary",
		"SessionMeta":        "the centre's listing vocabulary",
	}
	declared := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		fileset := token.NewFileSet()
		parsed, err := parser.ParseFile(fileset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, decl := range parsed.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Name == nil {
					continue
				}
				declared++
				if why, bad := centre[d.Name.Name]; bad {
					t.Errorf("%s declares func %s, which the centre owns: %s", name, d.Name.Name, why)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					var ident *ast.Ident
					switch s := spec.(type) {
					case *ast.TypeSpec:
						ident = s.Name
					case *ast.ValueSpec:
						if len(s.Names) == 0 {
							continue
						}
						ident = s.Names[0]
					}
					if ident == nil {
						continue
					}
					declared++
					if why, bad := centre[ident.Name]; bad {
						t.Errorf("%s declares %s, which the centre owns: %s", name, ident.Name, why)
					}
				}
			}
		}
	}
	if declared == 0 {
		t.Fatal("this package declares nothing: the guard would pass vacuously")
	}
}
