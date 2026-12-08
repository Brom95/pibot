package contract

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

// This file is the boundary the shared vocabulary is not allowed to cross.
//
// contract is the vocabulary every layer shares, so a word from one side's protocol
// that lands here becomes everybody's word: the day `message_update` or `setMyCommands`
// appears in contract, the centre and every other interface are forced to speak Telegram
// or the pi wire, and the layering this change exists to build is gone. The guard below
// is deliberately mechanical: it inspects what the package declares, not what its
// comments happen to discuss. Prose may name a foreign word in order to forbid it; a
// declaration may not.

// transportVocabulary are identifiers that belong to the transport side: Telegram Bot
// API method names and wire field names, spelled exactly as the Bot API spells them,
// because a leak arrives spelled that way.
var transportVocabulary = []string{
	"getMe", "getUpdates", "sendMessage", "sendMessageDraft", "editMessageText",
	"deleteMessage", "answerCallbackQuery", "setMyCommands", "sendChatAction",
	"ChatID", "chat_id", "message_id", "messageId", "callback_query", "callbackQuery",
	"callback_data", "inline_keyboard", "reply_markup", "parse_mode", "MarkdownV2",
	"draft_id", "draftId", "update_id", "updateId", "ChatAction", "Poll",
}

// agentProtocolVocabulary are identifiers that belong to the agent side: the pi JSON
// wire's event types and field names, which the agent adapter reads and nobody else may.
var agentProtocolVocabulary = []string{
	// The status events of the agent this daemon drives join the list with row 4.8: they are what a
	// mid-run report is about, and the adapter that reads them is the only place allowed to know them.
	// The two ends of one compaction are two of these names, so both are listed: the shared vocabulary
	// may name the stage of an operation, never the word the agent used for it.
	"compaction_start", "compaction_end", "auto_retry_start", "auto_retry_end", "summarization_retry_scheduled",
	"summarization_retry_attempt_start", "summarization_retry_finished",
	// The kernel extension-UI facade names join the list by task 1.2 of
	// carry-agent-questions-to-the-interface (the Master rule of 2026-11-05). The shape of the facade
	// joins the core vocabulary; the method names themselves stay in internal/agent/pi, measured from
	// docs/rpc-extension-ui.md line 29 (the record type and its id and method pair), line 7 (the four
	// dialog methods) and line 8 (the five fire-and-forget methods).
	"extension_ui_response", "select", "confirm", "input", "editor", "notify", "setStatus", "setWidget", "setTitle", "set_editor_text",
	"message_update", "message_end", "tool_execution_start", "tool_execution_end",
	"agent_start", "agent_end", "agent_settled", "agent_exit", "agent_state",
	"extension_ui_request", "assistantMessageEvent", "stopReason", "toolName",
	"thinkingLevel", "setSession", "switchSession", "GetState",
}

// transportWords are the transport's own nouns, matched case-insensitively as
// substrings. They catch a leak that arrives renamed -- MessageRef, DraftHandle,
// ChatKey, PollCursor -- which an exact-match table would let through.
var transportWords = []string{
	"telegram", "message", "callback", "keyboard", "inline", "draft",
	"chat", "poll", "update", "markup", "draft_id",
}

// exemptNames are shared-vocabulary names that resemble a foreign identifier yet name a
// shared concept. They are recorded openly rather than quietly tolerated.
//
// ToolName and ToolAction name "the tool the agent used", which the centre and every
// interface share; the pi wire's spelling of that field is `toolName`, and that spelling
// stays banned above. What matters is the spelling and the owner, not the idea.
var exemptNames = map[string]string{
	"ToolName":   "shared concept; the wire spelling toolName is banned",
	"ToolAction": "shared concept; the wire spelling tool_execution_start is banned",
}

// declaredName is one name the package declares: where it came from, and for a constant,
// the literal text it carries (a constant's value smuggles a foreign word in as easily as
// its name does).
type declaredName struct {
	kind  string
	name  string
	value string
	site  string
}

// foreignLeak is one declaration that carries a word belonging to another layer.
type foreignLeak struct {
	decl declaredName
	word string
	list string
}

// checkVocabulary reports every declaration whose name or constant value carries a word
// from a transport or agent protocol. It is a pure function so the guard itself can be
// tested with synthetic declarations, not only against the package's real ones.
func checkVocabulary(decls []declaredName) []foreignLeak {
	var leaks []foreignLeak
	for _, d := range decls {
		base := memberBase(d.name)
		if why, exempt := exemption(d.name, base); exempt {
			_ = why
			continue
		}
		for _, pair := range []struct{ list, label string }{
			{strings.Join(transportVocabulary, "\n"), "transport"},
			{strings.Join(agentProtocolVocabulary, "\n"), "agent protocol"},
		} {
			for _, word := range strings.Split(pair.list, "\n") {
				if word == "" {
					continue
				}
				if base == word || strings.EqualFold(base, word) {
					leaks = append(leaks, foreignLeak{decl: d, word: word, list: pair.label + " identifier"})
				} else if d.value != "" && strings.EqualFold(d.value, word) {
					leaks = append(leaks, foreignLeak{decl: d, word: word, list: pair.label + " constant value"})
				}
			}
		}
		for _, word := range transportWords {
			if strings.Contains(strings.ToLower(d.name), word) || strings.Contains(strings.ToLower(d.value), word) {
				leaks = append(leaks, foreignLeak{decl: d, word: word, list: "transport word"})
			}
		}
	}
	return leaks
}

// memberBase strips the owner prefix from a field or method name.
func memberBase(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

// exemption reports whether a name is a recorded exemption, and why.
func exemption(name, base string) (string, bool) {
	for _, candidate := range []string{name, base} {
		if why, ok := exemptNames[candidate]; ok {
			return why, true
		}
	}
	return "", false
}

// collectDeclaredNames parses the package's own non-test sources and returns every name
// it declares -- types, functions and methods, constants and variables, struct fields and
// interface members -- plus the string value of every constant. Test files are excluded
// because the guard's own tables contain the foreign words it forbids.
func collectDeclaredNames(t *testing.T) []declaredName {
	t.Helper()
	fset := token.NewFileSet()
	pkg, err := parser.ParseDir(fset, ".", func(fi os.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".go") && !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse internal/contract: %v", err)
	}
	pkgObj := pkg["contract"]
	if pkgObj == nil || len(pkgObj.Files) == 0 {
		t.Fatal("internal/contract declares nothing at all")
	}

	var out []declaredName
	add := func(kind, name, value string, pos token.Pos) {
		out = append(out, declaredName{kind: kind, name: name, value: value, site: fset.Position(pos).String()})
	}

	for _, f := range pkgObj.Files {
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
					case *ast.ValueSpec:
						value := ""
						for _, v := range s.Values {
							if lit, ok := v.(*ast.BasicLit); ok && lit.Kind == token.STRING {
								value = strings.Trim(lit.Value, "`\"")
								break
							}
						}
						for _, n := range s.Names {
							add(d.Tok.String(), n.Name, value, s.Pos())
						}
					case *ast.TypeSpec:
						add("type", s.Name.Name, "", s.Pos())
						collectMemberNames(fset, s.Type, s.Name.Name, &out)
					}
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

// collectMemberNames walks a type expression collecting struct fields and interface
// methods, including members nested inside a field's own anonymous type.
func collectMemberNames(fset *token.FileSet, expr ast.Expr, owner string, out *[]declaredName) {
	switch t := expr.(type) {
	case *ast.StructType:
		if t.Fields == nil {
			return
		}
		for _, f := range t.Fields.List {
			for _, n := range f.Names {
				*out = append(*out, declaredName{kind: "field", name: owner + "." + n.Name, site: fset.Position(f.Pos()).String()})
			}
			collectMemberNames(fset, f.Type, owner, out)
		}
	case *ast.InterfaceType:
		if t.Methods == nil {
			return
		}
		for _, m := range t.Methods.List {
			for _, n := range m.Names {
				*out = append(*out, declaredName{kind: "method", name: owner + "." + n.Name, site: fset.Position(m.Pos()).String()})
			}
			collectMemberNames(fset, m.Type, owner, out)
		}
	case *ast.ArrayType:
		collectMemberNames(fset, t.Elt, owner, out)
	case *ast.MapType:
		collectMemberNames(fset, t.Value, owner, out)
	case *ast.StarExpr:
		collectMemberNames(fset, t.X, owner, out)
	}
}

// exprName renders a receiver type for a method name.
func exprName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return exprName(t.X)
	}
	return "?"
}

// TestSharedVocabularyNamesNoForeignProtocol is the guard: not one name or constant value
// declared in internal/contract may belong to a transport or an agent protocol.
func TestSharedVocabularyNamesNoForeignProtocol(t *testing.T) {
	decls := collectDeclaredNames(t)
	if len(decls) < 30 {
		t.Fatalf("only %d declarations collected; the collector is broken", len(decls))
	}
	leaks := checkVocabulary(decls)
	if len(leaks) > 0 {
		t.Fatalf("%d of %d declarations carry a foreign protocol word:\n%s",
			len(leaks), len(decls), renderLeaks(leaks))
	}
	t.Logf("checked %d declarations in internal/contract; none names a transport or agent protocol identifier", len(decls))
}

// TestVocabularyGuardRejectsForeignNames proves the guard actually rejects the leaks it
// claims to reject, without editing the package: the synthetic declarations below are
// exactly what a later leg might be tempted to add.
func TestVocabularyGuardRejectsForeignNames(t *testing.T) {
	synthetic := []declaredName{
		{kind: "const", name: "BlockLeak", value: "message_update", site: "synthetic"},
		{kind: "func", name: "setMyCommands", site: "synthetic"},
		{kind: "field", name: "Event.message_id", site: "synthetic"},
		{kind: "field", name: "Event.toolName", site: "synthetic"},
		{kind: "type", name: "MessageRef", site: "synthetic"},
		{kind: "type", name: "DraftHandle", site: "synthetic"},
		{kind: "type", name: "ChatKey", site: "synthetic"},
		{kind: "const", name: "RunLeak", value: "agent_end", site: "synthetic"},
		{kind: "method", name: "Port.GetUpdates", site: "synthetic"},
		{kind: "field", name: "Event.ChatID", site: "synthetic"},
		{kind: "field", name: "Block.draftId", site: "synthetic"},
	}
	leaks := checkVocabulary(synthetic)
	want := map[string]bool{
		"BlockLeak": false, "setMyCommands": false, "Event.message_id": false,
		"Event.toolName": false, "MessageRef": false, "DraftHandle": false,
		"ChatKey": false, "RunLeak": false, "Port.GetUpdates": false,
		"Event.ChatID": false, "Block.draftId": false,
	}
	for _, l := range leaks {
		want[l.decl.name] = true
	}
	for name, caught := range want {
		if !caught {
			t.Errorf("the guard let %q through; it must report it", name)
		}
	}
	// And the exemptions must be real, not blanket: ToolAction is shared vocabulary.
	for _, leak := range checkVocabulary([]declaredName{
		{kind: "type", name: "ToolAction", site: "synthetic"},
		{kind: "field", name: "Block.ToolName", site: "synthetic"},
	}) {
		t.Errorf("exempted name reported as a leak: %s (%s: %q)", leak.decl.name, leak.list, leak.word)
	}
}

// TestSharedVocabularySurfaceIsWhatTheDesignLists pins the shared vocabulary to the list
// task 2.1 names, so an addition cannot slip in as "obviously shared".
func TestSharedVocabularySurfaceIsWhatTheDesignLists(t *testing.T) {
	want := map[string]bool{
		"ConversationID": true, "ConversationIDFromInt64": true, "ConversationID.Int64": true,
		"ConversationID.String": true, "RunRef": true, "TraceID": true, "WithTraceID": true,
		"TraceIDFrom": true, "Provenance": true, "ProvenanceUnknown": true,
		"ProvenanceCommand": true, "ProvenanceInterface": true, "MediaRef": true,
		"DeliveryRef": true, "StopCause": true, "Block": true, "BlockKind": true,
		"BlockGroup": true, "ToolAction": true, "Event": true, "EventKind": true,
		"traceIDKey":    true,
		"BlockThinking": true, "BlockToolCall": true, "BlockAnswer": true,
		"BlockHeading": true, "BlockReport": true,
		"RunStart": true, "RunBlock": true, "RunEnd": true, "RunError": true,
		// RunBlockGrowth arrives with the-growing-thought-reaches-the-draft-before-it-finishes: the growth
		// of an open thought is its own report, not a RunBlock, so the buffer, the batch and the delivery
		// account never read it as the finished unit of output.
		"RunBlockGrowth": true,
		// QuestionAsked and the two fields it carries arrive with change telegram-dialog-bridge, rows 2.1
		// and 2.2: a question the agent asked its reader is a report about a run like any other, and the
		// handle an answer comes back on is issued by the centre, not guessed by an interface.
		"QuestionAsked": true, "QuestionUncarried": true,
		// AgentReport arrives with row 4.11 of layered-module-architecture: a one-way word the agent side
		// said about what it did is carried to an interface as a report of its own, not dropped.
		"AgentReport": true,
		"Block.Kind":  true, "Block.Text": true, "Block.ToolName": true, "Block.Summary": true,
		"ToolAction.Name": true, "ToolAction.Summary": true, "ToolAction.Raw": true,
		"BlockGroup.Run": true, "BlockGroup.Kind": true, "BlockGroup.Blocks": true,
		"BlockGroup.Actions": true,
		// The report concept arrives with row 4.8 of this change: what a run reports while it is still
		// going, carried as a concept the agent adapter translates its own events into and the interface
		// words in its own table.
		"ReportKind": true, "ReportInfo": true,
		"ReportContextCompacted": true, "ReportStepRetryStarted": true, "ReportStepRetryFinished": true,
		"ReportSummaryRetryScheduled": true, "ReportSummaryRetryStarted": true, "ReportSummaryRetryFinished": true,
		"ReportAgentNotice": true, "ReportAgentStatus": true,
		// The two kinds of one act the reader asked for with a tap arrive with section 7 and 8 of
		// the-agent-restarts-its-own-host: the host of a conversation ended by its own accepted ask, and the
		// next process of that conversation was woken by the ask the marker carried. They are concepts and not
		// sentences, for the reason every other report kind is - the centre says which fact happened, the
		// interface that shows it words it.
		"ReportSelfRestartHostEnded": true, "ReportSelfRestartWakeUp": true,
		// Row 5.1 of bridge-doors-and-session-handoff: what became of an ordered hand-off is a fact the reader is
		// told, in two kinds.
		"ReportSessionHandoffOpened": true, "ReportSessionHandoffRefused": true,
		"ReportSessionHandoffContinued": true,
		"ReportSelfRestartWakeOwed":     true,
		// ReportSelfRestartWakeBlocked and the control it carries arrive with row 2.2 of
		// the-self-restart-wake-up-opens-its-session: a wake-up whose raise gave up is a fact the conversation
		// is told, with the control its reader can pull travelling as a value.
		"ReportSelfRestartWakeBlocked": true,
		// ReportSessionHandoffContinued joins with row 2.4 of the-self-restart-wake-up-opens-its-session: the
		// successor of an ordered hand-off either reads the record that ordered it or opens one, and the centre
		// says which of the two it measured.
		// The three kinds of a long operation's own stages, and the interval the centre measured while
		// waiting for it, arrive with the-bridge-waits-out-a-compaction row 4.1: a reader of a wait that
		// ran into minutes was told the wait had finished, because the shared vocabulary had one word for
		// the operation and it was the past tense. The interval joins them as a duration for the same
		// reason the report carries an attempt number - a value any interface can render and none of them
		// has to inherit words for.
		"ReportContextCompacting": true, "ReportContextCompactionCancelled": true,
		"ReportContextCompactionFailed": true, "ReportInfo.Elapsed": true,
		"Block.Report": true, "ReportInfo.Kind": true, "ReportInfo.Attempt": true, "ReportInfo.Detail": true,
		"ReportInfo.Control": true,
		// The two run-ending kinds arrive with row 1.2 of carry-agent-questions-to-the-interface: the
		// agent side measures which ending happened, the centre reads only the kind, and the interface
		// owns the words. Added 2026-11-05, the day the Master set the rule that the kernel decides what
		// joins the core vocabulary (openspec/changes/carry-agent-questions-to-the-interface, task 1.2).
		"RunEndingWithoutAnswerWords": true, "RunEndingCallNotExecuted": true, "RunEndingAborted": true,
		// The name for an ending nobody measured joins the set with row 3.3 of run-ending-policy-belongs-to-the-
		// extension, under the spelling decision 5 of that change gives it (the constant itself was landed early, by
		// the contract half row 2.1 needed, and row 3.3 renamed it): a centre that must close a run whose agent side
		// said nothing still owes
		// the chat a cause, and an empty cause reads as an ordinary finish. RunEndingIsKnown and the set it reads
		// are here for the same reason the names are - the adapter that reads another language's words needs to
		// tell a name this machine owns from a name it has never heard, and a private list on each side of the
		// pipe is how the two drift apart.
		"RunEndingUndeclaredDeath": true, "RunEndingIsKnown": true, "runEndingNames": true,
		// The name a run wrote inside the request it carried as text joins the same pair: the three layers that act
		// on the ending read it out of the same assistant message - the adapter measures the ending and the name, the
		// centre puts both into the ask it sends the agent, and the interface names the tool in the reader's line
		// (openspec change the-run-reached-for-a-tool-it-was-not-given, added 2026-11-08 after three sessions on this
		// machine wrote a name the harness does not declare).
		"CallAsTextToolName": true, "harnessCallFuncName": true,
		"Event.Kind": true, "Event.Conversation": true, "Event.Run": true,
		"Event.Block": true, "Event.Group": true, "Event.Text": true, "Event.Cause": true,
		"Event.Trace": true, "Event.Provenance": true,
		"Event.Options": true, "Event.AnswerToken": true, "Event.Recommended": true,
		// The stop outcome arrives with emergency-stop-for-runs row 5: a reader's stop has to say which of
		// four things happened, and the bridge that asked for the cut may not hand that fact to an
		// interface as a type of its own — the rendering guard forbids the import edge. It joins the shared
		// vocabulary as a name and a value, and RunStopFact as the four values one notice is worded from
		// (added 2026-11-07).
		"RunStopOutcome": true, "RunStopFact": true,
		"RunStopAcknowledged": true, "RunStopUnacknowledged": true,
		"RunStopNothingInFlight": true, "RunStopRefused": true,
		"RunStopFact.Outcome": true, "RunStopFact.AnswerKept": true,
		"RunStopFact.ParkedQuestions": true, "RunStopFact.Reason": true,
		// A finished tool call joins the shared vocabulary as values and never as a type. The result text
		// travels to the interface unchanged because it is the tool's own saying and this daemon has no
		// business rewording it (Decision 4 of openspec change show-tool-calls-whole-while-they-run);
		// the error flag and the measured duration are values the agent side carried rather than facts
		// this daemon inferred, and ResultKnown is the difference between a call that reported nothing at
		// all and a call still running - a distinction no interface can make from an empty string, and the
		// one that lets the open line say it is running. CallRef is the handle naming which call a block
		// reports: two calls of one tool are the ordinary shape of a run, so without it an interface
		// cannot tell a finished call from an unrelated one of the same name, and cannot put the finished
		// block where the call's own open line already sits (Decision 3 of the same change).
		// (Added 2026-11-10 under the plan this change replaces; the reason they are shared is written
		// here so the next reader does not have to rediscover it.)
		"Block.CallRef": true, "Block.ResultKnown": true, "Block.ResultText": true,
		"Block.ResultIsError": true, "Block.ResultDurationMS": true,
		// ParentCallRef carries the handle of the call that made a call on the block of the call that was
		// made. It is a fact the agent side stated in its own event and not one this daemon inferred: the id of
		// a nested call is this agent's own numbering, so a caller read out of an id would be a guess. An
		// interface needs the handle because it is the only thing that says which block a call made from
		// another call belongs inside; without it the calls a script made stand beside the script's block
		// instead of in it, which is what the reader complained about on 2026-11-18. The reason they are shared
		// is written here so the next reader does not have to rediscover it (openspec change
		// a-call-another-tool-makes-sits-inside-that-call, decision 1 of design.md).
		"Block.ParentCallRef": true,
		// The file an agent asked to have delivered joins the shared vocabulary with agent-sends-a-file-to-the-chat
		// (row 3.1): the ask travels from the agent's session record to the interface on the output bus, and
		// the interface re-checks the file at delivery. FileSendAsk carries the path as the asking side wrote
		// it and the caption it named - values, never a claim that a file exists or arrived, and the reason
		// they are shared is written here so the next reader does not have to rediscover it.
		"FileSend": true, "Event.File": true,
		"FileSendAsk": true, "FileSendAsk.Path": true, "FileSendAsk.Caption": true,
	}
	for _, d := range collectDeclaredNames(t) {
		if !want[d.name] {
			t.Errorf("internal/contract declares %s (%s) at %s, which task 2.1 does not list", d.kind, d.name, d.site)
		}
		want[d.name] = false
	}
	for name, missing := range want {
		if missing {
			t.Errorf("internal/contract is missing %s, which task 2.1 lists", name)
		}
	}
}

func renderLeaks(leaks []foreignLeak) string {
	var b strings.Builder
	for _, l := range leaks {
		fmt.Fprintf(&b, "  %s %s at %s carries %s: %q\n", l.decl.kind, l.decl.name, l.decl.site, l.list, l.word)
	}
	return b.String()
}
