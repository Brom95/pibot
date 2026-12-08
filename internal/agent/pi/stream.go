package pi

import (
	"strings"
	"sync"

	"github.com/brom/pibot/internal/contract"
)

// toolActionSummaryMaxLen bounds how much of a tool action's arguments one
// rendered line carries. It belongs here because it is the rendering of what the
// run did that bounds it, not the centre's decision about whether to show it.
const toolActionSummaryMaxLen = 60

// The two kinds of content pi streams at a run: its reasoning and its answer.
// Both arrive as …_delta pieces closed by an …_end marker.
const (
	streamThinkingKind = "thinking"
	streamAnswerKind   = "answer"
)

// streamBlob is one of the run's content blocks while it accumulates. It is a
// map *value*, not a pointer: a block that its end marker closes before any delta
// arrived — a run interrupted mid-stream — is an absent entry rather than a
// missing object, which is the difference between an empty block and a crash.
type streamBlob struct {
	kind string
	text string
}

// RunStream reconstructs what one run produced between its start and its end: the
// agent's own text as it streams in deltas, and the tool actions it performed.
//
// pi streams thinking and answer text as thinking_delta / text_delta pairs, each
// closed by an …_end marker, keyed by a content index; a block therefore exists
// only once its marker arrives. Tool-call deltas are deliberately not part of this
// reconstruction — a tool action is announced by its own event, and the run's
// blocks interleave in the order their pieces finished, not in the order the
// protocol describes them.
//
// A RunStream decides nothing about what a reader may see: whether a block is
// shown, shortened or collapsed is the centre's decision, made from the values
// this type hands back.
type RunStream struct {
	mu           sync.Mutex
	blobs        map[int]streamBlob
	tools        []ToolAction
	answeredLive bool
	liveAnswer   string
	thoughtLive  bool
}

// NewRunStream starts the reconstruction of one run. A run's stream is not reused
// for the next one.
func NewRunStream() *RunStream {
	return &RunStream{blobs: map[int]streamBlob{}}
}

// MessageUpdate folds one of pi's incremental message events into the run and
// returns the block that event completed, when it completed one. Deltas
// accumulate; only an end marker yields a block, so the run's text arrives in the
// pieces the agent actually finished rather than in fragments. An end marker whose
// deltas never arrived completes nothing.
func (rs *RunStream) MessageUpdate(ev map[string]any) (contract.Block, bool) {
	ame, _ := ev["assistantMessageEvent"].(map[string]any)
	if ame == nil {
		return contract.Block{}, false
	}
	idx := contentIndex(ame["contentIndex"])
	if idx < 0 {
		return contract.Block{}, false
	}
	delta, _ := ame["delta"].(string)
	switch {
	case typeIs(ame["type"], "thinking_delta"):
		rs.ingest(idx, streamThinkingKind, delta)
	case typeIs(ame["type"], "text_delta"):
		rs.ingest(idx, streamAnswerKind, delta)
	case typeIs(ame["type"], "thinking_end"):
		return rs.flush(idx, streamThinkingKind)
	case typeIs(ame["type"], "text_end"):
		return rs.flush(idx, streamAnswerKind)
	}
	return contract.Block{}, false
}

// ingest accumulates one delta into the block its content index names, opening the
// block on first arrival.
func (rs *RunStream) ingest(idx int, kind, delta string) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.blobs == nil {
		rs.blobs = map[int]streamBlob{}
	}
	blob := rs.blobs[idx]
	if blob.kind == "" {
		blob.kind = kind
	}
	blob.text += delta
	rs.blobs[idx] = blob
}

// flush closes the block its content index names and returns it. The block is
// forgotten either way: a run's content index is not reused for a second block, and
// a closed block that reaches nobody still counts as streamed, because a run whose
// reasoning arrived live must not have it appended again at the run's end.
func (rs *RunStream) flush(idx int, kind string) (contract.Block, bool) {
	rs.mu.Lock()
	blob, arrived := rs.blobs[idx]
	delete(rs.blobs, idx)
	text := blob.text
	switch kind {
	case streamAnswerKind:
		rs.answeredLive = true
		// Only a block that carried text is an answer: a marker that arrived with
		// nothing must not erase the answer an earlier block streamed, and it must
		// not become the answer the run is finalised with.
		if trimmed := strings.TrimSpace(text); trimmed != "" {
			rs.liveAnswer = trimmed
		}
	case streamThinkingKind:
		rs.thoughtLive = true
	}
	rs.mu.Unlock()

	if !arrived || strings.TrimSpace(text) == "" {
		return contract.Block{}, false
	}
	switch kind {
	case streamAnswerKind:
		return contract.Block{Kind: contract.BlockAnswer, Text: strings.TrimSpace(text)}, true
	default:
		return contract.Block{Kind: contract.BlockThinking, Text: text}, true
	}
}

// ThoughtGrowth reports the accumulated raw text of the thinking block the event's delta just
// fed, while that block is still open. It answers for a thinking delta only: an end marker closes the
// block and is the finished block's news to carry, a text delta is the answer's growth and stays out of
// this report (the reader scoped the change to thoughts on 2026-12-08), and a delta that left no open
// thinking block holding text answers nothing. The text is raw by the reader's word: the decoration of
// the block is the history's business, and the growth is what a waiting reader is owed meanwhile.
func (rs *RunStream) ThoughtGrowth(ev map[string]any) (string, bool) {
	ame, _ := ev["assistantMessageEvent"].(map[string]any)
	if ame == nil || !typeIs(ame["type"], "thinking_delta") {
		return "", false
	}
	idx := contentIndex(ame["contentIndex"])
	if idx < 0 {
		return "", false
	}
	rs.mu.Lock()
	blob, open := rs.blobs[idx]
	rs.mu.Unlock()
	if !open || blob.kind != streamThinkingKind || strings.TrimSpace(blob.text) == "" {
		return "", false
	}
	return blob.text, true
}

// ToolStarted records one tool action the run performed, in arrival order, so the
// run's tool ledger is the run's own record rather than a counter the centre keeps
// beside it.
func (rs *RunStream) ToolStarted(action ToolAction) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	rs.tools = append(rs.tools, action)
}

// ToolActions returns the run's tool ledger in the order the tools started.
func (rs *RunStream) ToolActions() []ToolAction {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	out := make([]ToolAction, len(rs.tools))
	copy(out, rs.tools)
	return out
}

// ToolCount is how many tool actions the run performed.
func (rs *RunStream) ToolCount() int {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return len(rs.tools)
}

// AnsweredLive reports that the answer reached the reconstruction live, from its
// end marker rather than from the run's final message list. A centre finalising
// the run must not append it a second time.
func (rs *RunStream) AnsweredLive() bool {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return rs.answeredLive
}

// LiveAnswer is the answer text the run streamed, trimmed. It lets a centre carry
// the answer onto the run's outcome even when its own view of the run is not
// available at finalisation time, so a produced answer is never dropped.
func (rs *RunStream) LiveAnswer() string {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return rs.liveAnswer
}

// ThoughtLive reports that reasoning reached the reconstruction live. A centre
// that recovers reasoning from the run's final message list does so only for runs
// whose reasoning never arrived, so reasoning is neither lost nor doubled.
func (rs *RunStream) ThoughtLive() bool {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return rs.thoughtLive
}

// contentIndex reads the content index a streaming event names. JSON numbers
// decode to float64, and an absent or non-numeric index is -1: a piece of a block
// nobody can identify belongs to no block.
func contentIndex(v any) int {
	n, ok := v.(float64)
	if !ok {
		return -1
	}
	return int(n)
}

// typeIs reports whether a decoded JSON field is the given string. The delta kind
// is always a string; naming the check keeps the streaming call sites readable.
func typeIs(v any, want string) bool {
	got, _ := v.(string)
	return got == want
}

// ToolActionFromEvent composes what one tool action of a run is: the tool pi named,
// its arguments as they arrived, and a short summary of those arguments for the
// one line a run's stream carries. A tool event naming no tool names no action.
func ToolActionFromEvent(ev map[string]any) (ToolAction, bool) {
	name, _ := ev["toolName"].(string)
	if name == "" {
		return ToolAction{}, false
	}
	action := ToolAction{Name: name, Raw: RawToolCallJSON(ev["args"])}
	if id, ok := ev["toolCallId"].(string); ok {
		action.CallID = strings.TrimSpace(id)
	}
	// The call that made this one is named by the event and by nothing else: pi assigns a nested call an
	// id of its own ("<caller id>/<n>"), and reading a parent out of that shape would be reading a
	// numbering scheme this adapter does not own.
	if parent, ok := ev["parentToolCallId"].(string); ok {
		action.ParentCallID = strings.TrimSpace(parent)
	}
	if summary := ToolActionSummary(ev["args"], toolActionSummaryMaxLen); summary != "" {
		action.Summary = summary
	}
	return action, true
}
