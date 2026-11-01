package pi

// This file guards the shape of the seam the bridge is allowed to ask an agent harness
// through. It was written for task 3.4/3.5 of the layered-module-architecture change,
// which asks for the fat harness seam to go away; a seam that keeps members nothing ever
// asks for is the fatness surviving under a new name, so the shape gets measured instead
// of asserted in prose.
//
// The rule the test enforces is narrow on purpose: a member may sit in Harness only if the
// bridge actually calls it through a value of the seam type. A call on the concrete *Manager
// is not such a call — that is the centre talking to itself, and it says nothing about what
// a harness owes a bridge.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// seamMembers reads the Harness interface out of this package's own source rather than
// restating it, so the test can never drift from what is declared.
func seamMembers(t *testing.T) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "manager.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse manager.go: %v", err)
	}
	var members []string
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != "Harness" {
				continue
			}
			it, ok := ts.Type.(*ast.InterfaceType)
			if !ok {
				t.Fatalf("Harness is not an interface in manager.go")
			}
			for _, m := range it.Methods.List {
				for _, n := range m.Names {
					members = append(members, n.Name)
				}
			}
		}
	}
	if len(members) == 0 {
		t.Fatalf("no Harness members found in manager.go")
	}
	sort.Strings(members)
	return members
}

// bridgeHarnessReceivers finds, in the bridge package, the names that hold a value of the
// seam type: struct fields declared as pi.Harness, parameters and variables declared as
// pi.Harness, and variables assigned from one of those. It deliberately does not include
// the concrete *Manager the bridge constructs at startup: the seam is what a harness owes a
// bridge, not what the centre owes itself.
func bridgeHarnessReceivers(t *testing.T) map[string]bool {
	t.Helper()
	dir := filepath.Join("..", "bot")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	names := map[string]bool{}
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Field: // struct fields and parameters share this node
				for _, id := range x.Names {
					if isHarnessType(x.Type) {
						names[id.Name] = true
					}
				}
			case *ast.DeclStmt:
				gd, ok := x.Decl.(*ast.GenDecl)
				if !ok {
					return true
				}
				for _, spec := range gd.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					if vs.Type != nil && isHarnessType(vs.Type) {
						for _, id := range vs.Names {
							names[id.Name] = true
						}
					}
				}
			case *ast.AssignStmt:
				// x := b.pi and h := someHarness carry the seam type without naming it.
				if len(x.Rhs) != 1 || !harnessExpression(x.Rhs[0]) {
					return true
				}
				for _, lhs := range x.Lhs {
					if id, ok := lhs.(*ast.Ident); ok && id.Name != "_" {
						names[id.Name] = true
					}
				}
			}
			return true
		})
	}
	if len(names) == 0 {
		t.Fatalf("the bridge holds no value of the seam type; the seam is not in use at all")
	}
	return names
}

func isHarnessType(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return pkg.Name == "pi" && sel.Sel.Name == "Harness"
}

func harnessExpression(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return sel.Sel.Name == "pi" || sel.Sel.Name == "Harness"
}

// TestHarnessSeamHasNoMemberTheBridgeNeverAsksFor fails while Harness declares a method the
// bridge does not call through the seam, and passes once the seam is exactly what its caller
// asks for. A future leg may legitimately add a member before its call site lands; such a
// case has to be written down here with its reason, not waved away by loosening the check.
func TestHarnessSeamHasNoMemberTheBridgeNeverAsksFor(t *testing.T) {
	members := seamMembers(t)
	receivers := bridgeHarnessReceivers(t)

	dir := filepath.Join("..", "bot")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	called := map[string]int{}
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			recv := exprText(sel.X)
			if !receivers[recv] && !endsWithHarnessField(recv) {
				return true
			}
			called[sel.Sel.Name]++
			return true
		})
	}

	var dead []string
	for _, m := range members {
		if called[m] == 0 {
			dead = append(dead, m)
		}
	}
	if len(dead) > 0 {
		t.Fatalf("Harness declares %d of its %d members that the bridge never asks for through the seam: %s\n"+
			"a member with no call site through the seam is the fat harness seam surviving under its old name",
			len(dead), len(members), strings.Join(dead, ", "))
	}
}

// endsWithHarnessField catches a receiver like b.pi where the seam-typed field is reached
// through a struct value rather than named directly.
func endsWithHarnessField(recv string) bool {
	return strings.HasSuffix(recv, ".pi")
}

// exprText renders a selector chain the way it is written in source, so "b.pi" is one
// receiver rather than two names that happen to match.
func exprText(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprText(x.X) + "." + x.Sel.Name
	}
	return ""
}
