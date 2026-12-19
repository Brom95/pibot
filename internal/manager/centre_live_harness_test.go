package manager

import (
	"fmt"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// TestTheCentreRaisesNoHarnessOfItsOwn is the red-first guard row 14.5 of
// layered-module-architecture asks for, and it is the row's own gate.
//
// The rule it holds the centre to is Decision 16 of design.md, the Master's word of 2026-11-11:
// «the manager answers for control, and the adapter for raising one concrete harness». The manager
// controls; the adapter launches one specific harness. So the package that holds the control may
// ask for what a harness can do in the generalized agent's words, and may not hold a harness, name
// one, or read the event map one speaks.
//
// Today it does all three. `Session.Client` is a value of the concrete agent side's own type, the
// centre raises it (`startClient`, whose default is the adapter's own spawn), releases it, subscribes
// to its events, and reads `AgentEvent.Raw`, a `map[string]any` carrying that agent's own field names,
// into its run machinery — 46 sites naming the adapter across four production files, measured
// 2026-11-11 with the comments stripped, because a comment naming `agentpi.` inflates a raw grep.
//
// The three assertions below are the three shapes that entanglement takes, and they are written as
// the properties they are, not as a list of names to keep away from: an import edge, a concrete value
// reachable from the centre's own types, and an implementation's event payload on the centre's bus.

const concreteAgentSide = "github.com/brom/pibot/internal/agent/pi"

// While the row is open the guard says so by counting, rather than by failing: it names how many
// production files of this package still import the concrete agent side, which is the measurement the row
// moves, and it turns into a real assertion the moment the last of them stops. The self-check below keeps
// running either way, because a guard that skips itself without proving its own reader is a test that went
// green on nothing.
//
// Since row 16.1 landed, the three assertions no longer share one state, so each carries its own:
//   - the import edge: one production file of this package still imports the concrete agent side, and it
//     is the alias file itself (protocol_bindings.go), so that skip names the one file and the row;
//   - the concrete values held by the centre's own types: closed on 2026-11-15 by rows 16.2 and 16.5 -
//     the launcher took the live agent and waiting_bounds.go made the bounds the centre's own - so that
//     one asserts, with no skip;
//   - the raw event payload on the centre's bus is closed by row 16.1, and asserts with no skip.
func TestTheCentreRaisesNoHarnessOfItsOwn(t *testing.T) {
	t.Run("the centre's own package does not import the concrete agent side", func(t *testing.T) {
		still := productionImportsOfThisPackage(t)
		if len(still) > 0 {
			names := make([]string, 0, len(still))
			for _, site := range still {
				names = append(names, site.file)
			}
			t.Skipf("rows 16.1 to 16.5 of layered-module-architecture are the ones that move this: %d production file(s) of this package still import the concrete agent side (%v); this guard is that row's gate", len(still), names)
		}
		for _, site := range still {
			t.Errorf("%s imports the concrete agent side: the centre reaches an implementation instead of asking the generalized agent (%s)",
				site.file, site.reason)
		}
	})

	// Row 5.1 of run-ending-policy-belongs-to-the-extension. The entry that states how a run ended is
	// written by the extension in the agent session and read by the adapter, and decision 7 stops it there:
	// the custom type, the entry_appended event and the slots of the entry are the adapter's vocabulary. What
	// the centre asks is a question in the generalized words - agent.SessionRecords.EndingStatement - and what
	// it gets back is this project's concept (agent.RunEndingStatement). This reading counts the production
	// files of this package that name the entry shape itself, and it is written as a count, so the row shows
	// the number it moved instead of asserting a number it never measured.
	t.Run("the centre names no entry shape of the agent-side statement", func(t *testing.T) {
		sites := entryShapeSites(t, ".")
		t.Logf("run-ending entry shape: %d site(s) naming it in the production files of this package; row 5.1 prints this count before and after", len(sites))
		for _, s := range sites {
			t.Errorf("%s:%d names the entry shape %q: the centre would be reading one implementation's words about how a run ended, where it was asked to put the question to the agent side and take back this project's concept", s.file, s.line, s.needle)
		}
		// A reader that reports zero everywhere and cannot report a planted site reads nothing. The probe is
		// the same shape the import guard uses for the same reason (row 16.5 of layered-module-architecture).
		dir := t.TempDir()
		probe := filepath.Join(dir, "centre_reaches_the_entry.go")
		source := "package manager\n\n" +
			"import pi \"github.com/brom/pibot/internal/agent/pi\"\n\n" +
			"var probeType = pi.RunEndingEntryType\n" +
			"var probeEvent = \"entry_appended\"\n" +
			"var probeSlot = \"answerRunes\"\n"
		if err := os.WriteFile(probe, []byte(source), 0o600); err != nil {
			t.Fatalf("the probe file cannot be written: %v", err)
		}
		found := entryShapeSites(t, dir)
		if len(found) == 0 {
			t.Fatalf("the entry-shape reader reported nothing for a file written to have it: the zero above means nothing")
		}
		t.Logf("run-ending entry shape: the same reader reports %d site(s) in a file written to have it (first: %q at line %d)", len(found), found[0].needle, found[0].line)
	})

	t.Run("the centre holds no harness of a specific agent", func(t *testing.T) {
		// Row 16.2 turned this from a counted skip into an assertion: the centre holds no value of the
		// concrete agent side, because the launcher raises, releases and revives the live agent of each
		// conversation and the centre addresses it by conversation. A centre that holds a process owns a
		// live agent twice, which is the shape Decision 16 refuses.
		// Row 16.2 turned this from a counted skip into an assertion about what a live agent is: the process,
		// the client standing on it, the reading of one run. The launcher owns those (Decision 16), and a
		// centre that holds one owns a live agent twice. What the centre still names from the concrete side -
		// the waiting bounds - is not a live agent: rows 16.5 and 16.6 move those, and the guard goes on
		// counting them with the row that owes them named.
		held := valuesHeldBy(Session{}, Manager{})
		var harness, others []string
		for _, value := range held {
			where := value.via + ": " + value.path
			if namesHarnessValue(value.path) {
				harness = append(harness, where)
				continue
			}
			others = append(others, where)
		}
		if len(harness) > 0 {
			t.Fatalf("the centre holds %d live-agent value(s) (%v): row 16.2 gave those to the launcher, and a centre that raises a process of its own owns one live agent twice", len(harness), harness)
		}
		if len(others) > 0 {
			t.Skipf("rows 16.5 and 16.6 of layered-module-architecture are the ones that move these: the centre still names %d value(s) of the concrete agent side that are not a live agent (%v)", len(others), others)
		}
	})

	t.Run("the centre's agent bus carries no raw payload of one implementation", func(t *testing.T) {
		// Row 16.1 of layered-module-architecture closed this one on 2026-11-11, so it asserts: an agent
		// event carries what the reading of one agent said, in the generalized agent's words, and nothing
		// else. A centre that switched on the agent's own field names would be reading an implementation's
		// vocabulary through the port built to keep that vocabulary out.
		for _, held := range valuesHeldBy(AgentEvent{}) {
			if held.path == concreteAgentSide {
				t.Errorf("%s is carried on the centre's agent bus and belongs to the concrete agent side (%s)", held.path, held.via)
			}
		}
		if raw := rawEventPayloads(AgentEvent{}); len(raw) > 0 {
			for _, via := range raw {
				t.Errorf("AgentEvent carries a raw event map (%s): the centre reads an implementation's own field names, which row 16.1 said it stopped doing", via)
			}
		}
	})
}

// entryShapeSite is one production file naming one shape of the entry the agent side writes about its own
// run: the custom type, the protocol event pi emits for an appended entry, the adapter constant that names
// that type, or a slot of the entry's data. The line number travels with it, because a count nobody can open
// is a count nobody can act on.
type entryShapeSite struct {
	file   string
	line   int
	needle string
}

// entryShapeNames are the shapes the adapter owns about the run-ending entry. The generalized concepts the
// centre is allowed to name (agent.SessionRecords.EndingStatement, agent.RunEndingStatement) are deliberately
// absent: those are this project's words, and decision 7 of design.md keeps the entry's shape on the other
// side of that seam.
var entryShapeNames = map[string]bool{
	"pibot:run-ending":   true,
	"entry_appended":     true,
	"RunEndingEntryType": true,
	"wroteAnswer":        true,
	"answerRunes":        true,
	"restartAsked":       true,
	"customType":         true,
}

// entryShapeSites reads every non-test source of a directory for those shapes and reports each site with the
// line it stands on. Comments are skipped by construction: the file is parsed into a syntax tree and only
// identifiers and string literals are looked at, so a comment that mentions the entry shape does not count as
// the centre reaching for it - the same reason the import count of this guard strips comments.
func entryShapeSites(t *testing.T, dir string) []entryShapeSite {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read %s: %v", dir, err)
	}
	fset := token.NewFileSet()
	var out []entryShapeSite
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("cannot parse %s: %v", name, err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.Ident:
				if entryShapeNames[v.Name] {
					out = append(out, entryShapeSite{file: name, line: fset.Position(v.Pos()).Line, needle: v.Name})
				}
			case *ast.BasicLit:
				if v.Kind == token.STRING {
					unquoted, err := strconv.Unquote(v.Value)
					if err == nil && entryShapeNames[unquoted] {
						out = append(out, entryShapeSite{file: name, line: fset.Position(v.Pos()).Line, needle: unquoted})
					}
				}
			}
			return true
		})
	}
	return out
}

// importedSite is one production file of this package that imports the concrete agent side, with the
// name the file binds it under — the alias is what makes `agentpi.` in a grep a count of the import
// rather than a count of the calls.
type importedSite struct {
	file   string
	reason string
}

// productionImportsOfThisPackage reads this package's own non-test sources for the import edge, the
// same way the module guard does: a test of this package may build the adapter, and that is not debt.
func productionImportsOfThisPackage(t *testing.T) []importedSite {
	return productionImportsFrom(t, ".")
}

// productionImportsFrom reads the same edges out of any directory, which is what lets the probe below
// prove the reader has teeth against a file written to have the edge, now that this package's own
// production files no longer declare one (row 16.5 of layered-module-architecture, 2026-11-15).
func productionImportsFrom(t *testing.T, dir string) []importedSite {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read %s: %v", dir, err)
	}
	var out []importedSite
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("cannot parse %s: %v", name, err)
		}
		for _, imp := range file.Imports {
			path, err := parseImportPath(imp.Path.Value)
			if err != nil {
				t.Fatalf("cannot read the import in %s: %v", name, err)
			}
			if path != concreteAgentSide {
				continue
			}
			bound := "the adapter"
			if imp.Name != nil {
				bound = imp.Name.Name
			}
			out = append(out, importedSite{
				file:   name,
				reason: fmt.Sprintf("imported as %q", bound),
			})
		}
	}
	return out
}

func parseImportPath(quoted string) (string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "import.go", "package p\nimport "+quoted+"\n", parser.ImportsOnly)
	if err != nil {
		return "", err
	}
	if len(file.Imports) != 1 {
		return "", fmt.Errorf("expected one import in %q", quoted)
	}
	return strings.Trim(file.Imports[0].Path.Value, `"`), nil
}

// heldValue is one type belonging to the concrete agent side, with the path of field names the centre
// reaches it through — because "the centre holds no concrete value" is a claim about reachability, and
// a report that cannot say where the value sits cannot be acted on.
type heldValue struct {
	path string
	via  string
}

// valuesHeldBy walks the fields of the centre's own types, one hop through pointers, slices, maps,
// channels and function signatures, and reports every type it reaches that the concrete agent side
// declares. The walk is deliberately shallow about cycles: a struct that reaches itself by a pointer
// is the centre holding itself, which is not this assertion's business.
func valuesHeldBy(vals ...any) []heldValue {
	var out []heldValue
	for _, v := range vals {
		out = append(out, walkHeld(reflect.TypeOf(v), nil, map[reflect.Type]bool{})...)
	}
	return out
}

// walkHeld visits each type once. The centre's types reach each other — Session points at Manager and
// Manager's pools hold Sessions — so a walk keyed by the trail of field names instead of by the type
// walks the same ring forever: the first version of this helper grew its trail on every lap and was
// killed by the kernel at 103 seconds instead of answering. One path to a type is enough to report it.
func walkHeld(typ reflect.Type, trail []string, seen map[reflect.Type]bool) []heldValue {
	if typ == nil {
		return nil
	}
	// The ownership check happens before the descent, not only in the struct case. Without it a
	// `func(context.Context, string) (*Client, error)` field walked into the adapter's own struct and
	// reported the insides of that struct (`pending`, `dialogs`) instead of the one fact that matters —
	// that the centre holds a harness of one specific agent.
	if inner := innerType(typ); inner != nil && inner.PkgPath() == concreteAgentSide {
		via := "the value itself"
		if len(trail) > 0 {
			via = strings.Join(trail, ".")
		}
		return []heldValue{{path: describe(typ), via: via}}
	}
	if seen[typ] {
		return nil
	}
	seen[typ] = true
	switch typ.Kind() {
	case reflect.Pointer:
		return walkHeld(typ.Elem(), trail, seen)
	case reflect.Slice, reflect.Array:
		return walkHeld(typ.Elem(), trail, seen)
	case reflect.Map:
		out := walkHeld(typ.Key(), trail, seen)
		return append(out, walkHeld(typ.Elem(), trail, seen)...)
	case reflect.Chan:
		return walkHeld(typ.Elem(), trail, seen)
	case reflect.Func:
		var out []heldValue
		for i := 0; i < typ.NumIn(); i++ {
			out = append(out, walkHeld(typ.In(i), trail, seen)...)
		}
		for i := 0; i < typ.NumOut(); i++ {
			out = append(out, walkHeld(typ.Out(i), trail, seen)...)
		}
		return out
	case reflect.Struct:
		var out []heldValue
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			via := field.Name
			if len(trail) > 0 {
				via = strings.Join(trail, ".") + "." + field.Name
			}
			if field.PkgPath != "" && !field.IsExported() {
				// An unexported field is still a field the centre holds; reflect reports its type
				// whether or not its value is reachable.
				via = field.Name
			}
			if pkg := fieldPkg(field.Type); pkg == concreteAgentSide {
				out = append(out, heldValue{path: describe(field.Type), via: via})
				continue
			}
			out = append(out, walkHeld(innerType(field.Type), append(append([]string{}, trail...), via), seen)...)
		}
		return out
	}
	return nil
}

// fieldPkg reports the package a type belongs to, seeing through the wrappers a field type usually
// arrives behind, so a `*pi.Client` and a `[]pi.ImageContent` are both the adapter's.
func fieldPkg(typ reflect.Type) string {
	inner := innerType(typ)
	if inner == nil {
		return ""
	}
	return inner.PkgPath()
}

// describe names a type by the full path of the package that declares it. This matters here for a
// reason the first run of this guard showed: the centre's own package is named `pi` and so is the
// concrete agent side's, so `pi.RunStream` printed by reflect says nothing about which of the two
// declares it — and the two are exactly what this assertion tells apart.
func describe(typ reflect.Type) string {
	if typ == nil {
		return "<nil>"
	}
	switch typ.Kind() {
	case reflect.Pointer:
		return "*" + describe(typ.Elem())
	case reflect.Slice:
		return "[]" + describe(typ.Elem())
	case reflect.Array:
		return fmt.Sprintf("[%d]%s", typ.Len(), describe(typ.Elem()))
	case reflect.Map:
		return "map[" + describe(typ.Key()) + "]" + describe(typ.Elem())
	case reflect.Chan:
		return "chan " + describe(typ.Elem())
	}
	if typ.PkgPath() != "" {
		return typ.PkgPath() + "." + typ.Name()
	}
	return typ.Name()
}

// innerType unwraps the wrappers a field type arrives behind, so the walk descends through them once
// rather than carrying a longer trail for every pointer on the way.
func innerType(typ reflect.Type) reflect.Type {
	for typ != nil {
		switch typ.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map, reflect.Chan:
			typ = typ.Elem()
			continue
		}
		break
	}
	return typ
}

// rawEventPayloads reports the fields of a value that are maps of string to empty interface: the shape
// a decoded wire message arrives in, and therefore the shape of an implementation's own field names.
func rawEventPayloads(val any) []string {
	var out []string
	typ := reflect.TypeOf(val)
	if typ == nil || typ.Kind() != reflect.Struct {
		return nil
	}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.Type.Kind() == reflect.Map && field.Type.Key().Kind() == reflect.String &&
			field.Type.Elem().Kind() == reflect.Interface && field.Type.Elem().NumMethod() == 0 {
			out = append(out, field.Name)
		}
	}
	return out
}

// The assertion is written against the tree the row describes, so a helper that could not see the
// present shape would read green while the row stayed open. These two tests prove the walk and the
// import reader see what is there today, and they are the reason the guard above can be trusted as
// red rather than as a test that matches nothing.
//
// They are written against the debt, so they are the ones that stop passing when their own row closes: the
// import edge goes with 16.5 and the harness the centre holds goes with 16.2. The third probe had that
// inversion arrive early — row 16.1 took the raw event map off the centre's bus on 2026-11-11 — so it is
// pointed at the fixture below, a value of this package that holds a map on purpose, which is the inversion
// this file's own comment predicted for the moment a probe stopped being able to prove itself against
// production.
//
// And because the bus really did change shape, one more probe asserts the other direction: a value that
// carries a raw map is found by the reader, and the centre's own AgentEvent is not.
type rawMapFixture struct {
	Raw map[string]any
}

// concreteValueFixture holds a value of the concrete agent side on purpose. Row 16.5 took the last such
// value out of the centre's own types - the waiting bound was an alias of the adapter's - so a probe
// pointed at Session would now read green because it matched nothing. This is the probe that keeps the
// reachability walk honest from here on: it has to find the value in a type built to carry one.
type concreteValueFixture struct {
	bound agentpi.AwaitingBound
}

// importEdgeFixture writes a directory holding one production file that imports the concrete agent side,
// and answers its path. It exists because the reader that feeds the guard above can no longer prove
// itself on this package: the edge it was written to see is the one row 16.5 removed.
func importEdgeFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	body := "package probe\n\nimport (\n\t\"bytes\"\n\tagentpi \"" + concreteAgentSide + "\"\n)\n\nvar _ = bytes.MinRead\nvar _ = agentpi.ErrStopped\n"
	if err := os.WriteFile(filepath.Join(dir, "probe.go"), []byte(body), 0o644); err != nil {
		t.Fatalf("cannot write the import fixture: %v", err)
	}
	return dir
}

func TestTheCentreHarnessGuardSeesTheEntanglementItNames(t *testing.T) {
	// The edge row 14.5 recorded as debt is paid: row 16.5 emptied the last alias to the concrete agent
	// side from this package on 2026-11-15, so the reader is no longer proven against production. It is
	// proven against a file written to carry the edge, which is the pattern this file set for the raw-map
	// probe when its own debt closed early; and the direction the other way is asserted outright.
	if got := productionImportsFrom(t, importEdgeFixture(t)); len(got) != 1 {
		t.Fatalf("the import reader found %d edge(s) in a directory written to declare exactly one, so the guard it feeds proves nothing: %v", len(got), got)
	}
	if got := productionImportsOfThisPackage(t); len(got) != 0 {
		t.Fatalf("this package's production files import the concrete agent side again (%v): row 16.5 said the aliases are gone and the wiring hands the live agent as ports", got)
	}
	if got := valuesHeldBy(concreteValueFixture{}); len(got) == 0 {
		t.Fatal("the reachability walk found no concrete value even in a type built to hold one, so the guard it feeds proves nothing")
	}
	if got := valuesHeldBy(Session{}, Manager{}); len(got) != 0 {
		t.Fatalf("the centre's own types hold %d value(s) of the concrete agent side again (%v): row 16.2 gave the live agent to the launcher and row 16.5 made the waiting bounds this package's own", len(got), got)
	}
	if got := rawEventPayloads(rawMapFixture{}); len(got) == 0 {
		t.Fatal("the raw-payload reader finds no map even on a value built to carry one, so the assertion it feeds proves nothing")
	}
	if got := rawEventPayloads(AgentEvent{}); len(got) != 0 {
		t.Fatalf("the centre's agent bus carries a raw event map again (%v): row 16.1 said this package stopped reading an implementation's event maps", got)
	}
}

// namesHarnessValue says whether a value of the concrete agent side is a live agent: the process, the
// client standing on it, or the reading of one run of it. Decision 16 gives those to the launcher, and the
// centre is forbidden to hold them while the launcher holds them too. A duration or a label is not a live
// agent - rows 16.5 and 16.6 move those - so the guard counts the two groups apart.
func namesHarnessValue(path string) bool {
	for _, name := range []string{".Client", ".Launcher", ".RunReader", ".RunStream", ".ShowOnlyReader"} {
		if strings.HasSuffix(path, name) {
			return true
		}
	}
	return false
}
