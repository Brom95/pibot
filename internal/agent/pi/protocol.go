package pi

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// ReaderPrefix marks a message pi receives as text an interface delivered for a
// reader, so the agent can tell a reader's words from its own instructions. The
// marker names the reader and never the transport: the Master decided on 2026-11-04
// (layered-module-architecture row 14.6, dialog token 7, option 1) that a transport
// fact stays with the concrete interface side, so the agent is never told which
// interface its reader arrived on. It is pi-facing knowledge and lives here for that reason: the
// centre hands over text and says who it came from, and this package decides
// how that is written so pi's own command detection keeps working.
const ReaderPrefix = "[reader]"

// AgentFacingMessage composes the message pi is given for one delivered text.
//
// The pi agent's prompt-template and slash-command detection requires the
// message to start with "/". The reader marker breaks that detection, so it
// is kept off the agent-facing message for commands and used only for non-command
// text. Saved attachments are listed by path so the agent can open them: the
// bytes themselves travel through the session's working directory, not the
// message.
func AgentFacingMessage(text string, attachments []string) string {
	message := ""
	if strings.HasPrefix(text, "/") {
		message = text
	} else {
		message = ReaderPrefix + " " + text
	}
	if len(attachments) > 0 {
		message += "\n\nAttachments were saved to these local paths:\n- " + strings.Join(attachments, "\n- ")
	}
	return message
}

// ImagesJSON renders delivered images as pi's image payload objects, returning
// nil when there are none so the command carries no images field content.
func ImagesJSON(images []ImageContent) []map[string]any {
	if len(images) == 0 {
		return nil
	}
	converted := make([]map[string]any, 0, len(images))
	for _, img := range images {
		converted = append(converted, map[string]any{"type": img.Type, "data": img.Data, "mimeType": img.MimeType})
	}
	return converted
}

// PromptCommand builds pi's prompt command for one composed message and its
// images. It is the only place the prompt wire shape is written.
func PromptCommand(message string, images []ImageContent) map[string]any {
	return map[string]any{
		"type":    "prompt",
		"message": message,
		"images":  ImagesJSON(images),
	}
}

// SteerCommand builds pi's steer command for one composed message and its images: the command that
// hands text to a run that is already going. It is the only place the steer wire shape is written.
//
// docs/rpc-commands.md:46-66 documents the frame (type, message, optional images) and the answer
// ({"disposition": "queued"|"handled"}), and it names the boundary the text waits for: "delivered after
// the current assistant turn finishes executing its tool calls, before the next LLM call". Row 1.1 of
// reader-text-steers-the-run measured exactly that on this machine on 2026-11-07: a steer written 4.4 s
// into a run became model-visible 16.5 s later, at the turn boundary, while the run itself went on.
//
// The same page states the limit that makes this a separate builder rather than a flag on PromptCommand:
// "Skill commands and prompt templates are expanded. Extension commands are not allowed (use prompt
// instead)." A reader's slash command therefore never travels this way - the caller decides that, and
// TestTheSteerCommandCarriesNoExtensionCommandAndNoPromptTemplate holds this builder to carrying nothing
// but the reader's own text.
// SteeringModeCommand is pi's set_steering_mode frame, which says how many of the messages waiting in
// its steering queue enter at one boundary. pi's own default is one-at-a-time (docs/settings.md of the
// installed release), so a reader who speaks twice while one step is still going would have his second
// text wait for a boundary after the first; docs/rpc-commands.md describes the boundary as the point
// where the current turn's tool calls have finished and the next model request has not been made.
func SteeringModeCommand(mode string) map[string]any {
	return map[string]any{"type": "set_steering_mode", "mode": mode}
}

func SteerCommand(message string, images []ImageContent) map[string]any {
	return map[string]any{
		"type":    "steer",
		"message": message,
		"images":  ImagesJSON(images),
	}
}

// ReportBlock decodes a pi CLI mid-run status event into a report block, or returns nil when the
// event carries nothing a reader needs. Compaction, retries and summarization attempts are pi's own
// machinery surfacing as events: the adapter names which of them happened and carries the values pi
// itself gave (an attempt number, a reason, the error text it produced), and it spells no sentence.
// The words belong to the interface that shows the report, so the same event reaching a second
// interface is worded again there instead of carrying this one's wording along - which is what
// TestThePiAdapterNamesTheReportConceptAndCarriesNoSentence holds, and TestNoReadersSentenceIsSpelledInTheAgentAdapter
// keeps spelled out of this package.
func ReportBlock(ev map[string]any) *contract.Block {
	t, _ := ev["type"].(string)
	info, named := reportConcept(t, ev)
	if !named {
		return nil
	}
	return &contract.Block{Kind: contract.BlockReport, Report: info}
}

// reportConcept maps pi's private event name onto the universal report concept and the values that
// concept carries. The event name stops here: nothing downstream is allowed to know pi spelled it
// that way. An event no reader is told about yields false rather than an empty report, because a
// block with no concept behind it would reach an interface as an empty line. The attempt number is
// zero when pi named none, and the detail is the agent's own value - a compaction reason, an error
// text - passed through rather than reworded.
func reportConcept(t string, ev map[string]any) (contract.ReportInfo, bool) {
	switch t {
	case "compaction_start":
		reason, _ := ev["reason"].(string)
		return contract.ReportInfo{Kind: contract.ReportContextCompacting, Detail: reason}, true
	case "compaction_end":
		return compactionEnding(ev)
	case "auto_retry_start":
		attempt := 0
		if n, isN := ev["attempt"].(float64); isN {
			attempt = int(n)
		}
		errText, _ := ev["errorMessage"].(string)
		return contract.ReportInfo{Kind: contract.ReportStepRetryStarted, Attempt: attempt, Detail: errText}, true
	case "auto_retry_end":
		return contract.ReportInfo{Kind: contract.ReportStepRetryFinished}, true
	case "summarization_retry_scheduled":
		return contract.ReportInfo{Kind: contract.ReportSummaryRetryScheduled}, true
	case "summarization_retry_attempt_start":
		return contract.ReportInfo{Kind: contract.ReportSummaryRetryStarted}, true
	case "summarization_retry_finished":
		return contract.ReportInfo{Kind: contract.ReportSummaryRetryFinished}, true
	}
	return contract.ReportInfo{}, false
}

// compactionEnding names how a compaction ended, from what pi wrote in its end event, and it is
// the only place the tense of a compaction is decided. pi says the stage on two events and never
// in words a reader sees: compaction_start carries a reason, compaction_end carries the outcome.
// The outcome fields are pi's own (dist/core/agent-session.js:2341, :2355, :2468, :2627, :2644
// read in the installed build): `aborted` true means the compaction was cancelled, and pi sets it
// for a reader's stop and for an extension that refused the narrowing; `errorMessage` non-empty
// means it failed and holds the text pi itself composed ("Compaction failed: ...", "Auto-compaction
// failed: ..."); `result` present means the summary is in the context. The three are what pi's own
// interface branches on in the same order, so this branch order is pi's, not a guess.
//
// An end event carrying none of them is named nothing, and false says so: a report of a completion
// the agent never announced would be this daemon claiming a narrowing it did not measure.
//
// `will_retry` decides nothing here. pi sets it when it is going to run the turn again on the
// narrower context, and that continuation opens its own start event and ends with its own end
// event, which will speak for itself. Reading the flag as a stage would tell the reader about a
// second compaction that had not begun.
func compactionEnding(ev map[string]any) (contract.ReportInfo, bool) {
	reason, _ := ev["reason"].(string)
	if aborted, _ := ev["aborted"].(bool); aborted {
		return contract.ReportInfo{Kind: contract.ReportContextCompactionCancelled, Detail: reason}, true
	}
	if msg, _ := ev["errorMessage"].(string); strings.TrimSpace(msg) != "" {
		return contract.ReportInfo{Kind: contract.ReportContextCompactionFailed, Detail: msg}, true
	}
	if result, _ := ev["result"].(map[string]any); result != nil {
		return contract.ReportInfo{Kind: contract.ReportContextCompacted, Detail: reason}, true
	}
	return contract.ReportInfo{}, false
}

// ToolAction describes one tool invocation pi performed during a run. It is what
// decoding a pi tool event yields, before any layer decides whether a reader sees
// it or how it is rendered.
type ToolAction struct {
	// CallID is pi's id for this call. The bridge pairs a finished call with the call it
	// closes by this id and by no other means: pi documents the same rule
	// ("Use toolCallId to correlate the lifecycle", docs/json.md of the installed bundle).
	// It is empty for an event that carried none.
	CallID string
	// Name is the tool name, e.g. "read", "edit", "bash".
	Name string
	// Summary is a short human-readable hint about what was acted on, when
	// available (for example a file path or command). It may be empty.
	Summary string
	// Raw carries the full raw tool-call payload (JSON) for the tool action,
	// when the arguments are known. It is surfaced verbatim in the stream so the
	// chat sees the complete tool call, not just a human-friendly hint.
	Raw string
	// ParentCallID is pi's id for the call that made this one, when another call made it: the id the
	// calling tool was running under when this call began. pi names it on the same event as the call
	// itself ("parentToolCallId"; dist/core/nested-tool-calls.js of the installed 1.5.2 bundle emits it
	// on every tool_execution_* event of a call made through ctx.executeTool, which is how a codemode
	// script reaches the other tools). It is read out of that field and never inferred from the shape of
	// CallID: "<parent>/<n>" is pi's own numbering, and a parent read from a spelling is a parent guessed.
	// Empty for a call the agent asked for, and for an event that named none.
	ParentCallID string
	// Result is the finished call that closed this action, once the run reported one.
	// It stays nil while the call is open, and it is set only by the pairing in
	// tool_result.go - never by the tool name.
	Result *ToolResult
}

// FormatToolAction renders one tool call the way the reader is owed to see it: the tool's name and,
// under it, every argument the call carried.
//
// This adapter used to speak about a call instead of carrying it: it picked the first argument out of
// a fixed list of names it recognises, flattened the whitespace inside it, cut it at 120 runes, and
// for a program the agent had written it put the names of the tools that program mentions in place of
// the program. Measured on 2026-11-10, that is what a run looked like from the outside: a line about
// each call, none of it checkable, and a call whose argument was a script indistinguishable in the
// chat from a call that had merely mentioned scripts. The reader asked for the call itself
// (openspec change show-tool-calls-whole-while-they-run, Decision 1), and this function is where that
// ask lands: nothing here chooses what the reader may see of an argument.
func FormatToolAction(a ToolAction) string {
	args := ToolCallArguments(a.Raw)
	if args == "" {
		return a.Name
	}
	return a.Name + "\n" + args
}

// ToolCallArguments speaks every argument a tool call carried, one named line each, in the one order
// this adapter always speaks them in.
//
// The order is settled by the wire rather than chosen here: handleLine decodes a protocol line into a
// map (internal/agent/pi/client.go), so the order the agent typed the keys in is gone before anything
// here sees the call, and RawToolCallJSON writes the arguments back out in the order encoding/json
// gives a map - sorted by key. That order is stable, which is what the reader can be promised: the
// same call shown twice, once open and once finished, does not read as two different calls.
//
// A string value is carried as it is, newlines and all: a program the agent wrote has to read as a
// program. A value that is not a string is spoken by walking into it, so an object or a list never
// reaches the reader as JSON with escaped line breaks inside it - see argumentLines. Arguments that are
// not a JSON object at all travel as the text they are: a shape this adapter cannot take apart is still
// a shape the reader can read.
func ToolCallArguments(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if !json.Valid([]byte(trimmed)) {
		return trimmed
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(trimmed), &fields); err != nil {
		return trimmed
	}
	if len(fields) == 0 {
		return ""
	}
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	lines := make([]string, 0, len(names))
	for _, name := range names {
		lines = append(lines, argumentLines(name, fields[name])...)
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// argumentLines says one argument's value in the words the call itself used, over as many lines as the
// value needs. Text stays text. An object or a list is spoken by walking into it and naming each part on
// a line of its own (`edits[1].newText =`, and the text under it), because the JSON that carried such a
// value cannot be read by a person: inside a JSON string every line break of the agent's program arrives
// as the two characters `\` and `n` (measured in chat 123456789 on 2026-11-10, on the `edit` call the
// reader answered about: «падают экранирования, так не читаемо»). The walk leaves nothing out - every
// leaf of the value gets its own named line, and an empty object or list says it is empty rather than
// vanishing. Items of a list are counted from 1, which is how a reader counts them, in the order the
// call carried them.
//
// A value carrying line breaks of its own gets the line of its name closed with ` =` and its text begins
// on the next line, blank line after: the reader sees where the text stops without the bridge inventing a
// quoting style that the agent's program would then have to be read through.
func argumentLines(path string, v any) []string {
	switch t := v.(type) {
	case map[string]any:
		if len(t) == 0 {
			return []string{path + " = {}"}
		}
		keys := make([]string, 0, len(t))
		for key := range t {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		lines := make([]string, 0, len(keys))
		for _, key := range keys {
			lines = append(lines, argumentLines(path+"."+key, t[key])...)
		}
		return lines
	case []any:
		if len(t) == 0 {
			return []string{path + " = []"}
		}
		lines := make([]string, 0, len(t))
		for i, item := range t {
			lines = append(lines, argumentLines(fmt.Sprintf("%s[%d]", path, i+1), item)...)
		}
		return lines
	case string:
		if t == "" {
			return []string{path + ` = ""`}
		}
		if strings.ContainsAny(t, "\n\r") {
			return []string{path + " =", t, ""}
		}
		return []string{path + " = " + t}
	default:
		return []string{path + " = " + scalarValue(t)}
	}
}

// scalarValue says a number, a truth value or null in the JSON that described it, which is the words the
// call itself used for it. The bridge never substitutes its own description of a value - that is the
// decision this file reversed on 2026-11-10, and the reason the hint helpers it used to have are gone.
func scalarValue(v any) string {
	if v == nil {
		return "null"
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(encoded)
}

// RawToolCallJSON renders tool arguments as a compact JSON string carrying the
// full raw tool-call payload for the stream. It returns "" when no arguments are
// available so callers fall back to the human-readable summary.
func RawToolCallJSON(args any) string {
	if args == nil {
		return ""
	}
	data, err := json.Marshal(args)
	if err != nil {
		return ""
	}
	raw := string(data)
	if raw == "null" || raw == "" {
		return ""
	}
	return raw
}

// ToolActionSummary extracts a short human-readable hint from tool arguments by
// checking a prioritized list of common argument keys and returning the first
// non-empty value, truncated to maxLen runes. It returns "" when nothing fits.
func ToolActionSummary(args any, maxLen int) string {
	m, ok := args.(map[string]any)
	if !ok {
		return ""
	}
	keys := []string{"path", "file", "filePath", "command", "cmd", "query", "pattern", "name", "url", "id"}
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		if s := ConciseArgValue(v, maxLen); s != "" {
			return s
		}
	}
	return ""
}

// ConciseArgValue renders a tool argument value as a short string. Strings are
// truncated to maxLen runes; scalars are formatted directly; complex values are
// JSON-encoded and then truncated. Empty results collapse to "".
func ConciseArgValue(v any, maxLen int) string {
	var s string
	switch t := v.(type) {
	case string:
		s = t
	case bool:
		s = strconv.FormatBool(t)
	case float64:
		s = strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		s = strconv.Itoa(t)
	case nil:
		return ""
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		s = string(b)
	}
	s = strings.TrimSpace(s)
	if maxLen > 0 && len([]rune(s)) > maxLen {
		r := []rune(s)
		s = string(r[:maxLen])
	}
	return s
}

// ExtractAssistantText decodes pi's agent_end messages into the run's answer
// text, the assistant's own stop reason and an error message when one was
// recorded. It reads pi's assistant-message shape — role, stopReason,
// errorMessage and content blocks — and nothing else.
func ExtractAssistantText(messages []any) (string, string, string) {
	var lastText string
	stopReason := ""
	var errMsg string
	for _, mRaw := range messages {
		m, ok := mRaw.(map[string]any)
		if !ok {
			continue
		}
		role, _ := m["role"].(string)
		if role != "assistant" {
			continue
		}
		sr, _ := m["stopReason"].(string)
		stopReason = sr
		if em, ok := m["errorMessage"].(string); ok {
			errMsg = em
		}
		content, ok := m["content"].([]any)
		if !ok {
			continue
		}
		for _, cRaw := range content {
			c, ok := cRaw.(map[string]any)
			if !ok {
				continue
			}
			if t, ok := c["type"].(string); ok && t == "text" {
				if ts, ok := c["text"].(string); ok {
					lastText += ts
				}
			}
		}
	}
	return lastText, stopReason, errMsg
}

// ExtractThinking concatenates every thinking block of the run's assistant
// messages into a single string, preserving order. It returns "" when the run
// produced no thinking.
func ExtractThinking(messages []any) string {
	var b strings.Builder
	for _, mRaw := range messages {
		m, ok := mRaw.(map[string]any)
		if !ok {
			continue
		}
		content, ok := m["content"].([]any)
		if !ok {
			continue
		}
		for _, cRaw := range content {
			c, ok := cRaw.(map[string]any)
			if !ok {
				continue
			}
			if c["type"] != "thinking" {
				continue
			}
			if txt, ok := c["thinking"].(string); ok && txt != "" {
				if b.Len() > 0 {
					b.WriteString("\n\n")
				}
				b.WriteString(txt)
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// answerToolCallBlocks matches the tool-call markup the harness puts in the assistant text when the model
// routes calls through text: an opened block runs to its closing tag, or to the end of the text when the
// run was cut in the middle of the call. The shapes are the ones measured in the live journal of 2026-11-03
// (the run_end text of draft 4 at 16:08:22, draft 6 at 16:15:41 and draft 7 at 16:17:45 started with it).
var answerToolCallBlocks = regexp.MustCompile(`(?s)<(?:tool_call|tool_result|antml:tool_call|antml:function_calls?)\b.*?(?:</(?:tool_call|tool_result|antml:tool_call|antml:function_calls?)>|$)`)
var answerToolCallFragments = regexp.MustCompile(`(?m)^\s*</?(?:function|parameter|invoke|antml:[a-z_]+|tool_call|tool_result)\b.*$`)

// AnswerWords returns the words a run actually wrote for the reader. Tool-call markup is machinery, not
// prose, and an outcome line of this bridge is not the answer of the run either: a run must not be counted
// as answered by the notice that says it wrote nothing.
func AnswerWords(text string) string {
	out := answerToolCallBlocks.ReplaceAllString(text, "")
	out = answerToolCallFragments.ReplaceAllString(out, "")
	kept := make([]string, 0, 4)
	for _, line := range strings.Split(out, "\n") {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "🏁") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

// ClosingAsk is what the bridge hands the agent when a run ended the way a finished run ends and the
// on 2026-11-03). It travels through the agent follow-up queue, so pi delivers it when the agent has no
// more tool calls, and it is a request for words rather than for more work: the sentence says no tool
// call, because an agent that answers the ask with another call is how a run comes to close on working
// blocks - which is the defect rows 12.1 and 12.3 record the reader complaining about.
const ClosingAsk = "You finished the run without a final message for the reader. Did you really finish it? If the work is not finished, finish it now; if it is finished, write the final message the reader is waiting for."

// RebootNotice is what the agent of a session is told at the start of the bridge, unconditionally, for
// every conversation the centre remembers with a working session. It is not about a cut run - that is
// RestartNotice, which the bridge carries in front of the next reader prompt when its own records say a
// restart cut one - and it is the sentence the Master asked for on 2026-11-03 («При старте менеджера
// ВСЕГДА поднимается экземпляр последней рабочей сессии и в чат с ней всегда отправляется "You were
// rebooted. Now you can continue your work if you needed"»): the new process says who it is and hands the
// choice of continuing back to the agent, which is the only party that knows whether the work was left
// unfinished. Nothing of it is written to the chat.
//
// The second half, added 2026-11-12 at the reader's word, sends the woken agent to the one reading that says where
// the work stood - the machine's rules file names it, and the bridge stays project-agnostic - and bans the failure
// a woken run commits most often: doing again a step some commit already proves. The turns are not mentioned here,
// because at a reboot they are not lost: the new process reads the same session file whole. Where they are lost is
// a compaction, and that boundary has its own pointer (change after-a-compaction-names-where-the-turns-are).
const RebootNotice = "You were rebooted: a new process of the bridge is reading this session. You can continue your work now if you had work left; if the work was finished, write the final message the reader is waiting for. Before taking any of it back up, read where you stood: the machine's rules file names the one reading that says it. A step that a commit and a closed task already prove is not done a second time."

// ClosingAskCommand carries the closing ask to the agent process as a prompt, and naming that choice here
// is the point. docs/rpc-commands.md says a follow_up is "processed after the agent finishes", so an ask
// sent as a follow_up is not delivered to a session that just finished its turn: the journal of 2026-11-03
// measured the lateness exactly - the ask fired at 16:21:29, the reader had the outcome line at 16:21:33,
// and the agent read the ask only at the start of the next turn, opened by the reader at 16:22:23. A prompt
// opens the turn the ask is meant to open, and it travels the same door a reader message travels.
func ClosingAskCommand(message string) map[string]any {
	return map[string]any{"type": "prompt", "message": message}
}

// RestartNotice is carried into a session whose run a daemon restart cut (row 12.7). The reason it has
// to be said out loud is pi's own storage rule (docs/message-types.md): a partial assistant message
// carries stopReason "pending", and Pi does not persist pending assistant messages in the session
// JSONL - so a session reopened after the daemon died contains nothing about the turn the restart cut,
// and the agent resumes as if nothing had happened.
const RestartNotice = agent.HarnessPromptTag + " The bridge restarted your process while this session was working. The turn that was cut is not in your record: re-read the files and the state you need before continuing."

// SelfWakeNotice is the prompt the bridge hands a session whose own process ended by an accepted
// self-restart ask. It differs from RebootNotice in who moved: there the bridge's process was replaced and
// every conversation was woken, and here one agent host ended itself while the bridge kept serving, so the
// waking is one conversation's and the ask that caused it is the reader's own tap. The measured act of
// 2026-11-14 20:42:05 shows what happens without it: the run had settled, the host ended, and the
// conversation sat silent for 2 min 45 s until the reader wrote «с моей точки зрения ты просто завис».
//
// It is a prompt rather than a notice carried onto another message, because there is no other message: at a
// self-restart the conversation's work is what is unfinished, and the reader is not going to type "continue".
const SelfWakeNotice = agent.HarnessPromptTag + " You ended yourself: the reader's tap was accepted, this session's host shut down at its run's settle, and the bridge is waking you back up. Nothing else moved - the bridge's process, its unit and every other chat are the processes they were. One line to the chat naming this wake-up and what was reloaded is owed before the work resumes, and then continue where you stopped: the machine's rules file names the one reading that says where the work stood. A step that a commit and a closed task already prove is not done a second time."

// SelfWakeNoticeWithAsk carries the ask the marker held - the reader's own words, written by the process that
// ended - in front of the agent that is being woken. The ask is not reworded here: it is what the reader said,
// and it is the reason the wake-up happened, so it travels as it was written. An empty ask leaves the notice
// standing alone.
func SelfWakeNoticeWithAsk(ask string) string {
	named := strings.TrimSpace(ask)
	if named == "" {
		return SelfWakeNotice
	}
	return SelfWakeNotice + " The ask that marker carries, in the words it was written in: " + named
}

// StartNextSessionNotice frames the command one run ordered for the session that comes after it (row 4.3 of
// bridge-doors-and-session-handoff). Two things are fixed here and neither is the command: the frame begins with
// this bridge tag, because the extension on the other side of the pipe has only that to tell a run the bridge
// opened from one the reader opened (agent.HarnessPromptTag, row 3.4 of work-resumes-on-the-readers-word), and
// the ordered words travel exactly as the run wrote them - they are its own decision about what its successor
// should begin with, and rewording them here would put this package words of the run. The sentence names the
// session that ordered the act, so the fresh process can say where its first instruction came from.
func StartNextSessionNotice(command string, orderedFrom string) string {
	named := strings.TrimSpace(orderedFrom)
	if named == "" {
		return agent.HarnessPromptTag + " The session that ended ordered this session to begin with its work, in the words it wrote: " + command
	}
	return agent.HarnessPromptTag + " The session " + named + " ended and ordered this session to begin with its work, in the words it wrote: " + command
}

// CarryRestartNotice puts the restart notice in front of a message the agent is about to receive, and
// reports whether it could be carried. It refuses to glue itself onto a message that starts with "/":
// AgentFacingMessage keeps such a message unprefixed so pi's own slash-command detection keeps working,
// and a notice that broke a command would be worse than no notice. Refused is not dropped - the caller
// keeps the notice owed until some other agent message can carry it.
func CarryRestartNotice(message string) (string, bool) {
	if strings.HasPrefix(message, "/") {
		return message, false
	}
	return RestartNotice + "\n" + message, true
}

// LastAssistantText returns the text of the last assistant message only, and "" when the run wrote none.
//
// ExtractAssistantText concatenates the text of every assistant message the run wrote, which is what the
// answer needs and the wrong thing to measure an ending on: a run that wrote words three turns ago and
// ended with a tool request the harness never took reports those words as its ending, and every reader of
// that ending then sees an ordinary finish. Measured 2026-11-09 on three such endings - 18:56:56 and
// 19:24:05 carried stop="stop" kind="" while a one-message run at 18:17:38, with nothing but the request
// in it, carried kind="call_not_executed" for the same shape.
func LastAssistantText(messages []any) string {
	last := ""
	for _, mRaw := range messages {
		m, ok := mRaw.(map[string]any)
		if !ok {
			continue
		}
		if role, _ := m["role"].(string); role != "assistant" {
			continue
		}
		var text string
		if content, ok := m["content"].([]any); ok {
			for _, cRaw := range content {
				c, ok := cRaw.(map[string]any)
				if !ok {
					continue
				}
				if t, ok := c["type"].(string); ok && t == "text" {
					if ts, ok := c["text"].(string); ok {
						text += ts
					}
				}
			}
		}
		last = text
	}
	return last
}

// EndedWithNoWords reports the one ending row 12.6 is about: the agent finished its turn on its own,
// reported no error, and left no text. The stop-reason spellings are pi's own ("stop", "end_turn")
// widened to the ones the bridge classification already accepts, and "toolUse"/"length"/"aborted"/"error"
// are deliberately excluded: those endings are not the agent having nothing to say - a run the reader
// stopped, an interrupted run and an errored run are each given their own handling.
func EndedWithNoWords(stopReason, errMsg, text string) bool {
	if errMsg != "" || AnswerWords(text) != "" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(stopReason)) {
	case "stop", "end_turn", "end", "completed", "finalized", "eos", "":
		return true
	}
	return false
}

// EndingNoWords and EndingCallAsText name the two endings the bridge can tell apart from the record it
// received, and both are endings the agent reached on its own with no answer words. Row 12.6 established
// the first one. The second one is measured on 2026-11-05: the turn at 08:08:20 and the turn at 08:14:39
// each closed with the assistant text holding the tool-call markup and nothing else, and pi executed
// nothing for either of them and reported no error. Telling an agent that wrote a call that it finished
// the run is how manager and agent come to disagree about the same ending, which is what the Master
// reported at 08:15:11 (Telegram message 18822).
const (
	EndingNoWords    = contract.RunEndingWithoutAnswerWords
	EndingCallAsText = contract.RunEndingCallNotExecuted
	// EndingAborted names the ending the centre cannot tell from an ordinary error by text alone: the
	// run was cut by a signal. pi spells the stop reason "aborted" - the spelling EndedWithNoWords
	// already excludes - and it is measured before the error field is consulted, because on this
	// ending pi writes its own abort sentence into that field.
	EndingAborted = contract.RunEndingAborted
)

// CutRunEnding names the ending that EndingKind deliberately leaves unnamed: a run stopped mid-work by a
// signal. The two vocabularies stay apart on purpose. EndingKind answers "does this run owe the reader its
// final words", and for a cut run the answer is no - it owes a resume instead (rows 1.2 and 2.1 of
// openspec/changes/a-cut-run-comes-back-on-its-own) - while the cut still has to be nameable for the centre
// to decide what to say and what to retry. pi spells the stop reason "aborted"; its abort sentence arrives
// in the error field and is not consulted here, because a model failure reaches the same field.
func CutRunEnding(stopReason, text string) string {
	if strings.ToLower(strings.TrimSpace(stopReason)) != "aborted" {
		return ""
	}
	if AnswerWords(text) != "" {
		return ""
	}
	return EndingAborted
}

// EndingCarriesCallAsText reports the ending whose whole assistant text is tool-call markup. The rule is
// the one row 12.9 already applies to answer words: the markup is removed, and a run that wrote anything
// else beside it is not this ending.
func EndingCarriesCallAsText(text string) bool {
	if AnswerWords(text) != "" {
		return false
	}
	return answerToolCallBlocks.MatchString(text) || answerToolCallFragments.MatchString(text)
}

// EndingKind reports which closing ending an event carries, or an empty string for an ending the closing
// ask does not belong to at all. It is EndedWithNoWords split into the two cases it was already telling
// apart, so the centre can ask about the cause instead of asserting a finish it did not measure. The
// stop-reason exclusions of EndedWithNoWords are kept unchanged: a run the reader stopped, an interrupted
// run and an errored run each have their own handling.
func EndingKind(stopReason, errMsg, text string) string {
	if errMsg != "" || AnswerWords(text) != "" {
		return ""
	}
	if EndingCarriesCallAsText(text) {
		return EndingCallAsText
	}
	switch strings.ToLower(strings.TrimSpace(stopReason)) {
	case "stop", "end_turn", "end", "completed", "finalized", "eos", "":
		return EndingNoWords
	}
	return ""
}

// ClosingAskForUnexecutedCall is what the bridge hands the agent for the ending whose call never ran. It
// says what the bridge measured and what the agent can still do about it, and it does not claim the run
// finished.
const closingAskUnexecutedHead = "Your last message carried a tool call written as text, and the bridge did not execute that call. The run is not finished, and the reader has no answer."

// ClosingAskForUnexecutedCall is the ask for that ending when the text carried no readable tool name. The
// form is then the only thing the bridge can point at, and this is the sentence that points at it.
const ClosingAskForUnexecutedCall = closingAskUnexecutedHead + " Re-issue the call in the form this harness takes calls, or write the final message the reader is waiting for."

// ClosingAskForUnexecutedCallNamed is the same ask once the bridge has read the name out of the text. The
// form is not what failed then: every case measured on 2026-11-08 wrote readable markup and asked for a tool
// this harness does not declare - read, tools.write, code, codecode_mode - and an agent told to re-issue the
// call re-issued that same name, seventeen messages of it in one session. So this sentence names the name
// and says what is wrong with it.
func ClosingAskForUnexecutedCallNamed(name string) string {
	if strings.TrimSpace(name) == "" {
		return ClosingAskForUnexecutedCall
	}
	// What to do instead is where the two shapes part. A name of the tools_<inner> shape is not a tool the
	// agent made up: it is how a codemode script addresses a tool, and on 2026-11-09 four calls in one session
	// were written that way at the top level (tools_bash, tools_write) and each cost a closing ask, because the
	// sentence only said the name was unknown and left the agent to rediscover the script form.
	what := "call a tool this session does declare, or write the final message the reader is waiting for."
	if inner := nestedToolScriptName(name); inner != "" {
		if codemodeCarriesToolName(inner) {
			what = "a tool of that shape is reached from inside a codemode script, as tools." + inner + "({ ... }), not as a call of its own; or write the final message the reader is waiting for."
		} else {
			// The shape says how a script addresses a tool; it says nothing about whether a tool of that inner
			// name is one a script declares. Measured 2026-11-18: the one-underscore strip kept a second underscore
			// and offered tools._read, a call the harness does not have, and the run wrote the same call three times
			// in one session. What a script can call is answered by the readings inside the script, so the ask points
			// at them rather than inventing a form.
			what = "the shape is how a codemode script addresses a tool, but this bridge knows no script that declares one of that inner name; what a script can call is answered from inside the script by searchTools, describeTool or ALL_TOOLS. Or write the final message the reader is waiting for."
		}
	} else if codemodeCarriesToolName(name) {
		what = "this run works in codemode only, and a tool of that name is reached from inside a codemode script, as tools." + name + "({ ... }); or write the final message the reader is waiting for."
	}
	return closingAskUnexecutedHead + " It asked for a tool named '" + name + "' and this session declares no tool of that name, so writing the request again ends the same way: " + what
}

// nestedToolScriptName strips the tools prefix and the underscores a codemode script puts in front of a
// nested tool's name, and says so only for that shape: tools_write -> write, tools_bash -> bash, and - measured
// 2026-11-18 in a session of this project, three calls written as text in one run - tools__read -> read. The
// underscores after the prefix are part of the shape, not part of the name: keeping one offered the agent
// tools._read, a form that exists nowhere, and the run wrote the call again. Anything without an underscore
// after the prefix, an empty inner name, or an invented name like code_mode_note, gets no claim about a form.
func nestedToolScriptName(name string) string {
	const prefix = "tools"
	trimmed := strings.TrimSpace(name)
	if !strings.HasPrefix(trimmed, prefix) {
		return ""
	}
	rest := trimmed[len(prefix):]
	inner := strings.TrimLeft(rest, "_")
	if inner == rest || inner == "" || strings.ContainsAny(inner, " \t\"'") {
		return ""
	}
	return inner
}

// codemodeCarriesToolName says whether the harness itself owns a tool of this name, which is what lets the
// ask name the mode the run works in instead of only the name that failed. Measured on 2026-11-18 in one
// session record: four endings of this kind, two of them among the last 60 calls, every one asking for a
// bare read, and each of them wrote the name again, because the sentence before this one said only that no
// tool of that name is declared. An invented name is not on this list and takes no claim about a mode, and
// that is what row 1.2 holds.
func codemodeCarriesToolName(name string) bool {
	switch strings.TrimSpace(name) {
	case "read", "write", "edit", "bash":
		return true
	}
	return false
}

// ClosingAskFor chooses the sentence the bridge sends from the ending kind it measured. The no-words
// sentence is the one row 12.6 records as the Master own and is not reworded here.
func ClosingAskFor(kind string) string {
	return ClosingAskWithToolName(kind, "")
}

// ClosingAskWithToolName is ClosingAskFor once the bridge knows which tool the run wrote inside its text. It
// is the door the name travels through: a caller that read the text passes the name, a caller that did not
// passes the empty string and gets the sentence as it was worded before.
func ClosingAskWithToolName(kind, name string) string {
	if kind == EndingCallAsText {
		return ClosingAskForUnexecutedCallNamed(name)
	}
	return ClosingAsk
}

// ClosingAskAfterRestart is the closing ask as a process that started after the ending speaks it.
// ClosingAskFor is spoken in the moment of an ending, by the bridge that stood in it; a bridge that finds the
// ending later has to say where the sentence comes from, or an agent whose turn was never interrupted reads
// an unmarked ask as its own live work being stopped. The reboot sentence stays in front: that a new process
// is reading the session is a fact the agent must hold either way (docs/message-types.md: a reopened session
// keeps its history and keeps nothing of a turn a restart cut).
//
// An ending the closing ask does not belong to is answered with no sentence at all, so the one place that
// decides which endings owe a report stays EndingKind, and a centre asking this question never decides it.
func ClosingAskAfterRestart(kind, name string) string {
	if kind == "" {
		return ""
	}
	return RebootNotice + " This bridge read the end of your record while it woke your session, and this is what the record says about the turn that ended there: " + ClosingAskWithToolName(kind, name)
}
