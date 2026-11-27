package telegram

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"
	"testing"
)

// Row 1.1 of the-bridge-asks-the-centre-where-it-asks-the-orchestration: the seam consumption the architecture
// document used to print as a paragraph (272 sites across 68 names, a figure no test computed) becomes a number
// this repository computes on every run of its ordinary test command.
//
// The instrument reads this package's own production source. First it asks the bridge's constructor which
// capability fields are wired from the orchestration it is handed, which from the centre's side of the seam, and
// which from the root's own hands (the transport, the settings store, the durable run record - the things
// layer-boundaries requirement 22 says the root hands down, which are not this debt). Then it counts every ask
// this package makes through each of those fields.
//
// The ceiling below is the debt, written down so it can only fall: a row that moves a family of asks onto the
// seam lowers it, and a run that leaves a family where it was cannot claim the move. The floor is the other side -
// the seam's own asks may not be quietly abandoned to keep the ceiling.
// familyCeilings is the debt, family by family: how many asks of that family may still reach the centre
// through the orchestration. Measured 2026-11-27 by this test over internal/ui/telegram, 77 asks across 13
// families reached it while 2 travelled on the seam. Row 1.2 of the-bridge-asks-the-centre-where-it-asks-the-orchestration
// set the status-line and verbosity families to zero; the rest stand at what they were measured at, and a row
// that moves a family lowers its entry to zero while a run that leaves a family where it was cannot claim the
// move. The total is printed every run beside the count for each family.
var familyCeilings = map[string]int{
	// Row 1.2: the status line (17 asks) and the stream verbosity (2 asks) are asked through the seam.
	"statusline": 0,
	"verbosity":  0,
	// Still the orchestration's, family by family.
	// Row 1.6 asks for the delivery cadence (3 asks), and row 1.5 for the catalogue reads (3 asks), but
	// neither has been asked through the seam yet: the ceilings below stand at what was measured, and
	// the guard fails naming a family whose ceiling was lowered before the move was made.
	// Row 1.6 asks for the delivery cadence (3 asks), the restart notice (2), the project list (2) and the
	// usage figures (2).
	"cadence": 0,
	// Row 1.5 asks for all four of these families - the binding of a conversation to a session, the
	// records the agent's store holds, and the name the reader gives the live one - so their ceilings are
	// written down at zero before the move, and the guard fails naming each one until it is made.
	"catalog":     0,
	"catalogRead": 0,
	// Row 1.3 asks for these two families, so their ceiling is written down before the move: the guard
	// fails naming them until the offered commands and the change the chat stands on are asked through the seam.
	"commands": 0,
	"naming":   0,
	"notices":  0,
	"projects": 0,
	// Row 1.4 asks for the run-control family: what a reader said, a stop, a compression, the run's state,
	// what became of the reader's last message, and the letting-go of every run at shutdown.
	"prompts":  0,
	"sessions": 0,
	"usage":    0,
	"work":     0,
}

// The seam's asks this bridge actually makes today. A row that moves a family onto the seam raises it.
// Measured 2026-11-27 after rows 1.2 to 1.6: 65 asks travel on the seam - the status line and verbosity (7),
// the command answer and the change the chat stands on (6), the run-control family (16), the cadence, the session
// figures, the restart notice and the project reads (16), and the session binding, catalogue and naming (20).
// Every family this change named now travels there: the instrument counts 0 asks reaching the centre through the
// orchestration. A row that moves a family
// raises it; an ask taken back off the seam fails here.
const seamAskFloor = 65

func TestSeamConsumptionIsMeasured(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("the bridge's own directory cannot be read: %v", err)
	}
	files := make([]string, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		files = append(files, name)
	}
	if len(files) == 0 {
		t.Fatalf("no production file of this package was read")
	}

	fset := token.NewFileSet()
	parsed := make([]*ast.File, 0, len(files))
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("%s cannot be read: %v", name, err)
		}
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			t.Fatalf("%s does not parse: %v", name, err)
		}
		parsed = append(parsed, f)
	}

	// Where each field of the bridge comes from, read out of the constructor that wires it.
	localInterfaces := declaredInterfaces(parsed)
	wired := wireTable(parsed, localInterfaces)
	if len(wired) == 0 {
		t.Fatalf("no capability field of the bridge was traced to a constructor argument")
	}

	byField := map[string]int{}
	byName := map[string]int{}
	total := 0
	seamAsks := 0
	for _, f := range parsed {
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			inner, ok := sel.X.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			recv, ok := inner.X.(*ast.Ident)
			if !ok || recv.Name != "b" {
				return true
			}
			field := inner.Sel.Name
			method := sel.Sel.Name
			source, known := wired[field]
			if !known {
				source = "the bridge's own"
			}
			if source == "the seam" {
				seamAsks++
				return true
			}
			if source != "the orchestration" {
				return true
			}
			total++
			byField[field]++
			byName[field+"."+method]++
			return true
		})
	}

	fields := make([]string, 0, len(byField))
	for field := range byField {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	lines := make([]string, 0, len(fields))
	for _, field := range fields {
		lines = append(lines, fmt.Sprintf("  %s: %d", field, byField[field]))
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)

	t.Logf("seam consumption in internal/ui/telegram: %d asks reach the centre through the seam, %d asks reach it", seamAsks, total)
	t.Logf("  through the orchestration, by field:")
	for _, line := range lines {
		t.Log(line)
	}
	t.Logf("  %d distinct asks through the orchestration, by name", len(names))

	var overfamily []string
	ceiling := 0
	for field, cap := range familyCeilings {
		ceiling += cap
		if got := byField[field]; got > cap {
			overfamily = append(overfamily, fmt.Sprintf("%s: %d asks over its ceiling %d", field, got, cap))
		}
	}
	for field, got := range byField {
		if _, recorded := familyCeilings[field]; !recorded {
			overfamily = append(overfamily, fmt.Sprintf("%s: %d asks through a family this test has no ceiling for", field, got))
		}
	}
	if total > ceiling {
		overfamily = append(overfamily, fmt.Sprintf("%d asks in total over the ceiling %d recorded for this tree", total, ceiling))
	}
	if len(overfamily) > 0 {
		sort.Strings(overfamily)
		t.Fatalf("the bridge still reaches the centre through the orchestration where a ceiling says it does not: %s; a family moved onto the seam lowers its ceiling, and a family left where it was is not moved", strings.Join(overfamily, "; "))
	}
	if seamAsks < seamAskFloor {
		t.Fatalf("only %d asks reach the centre through the seam, under the floor %d: an ask taken off the seam is not a saving", seamAsks, seamAskFloor)
	}
}

// wireTable reads the bridge's constructor and says, for every capability field it wires, which of the hands the
// root gives it came from. An argument typed as the orchestration is the debt this change is about; an argument
// typed as the centre's side of the seam is where the ask belongs; the transport, the settings store and the run
// record are what layer-boundaries requirement 22 says the root hands down.
func wireTable(files []*ast.File, interfaces map[string][]string) map[string]string {
	out := map[string]string{}
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name == nil || fn.Name.Name != "New" || fn.Body == nil {
				continue
			}
			from := map[string]string{}
			if fn.Type != nil && fn.Type.Params != nil {
				for _, param := range fn.Type.Params.List {
					side := sideOfConstructorType(typeName(param.Type), interfaces, nil)
					for _, name := range param.Names {
						from[name.Name] = side
					}
				}
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if lit, ok := n.(*ast.CompositeLit); ok {
					for _, elt := range lit.Elts {
						kv, ok := elt.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						key, ok := kv.Key.(*ast.Ident)
						if !ok {
							continue
						}
						value, ok := kv.Value.(*ast.Ident)
						if !ok {
							continue
						}
						if side, known := from[value.Name]; known {
							out[key.Name] = side
						}
					}
				}
				if as, ok := n.(*ast.AssignStmt); ok {
					if len(as.Lhs) != 1 || len(as.Rhs) != 1 {
						return true
					}
					lhs, ok := as.Lhs[0].(*ast.SelectorExpr)
					if !ok {
						return true
					}
					recv, ok := lhs.X.(*ast.Ident)
					if !ok || recv.Name != "b" {
						return true
					}
					value, ok := as.Rhs[0].(*ast.Ident)
					if !ok {
						return true
					}
					if side, known := from[value.Name]; known {
						out[lhs.Sel.Name] = side
					}
				}
				return true
			})
		}
	}
	return out
}

// declaredInterfaces collects the interfaces this package declares itself, with the names they embed. The
// bridge's constructor takes the whole centre side as one of these - ui.Host plus the halves seam_doors.go
// declares - and an argument named that way is the seam, so the instrument follows the declaration to what it
// embeds rather than trusting the name.
func declaredInterfaces(files []*ast.File) map[string][]string {
	out := map[string][]string{}
	for _, f := range files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				iface, ok := ts.Type.(*ast.InterfaceType)
				if !ok {
					continue
				}
				var embedded []string
				for _, field := range iface.Methods.List {
					if len(field.Names) > 0 {
						continue
					}
					embedded = append(embedded, typeName(field.Type))
				}
				out[ts.Name.Name] = embedded
			}
		}
	}
	return out
}

// sideOfConstructorType says which hand of the root an argument of this type is. A locally declared interface is
// resolved through what it embeds, so a seam side named by the bridge still reads as the seam.
func sideOfConstructorType(typeWord string, interfaces map[string][]string, seen map[string]bool) string {
	switch {
	case strings.Contains(typeWord, "manager.Manager"):
		return "the orchestration"
	case strings.Contains(typeWord, "ui.Host"), strings.Contains(typeWord, "manager.Centre"):
		return "the seam"
	case strings.Contains(typeWord, "telegram.Transport"):
		return "the transport the root raised"
	case strings.Contains(typeWord, "RunLedgerStore"):
		return "the run record the root raised"
	}
	if embedded, declared := interfaces[typeWord]; declared {
		if seen == nil {
			seen = map[string]bool{}
		}
		if seen[typeWord] {
			return "something else"
		}
		seen[typeWord] = true
		for _, name := range embedded {
			if side := sideOfConstructorType(name, interfaces, seen); side != "something else" {
				return side
			}
		}
	}
	return "something else"
}

func typeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.SelectorExpr:
		return typeName(t.X) + "." + t.Sel.Name
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return typeName(t.X)
	}
	return ""
}
