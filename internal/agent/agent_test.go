package agent

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// This file guards what internal/agent is allowed to be: an abstraction module.
//
// agent is the seam between the centre and whatever agent implementation is wired in,
// so two failures matter. A word from either side's protocol that lands here becomes
// shared vocabulary - Telegram's spelling or pi's wire spelling would then be something
// every adapter must speak. And a piece of machinery that lands here stops being a port
// and becomes a second implementation, which is how a "layered" tree ends up with two
// centres again. The checks below read the package's declarations, not its prose: a
// comment may name a foreign word in order to forbid it, a declaration may not.

// agentProtocolVocabulary are pi's own wire identifiers. They belong to
// internal/agent/pi and to nowhere else.
var agentProtocolVocabulary = []string{
	"message_update", "message_end", "message_start", "agent_start", "agent_end",
	"agent_settled", "agent_exit", "agent_state", "agent_settled", "tool_execution_start",
	"tool_execution_end", "turn_start", "turn_end", "model_changed", "model_update",
	"extension_ui_request", "assistantMessageEvent", "stopReason", "rawStopReason",
	"toolName", "thinkingLevel", "get_state", "get_sessions", "set_session",
	"switch_session", "prompt", "follow_up", "steer",
}

// transportVocabulary are Telegram Bot API spellings, exact.
var transportVocabulary = []string{
	"sendMessage", "editMessageText", "deleteMessage", "answerCallbackQuery",
	"setMyCommands", "sendChatAction", "ChatID", "chat_id", "message_id", "callback_data",
	"inline_keyboard", "reply_markup", "parse_mode", "MarkdownV2",
}

// transportWords are the transport's nouns, matched case-insensitively as substrings, so
// a rename (MessageRef, ChatKey, PollCursor) is still caught.
var transportWords = []string{
	"telegram", "message", "callback", "keyboard", "inline", "draft", "chat", "poll",
	"update", "markup",
}

// exemptNames are agent-owned names that look close to a foreign one. Recorded rather
// than tolerated, with the reason.
var exemptNames = map[string]string{
	// promptRun / followUpRun would be the port method names if the wire's command
	// names were allowed to become the port's method names. They are not: the port
	// method is PromptRun, and `prompt` above stays banned.
	"PromptRun": "port method naming the act of putting a prompt in front of an agent",
}

// pendingOverlap names a concept that exists twice in the tree right now, pinned to the
// task that removes the older copy. A guard that pretends an overlap does not exist is
// worse than one that admits it and limits it.
//
// The table is empty as of task 6.2: pi.Resumer and pi.RestartNotice are deleted, the pi adapter
// implements agent.Resumer with agent.ResumeRequest, and no concept the abstraction module declares
// has a second copy anywhere in the tree. A new overlap has to be named here, with the task that
// removes it, before the guard will let it stand.
var pendingOverlap = map[string]string{}

type declaredName struct {
	kind  string
	name  string
	value string
	site  string
}

// namesForeignWord decides whether a declared name is one of the foreign spellings.
//
// A snake_case wire name (`message_update`) is matched case-insensitively, because a leak
// of it usually arrives re-cased (`MessageUpdate`). A camelCase wire field
// (`stopReason`, `thinkingLevel`) is matched exactly, because the same words spelled in
// Go case are the concepts this abstraction module is required to declare: agent.StopReason
// names "why the agent stopped", and the wire's `stopReason` field stays the adapter's.
// The distinction is spelling and ownership, not the idea.
func namesForeignWord(word, name string) bool {
	if name == word {
		return true
	}
	return strings.Contains(word, "_") && strings.EqualFold(name, word)
}

func memberBase(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

// collectDeclaredNames parses agent's own non-test sources and returns every name it
// declares, plus the string value of every constant.
func collectDeclaredNames(t *testing.T) []declaredName {
	t.Helper()
	return collectDeclaredNamesFrom(t, ".", "agent")
}

// collectDeclaredNamesFrom parses one directory's non-test sources and returns every name it
// declares, plus the string value of every constant. It takes a directory so that a guard meant
// for several packages can walk each of them with one walker instead of each package growing its
// own copy, which is how a leak guard quietly stops covering anything.
func collectDeclaredNamesFrom(t *testing.T, dir, pkgName string) []declaredName {
	t.Helper()
	fset := token.NewFileSet()
	pkg, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".go") && !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", dir, err)
	}
	obj := pkg[pkgName]
	if obj == nil || len(obj.Files) == 0 {
		t.Fatalf("%s declares nothing at all", dir)
	}
	var out []declaredName
	add := func(kind, name, value string, pos token.Pos) {
		out = append(out, declaredName{kind: kind, name: name, value: value, site: fset.Position(pos).String()})
	}
	for _, f := range obj.Files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				recv := ""
				if d.Recv != nil && len(d.Recv.List) > 0 {
					recv = exprName(d.Recv.List[0].Type) + "."
				}
				add("func", recv+d.Name.Name, "", d.Pos())
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						add("type", s.Name.Name, "", s.Pos())
						if st, ok := s.Type.(*ast.StructType); ok {
							for _, fl := range st.Fields.List {
								for _, nm := range fl.Names {
									add("field", s.Name.Name+"."+nm.Name, "", nm.Pos())
								}
							}
						}
						if it, ok := s.Type.(*ast.InterfaceType); ok {
							for _, m := range it.Methods.List {
								for _, nm := range m.Names {
									add("method", s.Name.Name+"."+nm.Name, "", nm.Pos())
								}
							}
						}
					case *ast.ValueSpec:
						val := ""
						if len(s.Values) == 1 {
							if bl, ok := s.Values[0].(*ast.BasicLit); ok {
								val = strings.Trim(bl.Value, `"`)
							}
						}
						for _, nm := range s.Names {
							add(d.Tok.String(), nm.Name, val, nm.Pos())
						}
					}
				}
			}
		}
	}
	return out
}

func exprName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return exprName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.IndexExpr:
		return exprName(t.X)
	}
	return ""
}

// TestAbstractionNamesNoForeignProtocol is the leak guard: no declaration in agent names
// a transport or agent-protocol identifier, by name or by constant value.
func TestAbstractionNamesNoForeignProtocol(t *testing.T) {
	for _, d := range collectDeclaredNames(t) {
		base := memberBase(d.name)
		if _, exempt := exemptNames[base]; exempt {
			continue
		}
		for _, pair := range []struct{ list, label string }{
			{strings.Join(transportVocabulary, "\n"), "transport identifier"},
			{strings.Join(agentProtocolVocabulary, "\n"), "agent protocol identifier"},
		} {
			for _, word := range strings.Split(pair.list, "\n") {
				if word == "" {
					continue
				}
				if namesForeignWord(word, base) {
					t.Errorf("%s: %s %q names a %s (%q)", d.site, d.kind, d.name, pair.label, word)
				}
				if d.value != "" && strings.EqualFold(d.value, word) {
					t.Errorf("%s: %s %q has the value %q, which is a %s",
						d.site, d.kind, d.name, d.value, pair.label)
				}
			}
		}
		for _, word := range transportWords {
			if strings.Contains(strings.ToLower(base), word) || strings.Contains(strings.ToLower(d.value), word) {
				t.Errorf("%s: %s %q carries the transport word %q", d.site, d.kind, d.name, word)
			}
		}
	}
}

// TestLeakGuardRejectsForeignNames proves the guard above has teeth, using synthetic
// declarations rather than trusting that the real package happens to be clean.
func TestLeakGuardRejectsForeignNames(t *testing.T) {
	bad := []declaredName{
		{kind: "type", name: "MessageUpdate", value: "message_update"},
		{kind: "const", name: "StopEndTurn", value: "stopReason"},
		{kind: "method", name: "RunDriver.SendPromptToChat", value: ""},
		{kind: "field", name: "Prompt.ChatID", value: ""},
		{kind: "type", name: "PollCursor", value: ""},
		{kind: "const", name: "LevelThinking", value: "thinkingLevel"},
	}
	for _, want := range bad {
		var hit bool
		for _, d := range []declaredName{want} {
			base := memberBase(d.name)
			if _, exempt := exemptNames[base]; exempt {
				continue
			}
			for _, word := range append(append([]string{}, transportVocabulary...), agentProtocolVocabulary...) {
				if namesForeignWord(word, base) || (d.value != "" && strings.EqualFold(d.value, word)) {
					hit = true
				}
			}
			for _, word := range transportWords {
				if strings.Contains(strings.ToLower(base), word) {
					hit = true
				}
			}
		}
		if !hit {
			t.Errorf("guard accepted %s %q = %q, which it must reject", want.kind, want.name, want.value)
		}
	}
}

// TestConceptsAreDeclaredOnceInTheTree is the concept table: a shared name has one
// declaration in the whole repository. Two declarations of one concept is how a boundary
// stops meaning anything, because callers can pick whichever copy suits them.
//
// pendingOverlap is the only accepted exception, and only for the single file it names.
func TestConceptsAreDeclaredOnceInTheTree(t *testing.T) {
	own := collectDeclaredNames(t)
	seen := map[string]string{}
	overlaps := map[string][]string{}
	for _, d := range own {
		if d.kind != "type" {
			continue
		}
		seen[d.name] = d.site
	}
	if len(seen) < 15 {
		t.Fatalf("expected the abstraction module to declare its concepts, found %d types", len(seen))
	}

	out := exec.Command("git", "grep", "-n", "--no-color", "-E",
		"^(type|const|func) ("+strings.Join(keysOf(seen), "|")+")\\b", "--", "internal")
	out.Dir = repoRoot(t)
	got, err := out.Output()
	if err != nil && len(got) == 0 {
		t.Fatalf("git grep failed: %v", err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(got)), "\n") {
		if line == "" {
			continue
		}
		path := strings.SplitN(line, ":", 2)[0]
		name := declarationName(line)
		if name == "" || !strings.Contains(path, "/") {
			continue
		}
		if strings.HasPrefix(path, "internal/agent/") {
			continue
		}
		if _, pending := pendingOverlap[name]; pending {
			overlaps[name] = append(overlaps[name], line)
			continue
		}
		t.Errorf("concept %s is declared twice: internal/agent at %s and %s", name, seen[name], line)
	}
	for name, task := range pendingOverlap {
		if _, declared := seen[name]; !declared {
			t.Errorf("pending overlap %s is no longer declared in internal/agent: has it been removed without updating this table?", name)
			continue
		}
		if len(overlaps[name]) != 1 {
			t.Errorf("pending overlap %s is declared in %d places outside internal/agent, expected exactly 1 (the copy task %s removes): %v",
				name, len(overlaps[name]), task, overlaps[name])
			continue
		}
		t.Logf("accepted pending overlap: %s also declared at %s -- %s", name, overlaps[name][0], task)
	}
	for name := range overlaps {
		if _, pending := pendingOverlap[name]; !pending {
			t.Errorf("%s overlaps the abstraction module but is not in the pinned pending overlap table", name)
		}
	}
}

func keysOf(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// declarationName pulls the declared name out of a "path:line:kind Name" git grep line.
func declarationName(line string) string {
	parts := strings.SplitN(line, ":", 3)
	if len(parts) < 3 {
		return ""
	}
	fields := strings.Fields(parts[2])
	if len(fields) >= 2 {
		return fields[1]
	}
	return ""
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(filepath.Dir(wd))
}

// portShape is the fixed method set of one port. It is asserted by name so that adding
// or removing a method is a visible decision with a task behind it, and so a signature
// drift is caught at the adapter instead of at a caller's convenience.
var portShape = map[string][]string{
	"RunDriver": {"Abort", "Compact", "CutTurn", "PromptRun"},
	// SessionCatalog embeds LiveSession rather than repeating it: the three asks of a live process are
	// declared once, in LiveSession, and the four record reads are what is left over for a centre holding
	// the agent's records without a live process. The declared set below is the four; a centre holding
	// SessionCatalog still hears all seven, because an embedded interface is part of the method set.
	"SessionCatalog": {"ClearSettled", "History", "SessionByRef", "Sessions"},
	"LiveSession":    {"CurrentSession", "NameSession", "SetSession"},
	// SessionRecords arrives with change layered-module-architecture, row 14.5. The centre read the
	// agent's own session records as its own machinery: it built the adapter's store value, named the
	// store's record type and derived the directory that store walks. Five reads, none of them a question
	// a different agent could answer. The port is the shape the centre asks in instead, and the members stay
	// few because which projects hold records, what the records of one project are, what one record says,
	// what one record holds inside it and what may be removed are facts a caller can want apart.
	//
	// The sixth ask is row 8.5 of carry-agent-questions-to-the-interface: what the last turn of one record
	// reached. It joined this port rather than becoming a new one because it is the same kind of fact - a
	// question about a record, answered by the side that reads the agent's records - and because the
	// alternative was the thing row 14.5 exists to refuse: a centre opening an agent's file to work out
	// what its own conversation owes its reader. The row's own reason for asking is that a bridge starting
	// after an ending cannot remember it, and a second copy of the ending in the bridge's storage would be
	// one fact in two places (design.md D9).
	// SessionRecords gains EndingStatement with row 2.2 of run-ending-policy-belongs-to-the-extension (added
	// 2026-11-18): what the agent side wrote about how its own run ended is read out of the record the agent
	// keeps, and that read joins this port rather than becoming a second way a centre reaches an agent's
	// files - the same reason TurnEnding is here. Row 5.2 of the same change carried the same sentence into the
	// architecture document of that day, which this repository no longer holds; the sentence stands in
	// openspec/specs/layer-boundaries/spec.md, under the requirement naming the order between stating an ending
	// and closing a draft.
	// The seventh ask arrives with change bridge-doors-and-session-handoff, row 4.1: the order one run placed
	// for its own next session is a fact about a record, so it is read through this port rather than by a centre
	// opening the agent's file - the same reason EndingStatement and TurnEnding are here.
	"SessionRecords": {"ClearUnheld", "EndingStatement", "HandoffOrder", "ProjectsWithRecords", "RecordByRef", "RecordExchanges", "RecordsIn", "TurnEnding"},
	"ProjectSource":  {"MergedProjects", "Projects"},
	"CommandSource":  {"Commands", "RefreshCommands"},
	// RuntimeFacts embeds LiveFigures: the figures are declared once, in LiveFigures, which a centre can
	// hold without being handed a claim about runs. The declared set below is the one left outside.
	"RuntimeFacts":   {"Status"},
	"LiveFigures":    {"Stats"},
	"AnsweringModel": {"AnsweringModel"},
	"ThinkingLevels": {"AvailableLevels", "CurrentThinkingLevel", "SetThinkingLevel"},
	"ModelCatalog":   {"AvailableLevels", "AvailableModels", "CurrentModel", "SetLevel", "SetModel"},
	"Resumer":        {"ResumeRun"},
	"RestartDoor":    {"RequestRestart"},
	"Reporter":       {"Report"},
	// HarnessLauncher, RunNotices and ParkedQuestions arrive with row 14.5 of
	// layered-module-architecture, under Decision 16: «the manager answers for control, and the adapter for
	// raising one concrete harness». Raising a live agent, being told what it said while it worked,
	// and asking how many of its questions stand open in front of a reader are three capabilities, and
	// they are declared apart from one another because a centre wants them at three different moments:
	// once when it opens a conversation, continuously while a run goes, and once before it ends a turn.
	//
	// RunDriver grows CutTurn in the same step: it is the reader's stop, which answers with more than an
	// error, sitting beside the Abort the drain asks through, which answers with an error and nothing else.
	"HarnessLauncher": {"Raise", "Release", "Revive"},
	"RunNotices":      {"Notice"},
	// StatusPublisher arrives with row 1.2 of the-status-an-extension-publishes-reaches-the-one-live-line: a
	// status an extension published is held by the centre and drawn in the status line, so the door it stands
	// behind is named apart from the notices door - a published status is not a thing the chat is messaged about.
	"StatusPublisher": {"PublishStatus"},
	"ParkedQuestions": {"ParkedQuestions"},
	// DialogHost arrives with change telegram-dialog-bridge, row 1.2: the question a worker wants its
	// reader to answer is carried as a value the centre resolves. `AskDialog` is the asking and the answer;
	// `DeclineUnsupported` says the question cannot be carried to this reader at all; `ReleaseDialog` says
	// the asking side no longer means it (row 2.8 of one-question-several-answers, measured 2026-11-14, the
	// day a run the reader stopped released its own wait and left the reader asked). The last two carry no
	// value, which is what keeps this from being a second way to answer: a port that could only ask and
	// answer leaves a question standing in front of the reader after the run behind it has gone.
	"DialogHost": {"AskDialog", "DeclineUnsupported", "ReleaseDialog"},
	// FreshSessionOpener arrives with row 1.1 of a-hand-off-successor-opens-its-own-session-record: asking a
	// harness to open a record of its own is a capability not every harness has, so it is declared apart
	// from raising and replacing one - a centre that cannot ask it says so rather than guessing which
	// record a successor reads.
	"FreshSessionOpener": {"OpenFreshSession"},
}

// TestPortsHaveTheMethodSetsTheDesignDeclares.
func TestPortsHaveTheMethodSetsTheDesignDeclares(t *testing.T) {
	declared := map[string][]string{}
	for _, d := range collectDeclaredNames(t) {
		if d.kind == "method" {
			port := strings.SplitN(d.name, ".", 2)[0]
			declared[port] = append(declared[port], memberBase(d.name))
		}
	}
	for port, want := range portShape {
		got := append([]string{}, declared[port]...)
		sort.Strings(got)
		wantSorted := append([]string{}, want...)
		sort.Strings(wantSorted)
		if strings.Join(got, ",") != strings.Join(wantSorted, ",") {
			t.Errorf("port %s has methods %v, the design declares %v", port, got, wantSorted)
		}
	}
	for port := range declared {
		if _, ok := portShape[port]; !ok {
			t.Errorf("port %s is declared with no entry in the design's shape table", port)
		}
	}
}

// TestNoPortTakesACallback is D3 in code: a port answers with values. A port that took a
// handler would let an adapter capture its own state behind the seam, which is exactly
// how internal/pi ended up both driving and rendering.
func TestNoPortTakesACallback(t *testing.T) {
	fset := token.NewFileSet()
	pkg, err := parser.ParseDir(fset, ".", func(fi os.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".go") && !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range pkg["agent"].Files {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				it, ok := ts.Type.(*ast.InterfaceType)
				if !ok {
					continue
				}
				for _, m := range it.Methods.List {
					ft, ok := m.Type.(*ast.FuncType)
					if !ok {
						continue
					}
					for _, p := range rangeFields(ft.Params) {
						if _, isFunc := p.(*ast.FuncType); isFunc {
							t.Errorf("%s: port %s takes a callback parameter; ports answer with values",
								fset.Position(m.Pos()), ts.Name.Name)
						}
					}
					for _, r := range rangeFields(ft.Results) {
						if _, isFunc := r.(*ast.FuncType); isFunc {
							t.Errorf("%s: port %s returns a callback; ports answer with values",
								fset.Position(m.Pos()), ts.Name.Name)
						}
					}
				}
			}
		}
	}
}

func rangeFields(fl *ast.FieldList) []ast.Expr {
	if fl == nil {
		return nil
	}
	var out []ast.Expr
	for _, f := range fl.List {
		n := len(f.Names)
		if n == 0 {
			n = 1
		}
		for i := 0; i < n; i++ {
			out = append(out, f.Type)
		}
	}
	return out
}

// TestAbstractionModuleCarriesNoMachinery: no function bodies, no goroutines, no
// channels, no standard-library machinery in the abstraction module itself.
func TestAbstractionModuleCarriesNoMachinery(t *testing.T) {
	fset := token.NewFileSet()
	pkg, err := parser.ParseDir(fset, ".", func(fi os.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".go") && !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	for path, f := range pkg["agent"].Files {
		for _, decl := range f.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok {
				t.Errorf("%s: %s is a function with a body in the abstraction module",
					fset.Position(fd.Pos()), fd.Name.Name)
			}
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, banned := range []string{"go func", "chan ", "sync.", "time.After", "exec."} {
			if strings.Contains(string(src), banned) {
				t.Errorf("%s: the abstraction module uses %q", path, banned)
			}
		}
	}
}

// TestAbstractionImportsOnlyContractAndStdlib is the arrow rule for this package, read
// from the real import graph instead of from the import blocks.
func TestAbstractionImportsOnlyContractAndStdlib(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "./").Output()
	if err != nil {
		t.Fatalf("go list -deps ./ failed: %v", err)
	}
	var project []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if strings.HasPrefix(line, "github.com/brom/pibot/") {
			project = append(project, line)
		}
	}
	allowed := map[string]bool{"github.com/brom/pibot/internal/contract": true, "github.com/brom/pibot/internal/agent": true}
	for _, p := range project {
		if !allowed[p] {
			t.Errorf("internal/agent depends on %s; it may import only internal/contract and the standard library", p)
		}
	}
	for _, banned := range []string{"github.com/brom/pibot/internal/manager", "github.com/brom/pibot/internal/agent/pi", "github.com/brom/pibot/internal/ui/telegram"} {
		for _, p := range project {
			if p == banned {
				t.Errorf("internal/agent depends on %s, which would make the abstraction depend on the implementation", banned)
			}
		}
	}
}

// fakeAdapter is the smallest implementation that satisfies every port. It exists to
// prove each port is implementable as declared, with nothing this abstraction module may
// not carry: a port that could only be implemented with a process or a socket would show
// up here as uncompilable. The proof that the real adapter satisfies them lands with
// internal/agent/pi in tasks 3.3 through 3.9, where the assertion below moves into that
// package and names the real type.
type fakeAdapter struct{}

func (fakeAdapter) PromptRun(ctx context.Context, conv contract.ConversationID, p Prompt) (RunResult, error) {
	return RunResult{Disposition: DispositionStarted, Trace: p.Trace}, nil
}
func (fakeAdapter) Abort(ctx context.Context, conv contract.ConversationID) error { return nil }
func (fakeAdapter) Compact(ctx context.Context, conv contract.ConversationID, instructions string) error {
	return nil
}
func (fakeAdapter) Sessions(ctx context.Context, dir string) ([]SessionMeta, error) {
	return nil, nil
}
func (fakeAdapter) CurrentSession(ctx context.Context, conv contract.ConversationID) (SessionMeta, error) {
	return SessionMeta{}, nil
}
func (fakeAdapter) SessionByRef(ctx context.Context, ref SessionRef) (SessionMeta, error) {
	return SessionMeta{}, nil
}
func (fakeAdapter) SetSession(ctx context.Context, conv contract.ConversationID, ref SessionRef) error {
	return nil
}
func (fakeAdapter) NameSession(ctx context.Context, ref SessionRef, name string) error { return nil }
func (fakeAdapter) ClearSettled(ctx context.Context, conv contract.ConversationID) (int, error) {
	return 0, nil
}
func (fakeAdapter) History(ctx context.Context, ref SessionRef, limit int) ([]QAExchange, error) {
	return nil, nil
}
func (fakeAdapter) Projects(ctx context.Context) ([]ProjectMeta, error)       { return nil, nil }
func (fakeAdapter) MergedProjects(ctx context.Context) ([]ProjectMeta, error) { return nil, nil }
func (fakeAdapter) Commands(ctx context.Context, conv contract.ConversationID) ([]CommandSpec, error) {
	return nil, nil
}
func (fakeAdapter) RefreshCommands(ctx context.Context, conv contract.ConversationID) error {
	return nil
}
func (fakeAdapter) Status(ctx context.Context, conv contract.ConversationID) (AgentStatus, error) {
	return StatusIdle, nil
}
func (fakeAdapter) Stats(ctx context.Context, conv contract.ConversationID) (TokenStats, error) {
	return TokenStats{}, nil
}
func (fakeAdapter) AvailableModels(ctx context.Context) ([]ModelRef, error) { return nil, nil }
func (fakeAdapter) AvailableLevels(ctx context.Context, conv contract.ConversationID) ([]ThinkingLevel, error) {
	return []ThinkingLevel{"off"}, nil
}
func (fakeAdapter) CurrentModel(ctx context.Context, conv contract.ConversationID) (ModelModeRef, error) {
	return ModelModeRef{}, nil
}
func (fakeAdapter) SetModel(ctx context.Context, conv contract.ConversationID, model ModelRef) error {
	return nil
}
func (fakeAdapter) SetLevel(ctx context.Context, conv contract.ConversationID, level ThinkingLevel) error {
	return nil
}
func (fakeAdapter) CurrentThinkingLevel(ctx context.Context, conv contract.ConversationID) (ThinkingLevel, error) {
	return ThinkingLevel("off"), nil
}
func (fakeAdapter) SetThinkingLevel(ctx context.Context, conv contract.ConversationID, level ThinkingLevel) error {
	return nil
}
func (fakeAdapter) ResumeRun(ctx context.Context, req ResumeRequest) error             { return nil }
func (fakeAdapter) RequestRestart(ctx context.Context, cause contract.StopCause) error { return nil }
func (fakeAdapter) Report(ctx context.Context, conv contract.ConversationID, ev contract.Event) error {
	return nil
}

// The row 14.5 ports, proved implementable with nothing a centre may not carry: a raise that answers
// once the agent can be asked something, a notice handed to the centre's own door, a cut that answers
// with the facts a stop is owed, and a count of the questions standing open in front of a reader. No
// process, pipe or clock is needed to satisfy these, which is what this file exists to show.
func (fakeAdapter) CutTurn(ctx context.Context, conv contract.ConversationID, reason string, patience time.Duration, mayEndProcess bool) (CutVerdict, error) {
	return CutVerdict{Acknowledged: true}, nil
}
func (fakeAdapter) Raise(ctx context.Context, conv contract.ConversationID, dir string, reports RunNotices, asks DialogHost) error {
	return nil
}
func (fakeAdapter) Release(ctx context.Context, conv contract.ConversationID) error         { return nil }
func (fakeAdapter) Revive(ctx context.Context, conv contract.ConversationID) error          { return nil }
func (fakeAdapter) Notice(ctx context.Context, conv contract.ConversationID, notice Notice) {}
func (fakeAdapter) ParkedQuestions(ctx context.Context, conv contract.ConversationID) int {
	return 0
}

// Compile-time assertions: one per port. If a method is added to a port and not
// implemented here, this file stops compiling - which is the point.
var (
	_ RunDriver       = fakeAdapter{}
	_ SessionCatalog  = fakeAdapter{}
	_ ProjectSource   = fakeAdapter{}
	_ CommandSource   = fakeAdapter{}
	_ RuntimeFacts    = fakeAdapter{}
	_ ModelCatalog    = fakeAdapter{}
	_ ThinkingLevels  = fakeAdapter{}
	_ Resumer         = fakeAdapter{}
	_ RestartDoor     = fakeAdapter{}
	_ Reporter        = fakeAdapter{}
	_ HarnessLauncher = fakeAdapter{}
	_ RunNotices      = fakeAdapter{}
	_ ParkedQuestions = fakeAdapter{}
)

// TestOneImplementationSatisfiesEveryPort records the shape fact the design leans on: a
// single adapter can implement the whole set, so the ports are a capability list and not
// a disguise for one monolithic interface. A centre discovers them one at a time.
func TestOneImplementationSatisfiesEveryPort(t *testing.T) {
	var all interface {
		RunDriver
		SessionCatalog
		ProjectSource
		CommandSource
		RuntimeFacts
		ModelCatalog
		ThinkingLevels
		Resumer
		RestartDoor
		Reporter
		HarnessLauncher
		RunNotices
		ParkedQuestions
	} = fakeAdapter{}
	if all == nil {
		t.Fatal("unreachable")
	}
	for port, methods := range portShape {
		if len(methods) == 0 {
			t.Errorf("port %s is declared with no methods at all", port)
		}
	}
}
