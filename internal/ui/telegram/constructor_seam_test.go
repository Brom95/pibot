package telegram

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/manager"
)

// constructor_seam_test.go guards row 1.7 of
// openspec/changes/the-bridge-asks-the-centre-where-it-asks-the-orchestration: the bridge is handed the transport,
// the settings store, the run record and the centre's side of the seam - and no piece of the orchestration. The
// orchestration is what the centre stands over; a bridge holding it can reach past the seam without saying so,
// and every ask this change moved onto the seam was made possible by a field the bridge no longer needs.

// handedToBridge names every argument the bridge's own constructor may be given, by the type it arrives as. The
// run record is named as its own type because it is the durable document the root raises, not a door onto the
// orchestration.
var handedToBridge = map[string]string{
	"context.Context":         "the context the update loop is cancelled with",
	"*Settings":               "the settings in this side's own shape",
	"telegram.Transport":      "the transport its words travel on",
	"SettingsStore":           "the store that writes back the one setting it learns from the traffic",
	"*manager.RunLedgerStore": "the durable run record",
	"centreSide":              "the centre's side of the seam",
}

func TestTheBridgeIsHandedNoPieceOfTheOrchestration(t *testing.T) {
	for _, file := range []string{"bot.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("%s cannot be read: %v", file, err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, src, parser.ParseComments)
		if err != nil {
			t.Fatalf("%s does not parse: %v", file, err)
		}
		found := 0
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			// A method named Run is the bridge serving its loop, not the constructor this row is about.
			if !ok || fn.Recv != nil || fn.Name == nil || fn.Type == nil || fn.Type.Params == nil {
				continue
			}
			if fn.Name.Name != "New" && fn.Name.Name != "Run" {
				continue
			}
			found++
			seenSeam := false
			for _, field := range fn.Type.Params.List {
				name := typeText(field.Type)
				if name == "centreSide" {
					seenSeam = true
				}
				if _, allowed := handedToBridge[name]; !allowed {
					t.Errorf("%s takes %s, which is not the transport, the settings store, the run record or the centre's side of the seam", fn.Name.Name, name)
				}
			}
			if !seenSeam {
				t.Errorf("%s takes no centre's side of the seam: the asks this change moved have nowhere to travel", fn.Name.Name)
			}
		}
		if found == 0 {
			t.Errorf("no constructor of this bridge was found in %s", file)
		}
	}
}

// TestABridgeWiredWithoutTheSeamRefusesToStart is the daemon half of the row: a bridge assembled without the
// centre's side of the seam has to refuse in the words an operator reads, not start and answer nothing when a
// reader asks for his status line.
func TestABridgeWiredWithoutTheSeamRefusesToStart(t *testing.T) {
	_, err := New(&Settings{}, nil, nil, nil, nil)
	if err == nil {
		t.Fatalf("a bridge was built with nothing handed to it")
	}
	if !strings.Contains(err.Error(), "transport") {
		t.Errorf("the refusal did not name the missing transport: %v", err)
	}
}

// TestABridgeWiredWithoutTheCentreNamesTheSeamItWasNotGiven goes past the first refusal: with a transport and a
// run record present, the missing centre has to be what the daemon says is missing.
func TestABridgeWiredWithoutTheCentreNamesTheSeamItWasNotGiven(t *testing.T) {
	_, err := New(&Settings{}, &fakeTransport{}, nil, manager.NewRunLedgerStore(""), nil)
	if err == nil {
		t.Fatalf("a bridge was built with no centre's side of the seam")
	}
	if !strings.Contains(err.Error(), "centre") {
		t.Errorf("the refusal did not name the centre it was not given: %v", err)
	}
}

func typeText(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		if pkg, ok := t.X.(*ast.Ident); ok {
			return pkg.Name + "." + t.Sel.Name
		}
	case *ast.StarExpr:
		return "*" + typeText(t.X)
	}
	return ""
}
