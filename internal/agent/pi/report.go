package pi

import (
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// The reading half of this side: pi's own events in, the core's notices out.
//
// What lives here is the reconstruction of one run — which of pi's incremental pieces belong to one
// block, when a block is finished, which result pairs onto which call, what the turn finally reached —
// because every one of those is a fact about how *this* agent speaks. Decision 17 of design.md is the
// reason the reconstruction sits here rather than being read out of a `map[string]any` by the centre: a
// centre that switched on `ev["type"]` would be reading one implementation's vocabulary through the port
// built to keep that vocabulary out, and row 14.5 of layered-module-architecture is the row that closes
// that hole.
//
// What deliberately stays with the centre, and is therefore *not* decided in these functions: whether a
// piece of thinking reaches a reader at all and how much of it (the detail levels, which are a rule about
// readers, not about pi), how many refusals of terminal chrome are worth naming in the journal (a rule
// about the journal's size), whether a run is a run the reader is watching, and what a reader is owed
// when a run ends without a report. This side reports; that side decides.

// reportEventTypes are the events that say what the agent is doing about its own work rather than what it
// is writing: the two ends of narrowing a context, and the ends of the retries pi runs by itself. Their
// blocks are built by reportBlockFor, which is where this package's report vocabulary lives.
var reportEventTypes = map[string]bool{
	"compaction_start":                  true,
	"compaction_end":                    true,
	"auto_retry_start":                  true,
	"auto_retry_end":                    true,
	"summarization_retry_scheduled":     true,
	"summarization_retry_attempt_start": true,
	"summarization_retry_finished":      true,
}

// runReader is one conversation's reconstruction of what its live agent produced, and the translation
// standing between the agent's events and the centre's door. It is conversation-scoped for the reason
// every other thing here is: a centre holds many conversations, and a reconstruction that mixed two of
// them would interleave two runs' text.
type runReader struct {
	// stream is the run in flight. It is replaced when a new turn begins, because a run's ledger of tool
	// actions and a run's partially written pieces belong to that run alone.
	stream *RunStream

	// shown remembers which one-way records this conversation has already been told about: a status the
	// agent restates every turn is one line to a reader, not a stack of identical messages.
	shown *ShowOnlyReader
}

func newRunReader(publisher agent.StatusPublisher) *runReader {
	return &runReader{shown: NewShowOnlyReaderWithPublisher(publisher)}
}

// RunReader is the exported face of the same reading, for the one caller that is not this package: the
// centre, while it still raises the live agent itself (row 16.1 of layered-module-architecture).
//
// It is a value rather than a package function for the reason runReader is conversation-scoped: the
// reconstruction of a run belongs to one conversation, and a reader shared between two chats would
// interleave two runs' text into one block. The centre raises one per session, hands it the events its
// own subscription receives, and puts the notices it gets back on its bus — which is the same path
// `Launcher` drives through agent.RunNotices, and row 16.2 replaces this one with that.
type RunReader struct {
	inner *runReader
}

// NewRunReader starts the reading of one conversation's live agent.
func NewRunReader() *RunReader {
	return &RunReader{inner: newRunReader(nil)}
}

// NewRunReaderWithStatusDoor starts the same reading with the centre's status door behind it: a status the agent
// side publishes reaches the chat that holds the conversation instead of becoming a message in it.
func NewRunReaderWithStatusDoor(publisher agent.StatusPublisher) *RunReader {
	return &RunReader{inner: newRunReader(publisher)}
}

// Read turns one of this agent's events into the notices it says, in the order it says them. Events this
// reading says nothing about - an event this agent has no notice for - answer no notices at all, and the
// caller is asked to decide nothing about them. A delta inside an unfinished thought is no longer silent:
// it reports the growth of the open block (NoticeThoughtGrows), and the finished block still reports once.
func (r *RunReader) Read(ev map[string]any) []agent.Notice {
	return r.inner.read(ev)
}

// read turns one of the agent's events into the notices it says, in the order it says them. The order is
// the reason this is one method taking one event rather than a channel of decoded pieces: a reader reads
// a run in the order its agent wrote it, and a translation that reordered the pieces would show a
// conclusion before the reasoning that reached it.
func (r *runReader) read(ev map[string]any) []agent.Notice {
	t, _ := ev["type"].(string)
	logRawEvent(t)
	switch {
	case t == "agent_start":
		// A new turn is a new reconstruction, whoever wrote the turn before it.
		r.stream = NewRunStream()
		return []agent.Notice{{Kind: agent.NoticeBegins}}
	case t == "turn_start":
		// One assistant turn opened. The reader's text that this side queued into the run is read at this
		// point (docs/rpc-commands.md of the installed release: after the current turn's tool calls, before
		// the next model request), and the centre keeps the record of how long it waited for the turn.
		return []agent.Notice{{Kind: agent.NoticeTurnBegins}}
	case t == "message_update":
		if r.stream == nil {
			// Words arrived before this side saw a turn begin. Folding them into a reconstruction of
			// nothing would attribute another turn's pieces to this one.
			return nil
		}
		block, ok := r.stream.MessageUpdate(ev)
		if ok {
			copied := block
			return []agent.Notice{{Kind: agent.NoticeWords, Block: &copied}}
		}
		// A delta inside an unfinished thought used to answer nothing at all, and a thought that
		// outlasted the chat's delivery window was invisible for the whole of it (the reader's request
		// of 2026-12-08). The growth of the open block now travels as it arrives: raw text, while the
		// finished block still closes once, at its end marker.
		if growth, growing := r.stream.ThoughtGrowth(ev); growing {
			growing := contract.Block{Kind: contract.BlockThinking, Text: growth}
			return []agent.Notice{{Kind: agent.NoticeThoughtGrows, Block: &growing}}
		}
		return nil
	case t == "tool_execution_start":
		return r.toolBegins(ev)
	case t == "tool_execution_end":
		return r.toolEnds(ev)
	case t == "extension_ui_request":
		return r.uiRequest(ev)
	case t == "agent_end":
		return []agent.Notice{{Kind: agent.NoticeEnds, Ending: endingOf(ev)}}
	case t == "agent_settled":
		return []agent.Notice{{Kind: agent.NoticeSettled}}
	case t == "entry_appended":
		// Row 2.1 of run-ending-policy-belongs-to-the-extension: an entry the agent side appended into the
		// record it keeps. pi writes this event for any such entry, and this extension appends several kinds,
		// so the readings are what decide - the ending statement keeps its door (row 2.1 of that change), and
		// the file send ask of agent-sends-a-file-to-the-chat reads its own entry here; an entry that is
		// neither answers no notice, and the question and its offer keep the doors they already have.
		statement, stated := RunEndingStatementOf(ev)
		if stated {
			return []agent.Notice{{Kind: agent.NoticeEndingStated, Statement: &statement}}
		}
		if ask, ok := FileSendAskOf(ev); ok {
			return []agent.Notice{{Kind: agent.NoticeFileSend, FileAsk: &ask}}
		}
		return nil
	case reportEventTypes[t]:
		block := ReportBlock(ev)
		if block == nil {
			return nil
		}
		return []agent.Notice{{Kind: agent.NoticeReport, Block: block}}
	}
	return nil
}

// toolBegins reports a call the agent started. The ledger is kept at every level, because the count of a
// run's actions is a fact about the run and not about how much of it a reader is shown: the centre that
// shows "ran 3 actions" instead of three lines reads the count, and it counts what these notices carry.
func (r *runReader) toolBegins(ev map[string]any) []agent.Notice {
	action, ok := ToolActionFromEvent(ev)
	if !ok {
		return nil
	}
	r.ensureStream().ToolStarted(action)
	return []agent.Notice{{
		Kind: agent.NoticeToolBegins,
		Block: &contract.Block{
			Kind:          contract.BlockToolCall,
			Text:          FormatToolAction(action),
			ToolName:      action.Name,
			Summary:       action.Summary,
			CallRef:       action.CallID,
			ParentCallRef: action.ParentCallID,
		},
	}}
}

// toolEnds reports a call the agent finished, with its result paired onto it by the identity this agent
// gave the call. A result whose identity no open call carries — a call whose beginning this side never
// saw — is still reported, unpaired: a result nobody attached is not a result nobody saw, and it is not
// handed to a different call of the same tool either.
func (r *runReader) toolEnds(ev map[string]any) []agent.Notice {
	res, ok := ToolResultFromEvent(ev)
	if !ok {
		// An end event naming no tool closes no call this side can speak of.
		return nil
	}
	action, paired := r.ensureStream().ToolFinished(res)
	block := &contract.Block{
		Kind:          contract.BlockToolCall,
		CallRef:       res.CallID,
		ParentCallRef: res.ParentCallID,
		ToolName:      res.Name,
		ResultKnown:   true,
		ResultText:    res.Text,
		ResultIsError: res.IsError,
		// ResultDurationMS travels beside the two handles; see contract.Block for what it measures.
		ResultDurationMS: res.DurationMS,
	}
	if paired {
		// The same words the open line carried, so the reader's draft does not churn under him: the
		// finished block replaces the call it belongs to in the place it already had.
		block.Text = FormatToolAction(action)
		block.ToolName = action.Name
		block.Summary = action.Summary
		if block.ParentCallRef == "" {
			// Who made the call is a fact this side already saw when the call began; an end event that
			// names no caller does not unsay it. This is the caller read off the paired call, not a parent
			// inferred from the shape of an id.
			block.ParentCallRef = action.ParentCallID
		}
	}
	return []agent.Notice{{Kind: agent.NoticeToolEnds, Block: block}}
}

// uiRequest reports what the agent's own side asked its reader to be shown, or names the thing this
// interface cannot carry at all.
//
// The two cases are the whole of row 4.11: a plugin that says something is not a plugin whose reader is
// told nothing, and a plugin that asks for terminal chrome is not a plugin whose request is silently
// dropped. A widget, a window title and an editor buffer stay unshown because RPC has no other form for
// them (docs/rpc-extension-ui.md: custom() returns undefined, onTerminalInput() is a no-op, and the
// footer, header and autocomplete providers are unavailable to an rpc session) — naming that limit is
// this side's job, and what the centre does with the naming is its own.
func (r *runReader) uiRequest(ev map[string]any) []agent.Notice {
	if block := r.shown.Block(ev); block != nil {
		return []agent.Notice{{Kind: agent.NoticeShown, Block: block}}
	}
	method, _ := ev["method"].(string)
	switch method {
	case "setWidget", "setTitle", "set_editor_text":
		return []agent.Notice{{Kind: agent.NoticeUncarryable, AskedFor: method}}
	}
	return nil
}

// ensureStream returns the reconstruction, starting one when an event reached this side before the turn
// that owns it announced itself. A tool that began before the turn said so is still a tool that began.
func (r *runReader) ensureStream() *RunStream {
	if r.stream == nil {
		r.stream = NewRunStream()
	}
	return r.stream
}

// endingOf reads what one turn of pi reached into the core's Ending. Nothing is decided here about
// whether that ending owes a reader anything: the turn that reached no answer words and the turn that
// reached a call it was not given are the same two facts this package has always reported, reported
// apart from the decision about what to do about them.
func endingOf(ev map[string]any) *agent.Ending {
	messages, _ := ev["messages"].([]any)
	answer, stopReason, failure := ExtractAssistantText(messages)
	reached := EndingKind(stopReason, failure, LastAssistantText(messages))
	return &agent.Ending{
		Reached:   reached,
		Stop:      stopReason,
		Answer:    answer,
		Failure:   failure,
		StoppedOn: LastAssistantText(messages),
		Thinking:  ExtractThinking(messages),
		// Whether any of it is an answer is measured on the words a reader would be left with, not on the
		// raw text: Answer travels as it stands because that is what the run is finalised from, and the
		// judgement about what those words are is this side's to make.
		WroteAnswerWords: AnswerWords(answer) != "",
	}
}
