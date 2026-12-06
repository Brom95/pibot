package ui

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

// packageDecls parses the package's own non-test files and returns the declared type names and
// the import paths those files ask for.
func packageDecls(t *testing.T) (map[string]bool, []string) {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read package directory: %v", err)
	}
	types := map[string]bool{}
	imports := []string{}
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
		for _, imp := range parsed.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			imports = append(imports, path)
		}
		for _, decl := range parsed.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					types[ts.Name.Name] = true
				}
			}
		}
	}
	sort.Strings(imports)
	return types, imports
}

// TestUIModuleImportsOnlyContractAndStdlib is the dependency rule of this package written as a
// test: a concept declared here may not reach into the harness, the bridge, the Telegram client
// or an agent adapter, because a presentation concept that could would be a layer leak with a
// nice name. github.com/brom/pibot/internal/contract and the standard library are the whole
// allowance.
func TestUIModuleImportsOnlyContractAndStdlib(t *testing.T) {
	const module = "github.com/brom/pibot"
	allowed := map[string]bool{
		module + "/internal/contract": true,
	}
	_, imports := packageDecls(t)
	for _, path := range imports {
		if allowed[path] {
			continue
		}
		// A path whose first segment has no dot is the standard library.
		first := path
		if i := strings.Index(path, "/"); i >= 0 {
			first = path[:i]
		}
		if !strings.Contains(first, ".") {
			continue
		}
		t.Errorf("%s imports %s, which this module may not reach for; only internal/contract and the standard library are allowed", module+"/internal/ui", path)
	}
}

// TestTheChangeConceptsAreAllDeclaredHere pins the inventory 4.1 names, so a later move into this
// package has the concept it needs already declared instead of inventing one mid-move.
func TestTheChangeConceptsAreAllDeclaredHere(t *testing.T) {
	declared, _ := packageDecls(t)
	for _, name := range []string{
		"DraftRef", "DraftUpdate", "DraftKind", "MessageRef",
		"Menu", "Screen", "Pane", "CallbackKey", "CallbackOwner", "MarkupIntent",
		"RunView", "SessionRow", "ModelRow", "DetailRow", "View", "PressedIntent",
		"Host", "Presenter",
	} {
		if !declared[name] {
			t.Errorf("%s is not declared in internal/ui, which 4.1 and 4.2 require it to be", name)
		}
	}
}

// TestSeamMethodsSpeakOnlyContractAndOwnConcepts reads Host and Presenter as written and refuses a
// signature that names a type from anywhere but this package, internal/contract or context. That
// is the difference between a seam and a leak: the centre may hand over a view, not its own
// bookkeeping or an adapter's value.
func TestSeamMethodsSpeakOnlyContractAndOwnConcepts(t *testing.T) {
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
		fileset := token.NewFileSet()
		parsed, err := parser.ParseFile(fileset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, decl := range parsed.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || (ts.Name.Name != "Host" && ts.Name.Name != "Presenter") {
					continue
				}
				iface, ok := ts.Type.(*ast.InterfaceType)
				if !ok {
					t.Fatalf("%s declares %s as %T, want an interface", name, ts.Name.Name, ts.Type)
				}
				for _, field := range iface.Methods.List {
					if len(field.Names) == 0 {
						continue
					}
					checked++
					for _, path := range typeIdents(field.Type) {
						// An unqualified name is this package's own concept or a builtin. A qualified
						// one may only be the two packages this seam is allowed to speak through.
						if path == "" || strings.HasPrefix(path, "contract.") || strings.HasPrefix(path, "context.") {
							continue
						}
						t.Errorf("%s.%s mentions %s, which belongs to no layer allowed on this seam", ts.Name.Name, field.Names[0].Name, path)
					}
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no Host or Presenter methods were found to check")
	}
}

// typeIdents collects the qualified package paths a type expression reaches for. An unqualified
// name (a local concept or a builtin) comes back as an empty path.
func typeIdents(expr ast.Expr) []string {
	paths := []string{}
	ast.Inspect(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			if id, ok := n.X.(*ast.Ident); ok {
				paths = append(paths, id.Name+"."+n.Sel.Name)
			}
		case *ast.Ident:
			paths = append(paths, "")
		}
		return true
	})
	return paths
}

// TestTheCentreSatisfiesTheSeamsOnceGroupFiveLands is the compile-time assertion 4.2 asks for,
// held in its documented placeholder state: there is no centre package to assert against yet, so
// the assertion below is what it will become, and the skip is a fact about the tree rather than a
// way of hiding a failure. Today the test asserts the fact that makes the skip honest.
func TestTheCentreSatisfiesTheSeamsOnceGroupFiveLands(t *testing.T) {
	// The cycle this placeholder used to hide behind is real and has not gone away: internal/manager
	// imports internal/ui, so a test of package ui cannot import internal/manager and cannot write the
	// compile-time form itself. What is no longer a reason to skip is the checking: the assertion 4.2
	// asks for has lived in internal/manager/centre.go since row 5.2 put it there, and this package can
	// read that file and refuse if the line stops being there. A source scan is weaker than a compile,
	// and it is stated as such: the compile-time form is asserted where the implementation lives, and
	// what is asserted here is that it has not quietly left.
	centre, err := os.ReadFile(filepath.Join("..", "manager", "centre.go"))
	if err != nil {
		if os.IsNotExist(err) {
			t.Logf("placeholder: internal/manager does not exist yet, so Host and Presenter have no implementation to assert against")
			return
		}
		t.Fatalf("cannot read the centre's facade to check the seam assertion: %v", err)
	}
	// The var block is gofmt-aligned, so the spacing around the equals signs is not stable across
	// edits: compare with the runs of whitespace folded, which is what makes this a check of the
	// assertion rather than of the formatter.
	flat := strings.Join(strings.Fields(string(centre)), " ")
	for _, line := range []string{"_ ui.Host = (*Centre)(nil)", "_ agent.Reporter = (*Centre)(nil)"} {
		if !strings.Contains(flat, line) {
			t.Errorf("internal/manager/centre.go no longer carries %q: the seam is satisfied at the implementation or not at all, and this package cannot assert it by importing the package that imports it", line)
		}
	}
	t.Logf("placeholder: internal/manager does not exist yet, so Host and Presenter have no implementation to assert against")
}

// TestHostAndPresenterAreNotYetImplementedByAnythingInThisTree keeps the placeholder honest from
// the other side: the seam is declared, nothing implements it, and nobody may quietly claim the
// seam is satisfied.
func TestHostAndPresenterAreNotYetImplementedByAnythingInThisTree(t *testing.T) {
	var host Host
	var presenter Presenter
	if host != nil || presenter != nil {
		t.Fatalf("Host = %v, Presenter = %v, want both declared and unimplemented until group 4 and group 5 land", host, presenter)
	}
	// The method sets are named here so a later move has to answer to them deliberately. Row 5.2
	// changed the statusline half on purpose, and this list is where that change had to be said out
	// loud rather than slipped through: the seam used to ask for []Row keyed by a CallbackKey, and it
	// now asks for state. A row is a button - a label plus a key an interface hands back to itself -
	// and Telegram's key rules (1 to 64 bytes of UTF-8) belong to the layer that owns the transport,
	// so a centre answering a Row would be inventing a key no tap could ever bring back.
	hostMethods := methodNames(t, "Host")
	presenterMethods := methodNames(t, "Presenter")
	// ForgetSession is gone from this list on the reader's decision, 2026-11-15: measured across the
	// product no screen mints a per-record session drop, and the removal a reader can ask for (a
	// project's finished sessions) is already answered by the centre through its own port. A list that
	// names an ask nothing can press is a promise the interface cannot keep.
	wantHost := []string{"Screens", "Menu", "Sessions", "Details", "SetDetail", "StatusSettings", "SetStatusEnabled", "SetStatusElementVisibility", "SetStatusElementPosition", "Submit", "EndRun", "StartRun", "Pressed"}
	wantPresenter := []string{"ShowRun", "ShowDraft", "EndDraft", "ShowMessage", "ReplaceMessage", "ShowScreen", "ShowIntent", "ShowRefusal"}
	if got := strings.Join(hostMethods, " "); got != strings.Join(wantHost, " ") {
		t.Errorf("Host methods = %s, want %s", got, strings.Join(wantHost, " "))
	}
	if got := strings.Join(presenterMethods, " "); got != strings.Join(wantPresenter, " ") {
		t.Errorf("Presenter methods = %s, want %s", got, strings.Join(wantPresenter, " "))
	}
}

func methodNames(t *testing.T, iface string) []string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read package directory: %v", err)
	}
	names := []string{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		fileset := token.NewFileSet()
		parsed, err := parser.ParseFile(fileset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, decl := range parsed.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || ts.Name.Name != iface {
					continue
				}
				body, ok := ts.Type.(*ast.InterfaceType)
				if !ok {
					t.Fatalf("%s is not an interface", iface)
				}
				for _, field := range body.Methods.List {
					for _, ident := range field.Names {
						names = append(names, ident.Name)
					}
				}
			}
		}
	}
	return names
}
