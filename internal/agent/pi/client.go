package pi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/brom/pibot/internal/agent"
)

// The five facts a wait on one harness can reach are declared once, in internal/agent, in the words
// the centre acts on. What sits below are bindings over those declarations, not a second set of
// them: an adapter raising one spelling and a centre matching another is two dialects of one fact,
// and Decision 19 group 3 of layered-module-architecture is what closes the hole ("the core's
// identities, plus the refusal names on RunResult and CutVerdict, which is what lets the centre
// decide about replacing without matching an implementation's error text").
//
// Each binding wraps rather than names the core value bare, and the reason is the journal: a line
// about a pi says "pi", so the sentence a reader of the journal finds stays what it was, while
// errors.Is answers through the wrapper to the identity the core matches on. That is the whole of
// it — no policy lives in these five lines, and a call that raises one of them cannot answer a
// question the core did not ask.
var ErrStopped = fmt.Errorf("pi client stopped: %w", agent.ErrHarnessStopped)

// ErrRPCTimeout ends a read of a live pi that answered nothing inside its own short bound. It is
// kept apart from the three causes above for the reason Manager raises it: a quick read that came
// back late says the process is not answering, which is not evidence about a long send still
// inside the agent's work.
var ErrRPCTimeout = fmt.Errorf("pi rpc timeout: %w", agent.ErrReadUnanswered)

// ErrProcessGone ends a request that was waiting on a pi process which has exited. The
// response it awaited can never arrive, so nothing may keep the caller waiting for it:
// telegram-bridge promises «a process-exited error to the caller instead of blocking
// until the request timeout» ("Detect agent process death").
var ErrProcessGone = fmt.Errorf("pi process exited while the request was waiting: %w", agent.ErrHarnessGone)

// ErrAwaitingCeiling ends a wait that was classified as ending only when the work ends
// (SendAwaiting) after awaitingCeiling passed without the work ending. It is the backstop
// against a model request that never answers, not a statement that the agent took too long:
// the error carries what was being awaited, so the reason survives to whoever logs it.
var ErrAwaitingCeiling = fmt.Errorf("pi long wait gave up: %w", agent.ErrGaveUpWaiting)

// ErrCutUnacknowledged ends a cut that went out and never came back: the bridge asked the agent to
// end the run it was running, and the agent never said the session had gone idle. It is not a read
// that arrived late and it is not a borrow of the RPC ceiling — measured on pi 1.5.0, an `abort`
// answers only once the session is idle, so a cut that answers nothing is a run the agent will not
// end (research.md of `emergency-stop-for-runs`, case E: 93 s of silence after the cut frame, the
// session still `isStreaming: true`). The caller who named the bound decides what to do with the
// fact; this error only refuses to let the silence pass for a stop.
//
// It is the core's own identity named here, because this cut is that fact and nothing else: the
// centre reads `agent.ErrCutUnacknowledged` off `RunDriver.CutTurn`, and an adapter that raised a
// private twin of it would have the centre matching a word instead of a fact.
var ErrCutUnacknowledged = agent.ErrCutUnacknowledged

// loopReplyCeiling bounds a command pi answers from its event loop — a read of state, a
// model or thinking selection, a command list — where the answer is due between two events
// and a silence really does mean the client is not working. It is not a policy about how long
// the agent may work: a prompt is not in this window at all, because its response arrives when
// preflight ends, and preflight is where a context compaction happens. Long generations
// (reasoning, tool loops, compaction) routinely exceed 120s — measured on this machine, one
// model call went 193s without a line, and a tool's block was followed 1480s later by its end.
// The ceiling was raised from 30s for that reason. A wait of the agent's kind belongs to
// SendAwaiting, where the sender states a bound that fits the work it is asking for.
const loopReplyCeiling = 120 * time.Second

// AwaitingBound is what a sender states when it asks for a wait that ends only when the work
// ends. It is a type to make a call site readable — SendAwaiting(ctx, cmd, why, pi.Minutes(30))
// — and nothing more: a bound nobody can state at the call is a bound nobody can test.
type AwaitingBound time.Duration

func (b AwaitingBound) duration() time.Duration { return time.Duration(b) }

// Minutes is the shorthand a production call site writes its bound in; a test writes its own
// in milliseconds and finishes in milliseconds.
func Minutes(n int) AwaitingBound { return AwaitingBound(time.Duration(n) * time.Minute) }

// Milliseconds is the same shorthand for the layer that mocks time instead of waiting for it.
func Milliseconds(n int) AwaitingBound { return AwaitingBound(time.Duration(n) * time.Millisecond) }

type ImageContent struct {
	Type     string `json:"type"`
	Data     string `json:"data"`
	MimeType string `json:"mimeType"`
}

type RpcResponse struct {
	ID      string         `json:"id"`
	Type    string         `json:"type"`
	Command string         `json:"command"`
	Success bool           `json:"success"`
	Data    map[string]any `json:"data"`
	Error   string         `json:"error"`
}

// rpcReply is one answer handed to a waiting Send: either pi's response, or the reason
// the wait ended without one. A nil resp with a nil err is a bug, not a third state.
type rpcReply struct {
	resp *RpcResponse
	err  error
}

type Client struct {
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	stdout    io.Reader
	stderr    io.Writer
	nextID    int
	mu        sync.Mutex
	pending   map[string]chan rpcReply
	listeners []func(map[string]any)
	stopped   bool
	// framesRead counts the protocol lines this client has read from the process, and exited says the
	// process is gone. A raise that gives up reports both, because a timeout says different things when
	// nothing came back, when something else came back, and when the process is no longer there.
	framesRead int
	exited     bool
	// onExit, when set, runs once the underlying pi process has exited.
	onExit func()
	// dialogHost, when set, receives a question the agent asked its reader and returns the
	// answer the reader gave. Without it this daemon answers nothing, and the asking side keeps its own
	// fallback: a question is not silently invented.
	dialogHost agent.DialogHost
	// dialogs are the questions this bridge has put in front of the reader and not answered yet,
	// in the order they were asked. The cut needs them: an `abort` cannot interrupt a run that is
	// blocked waiting for `extension_ui_response` (research.md of `emergency-stop-for-runs`, case E),
	// so a cut that does not name the request the run waits on is not a cut. Guarded by mu.
	dialogs []dialogEntry
}

// dialogEntry is one question of the agent's this bridge is carrying: the identity pi asked it on,
// and what has happened to it since.
type dialogEntry struct {
	id    string
	stage dialogStage
}

// dialogStage is where one of the agent's questions stands between this bridge and its reader.
type dialogStage int

const (
	// dialogAsked is the question handed to the reader and not answered: the agent's run is parked
	// on it, and that is the state `abort` cannot interrupt.
	dialogAsked dialogStage = iota
	// dialogCut is the question this bridge released as part of a cut. It is no longer outstanding:
	// the agent has been told the wait is over, and a second frame for the same identity would be a
	// second answer to one question.
	dialogCut
)

// NewSilentClient builds a Client with no pi behind it: it holds the state a
// client has before any process is attached to it, so a request goes out to
// nothing and comes back only when the caller's own deadline gives up. A wedged
// or dead client is a state a live conversation really passes through, so the
// adapter offers the shape openly instead of letting a test reach into the
// struct's internals to rebuild it.
func NewSilentClient() *Client {
	return &Client{pending: map[string]chan rpcReply{}, listeners: []func(map[string]any){}}
}

// piCommand composes the process pi is started as. "--mode rpc" is the adapter's
// own requirement — it is what makes the protocol speak — and never a caller's
// choice, so it comes before any arguments the caller supplied. A cliPath ending
// in .js is a pi checkout run through node, which is how that install is laid
// out: node is resolved and the script becomes the first argument. The working
// directory is the project the conversation works in.
// stderrTailBytes bounds what the adapter keeps of the child's error stream for the answer that
// reports the process gone. It is the number the change what-an-extension-writes-arrives-in-the-journal
// wrote down: enough of a dying process to read, never a growing buffer.
const stderrTailBytes = 4 << 10

// stderrSink is where the child's error stream goes, and it does two jobs with one writer. Every line
// is handed to the daemon's own log the moment it arrives - an extension in this repository speaks
// through console.error, and a healthy process that never exits is exactly where that line is worth
// reading and exactly when nothing dumps a buffer - and the tail of the stream is kept for the message
// that reports the process gone.
//
// Before this existed the stream went into a plain bytes.Buffer that nothing read (measured
// 2026-11-09: grep for the field answers its two assignments and no read), so every one-line message
// the extensions write - the OpenSpec pointer's block and its pass, user-ask's refusals, pi's own loader
// complaints - was discarded.
type stderrSink struct {
	mu      sync.Mutex
	tail    []byte // the last stderrTailBytes of the stream, for the exit answer
	pending []byte // a line the child has not finished writing yet
	// pidOf names the process whose stream this is. It is a function because os/exec knows the pid only
	// once the child started, and Stderr has to be wired before that; a line can only be written by a
	// process that exists, so asking at write time is both race-free and always numbered.
	pidOf func() int
}

func newStderrSink(pidOf func() int) *stderrSink { return &stderrSink{pidOf: pidOf} }

// label is the prefix every line carries: the stream is the pi process own, and the daemon may run
// several of them at once.
func (s *stderrSink) label() string {
	if s.pidOf == nil {
		return "pi stderr"
	}
	return "pi stderr pid=" + strconv.Itoa(s.pidOf())
}

func (s *stderrSink) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.mu.Lock()
	s.tail = append(s.tail, p...)
	if over := len(s.tail) - stderrTailBytes; over > 0 {
		s.tail = append(s.tail[:0], s.tail[over:]...)
	}
	s.pending = append(s.pending, p...)
	var lines []string
	for {
		i := bytes.IndexByte(s.pending, '\n')
		if i < 0 {
			break
		}
		line := strings.TrimRight(string(s.pending[:i]), "\r")
		s.pending = s.pending[i+1:]
		if line != "" {
			lines = append(lines, line)
		}
	}
	s.mu.Unlock()
	// Logged outside the lock: log.Printf re-enters the sink's own writer when a test points the
	// logger at a buffer, and a lock held across that call would be the adapter deadlocking itself.
	label := s.label()
	for _, line := range lines {
		log.Printf("pibot: %s: %s", label, line)
	}
	return len(p), nil
}

// flushStderrTail logs a line the child ended without a newline. The process is gone, so nothing is
// coming to complete it, and a message lost to a missing newline is the same defect this sink fixes.
func (s *stderrSink) flushStderrTail() {
	s.mu.Lock()
	line := strings.TrimRight(string(s.pending), "\r \n")
	s.pending = s.pending[:0]
	s.mu.Unlock()
	if line != "" {
		log.Printf("pibot: %s: %s", s.label(), line)
	}
}

// StderrTail is the kept tail of the child's error stream, for the message that reports the process
// gone. It is capped at stderrTailBytes and it is the raw bytes, newlines included.
func (s *stderrSink) StderrTail() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return string(s.tail)
}

// piCommand builds the process line for one agent process. A configured `.js` bundle is read by the
// node the environment names: the adapter used to fall back to one absolute node address written in the
// source, which is the same defect this change removes for the CLI - a location belonging to one machine
// compiled into a product meant to run on any. Without a node on the search path the attempt is refused
// naming both the program and the path it searched, rather than trying an address that cannot exist here.
func piCommand(ctx context.Context, cliPath string, args []string, cwd string) (*exec.Cmd, error) {
	if cliPath == "" {
		cliPath = DefaultCLIName
	}
	exe := cliPath
	argv := append([]string{"--mode", "rpc"}, args...)
	if strings.HasSuffix(cliPath, ".js") {
		nodePath, err := exec.LookPath("node")
		if err != nil || nodePath == "" {
			return nil, fmt.Errorf("the agent CLI %q is a JavaScript bundle and needs node on the search path; none was found (PATH=%s)", cliPath, os.Getenv("PATH"))
		}
		exe = nodePath
		argv = append([]string{cliPath}, argv...)
	}
	cmd := exec.CommandContext(ctx, exe, argv...)
	cmd.Dir = cwd
	// The adapter owns the processes its child starts, not only the child itself. An agent that
	// spawns a tool or a server of its own leaves those descendants in the child's process group, and a
	// daemon that kills only the direct child hands them to the supervisor: measured live, a ripwire
	// process outlived the session process that started it and was killed by systemd at the end of the
	// stop job rather than by the process that created it.
	//
	// Setpgid makes the child the leader of a group that contains exactly the adapter's subtree, which
	// is what makes a signal to the group safe - it cannot reach the daemon, because the daemon is not
	// in it - and what makes Cancel reach everything the child started. Without Setpgid the child sits
	// in the daemon's own group, and a group signal would be a self-kill.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
	// Bounded on purpose: a child that ignores the shutdown signal is terminated by os.Process.Kill
	// after this delay rather than holding the process open (os/exec, Cmd.WaitDelay).
	cmd.WaitDelay = 2 * time.Second
	return cmd, nil
}

func Start(ctx context.Context, cliPath string, args []string, cwd string) (*Client, error) {
	c := &Client{
		pending:   map[string]chan rpcReply{},
		listeners: []func(map[string]any){},
	}
	cmd, err := piCommand(ctx, cliPath, args, cwd)
	if err != nil {
		return nil, err
	}
	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	// The child's error stream is drained as it arrives, not kept for a dump nobody reads. Stderr is
	// wired before Start, because exec.Cmd builds the pipe there; the pid is asked for at write time,
	// and every line names the process because the daemon may carry several session processes at once.
	stderr := newStderrSink(func() int {
		if cmd.Process == nil {
			return -1
		}
		return cmd.Process.Pid
	})
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c.cmd = cmd
	c.stdin = stdinPipe
	c.stdout = stdout
	c.stderr = stderr
	go c.readLoop(stdout)
	go func() {
		_ = cmd.Wait()
		// Whatever the child left without a trailing newline dies with it unless this drains it; the
		// tail stays available to the owner through StderrTail for the exit answer.
		stderr.flushStderrTail()
		// The record that the process is gone names the process and stops there, and it is written only
		// when the child actually spoke, so a quiet process leaves no line behind. The tail of the stream
		// is not printed into this line: every complete line of it was already logged as it arrived
		// (stderrSink.Write), the owner reads the kept bytes through StderrTail, and journald splits a
		// multi-line write at its newlines - so re-printing the tail made one extension line stand twice
		// in the daemon journal, the copies after the first arriving without the daemon's prefix and
		// without a stamp, which read as a second writer of the same sentence. Measured over an accepted
		// self-restart act (row 6.11) and removed here (row 6.12 of
		// the-bridge-says-everything-in-english-and-says-less-on-a-restart).
		if strings.TrimSpace(stderr.StderrTail()) != "" {
			log.Printf("pibot: %s ended", stderr.label())
		}
		// The process is gone, so no response line can ever arrive for a request still waiting
		// on it. Release those senders first, with the identity that says so, and only then tell
		// the owner that the process ended — that order is what lets Manager::onProcessExit find a
		// session whose senders have already been answered.
		c.releasePending(ErrProcessGone)
		c.mu.Lock()
		c.exited = true
		fn := c.onExit
		c.mu.Unlock()
		if fn != nil {
			fn()
		}
	}()
	return c, nil
}

func (c *Client) readLoop(r io.Reader) {
	reader := bufio.NewReader(r)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			c.handleLine(line)
		}
		if err != nil {
			return
		}
	}
}

// DeliverLine hands one protocol line to the client exactly as the read loop
// would. A response resolves the request it carries and anything else reaches the
// subscribers, so a caller can exercise what its own wiring does with pi's events
// — the routing of an event into a conversation, or what happens when a client
// stops answering — without spawning pi and without reaching into the client's
// fields from another package.
func (c *Client) DeliverLine(line string) { c.handleLine(line) }

func (c *Client) handleLine(line string) {
	line = strings.TrimRight(line, "\r\n")
	if strings.TrimSpace(line) == "" {
		return
	}
	c.mu.Lock()
	c.framesRead++
	c.mu.Unlock()
	var raw map[string]any
	if err := json.Unmarshal([]byte(line), &raw); err != nil {
		return
	}
	if t, ok := raw["type"].(string); ok && t == "response" {
		id, _ := raw["id"].(string)
		ch, ok := c.takePending(id)
		if ok {
			resp := &RpcResponse{
				ID:      id,
				Type:    "response",
				Command: toString(raw["command"]),
				Success: true,
				Data:    map[string]any{},
			}
			if v, ok := raw["success"].(bool); ok {
				resp.Success = v
			}
			if v, ok := raw["data"].(map[string]any); ok && v != nil {
				resp.Data = v
			}
			if v, ok := raw["error"].(string); ok {
				resp.Error = v
			}
			ch <- rpcReply{resp: resp}
		}
		return
	}
	if t, ok := raw["type"].(string); ok && t == "extension_ui_request" {
		c.dispatchDialog(raw)
		return
	}
	c.mu.Lock()
	listeners := make([]func(map[string]any), len(c.listeners))
	copy(listeners, c.listeners)
	c.mu.Unlock()
	for _, l := range listeners {
		l(raw)
	}
}

func (c *Client) takePending(id string) (chan rpcReply, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch, ok := c.pending[id]
	if ok {
		delete(c.pending, id)
		return ch, true
	}
	return nil, false
}

func (c *Client) Subscribe(fn func(map[string]any)) func() {
	c.mu.Lock()
	c.listeners = append(c.listeners, fn)
	c.mu.Unlock()
	unsub := func() {
		c.mu.Lock()
		listeners := c.listeners
		if len(listeners) > 0 {
			listeners = listeners[1:]
		}
		c.listeners = listeners
		c.mu.Unlock()
	}
	return unsub
}

// StderrTail is the last bytes the child wrote to its error stream, kept by the sink that drains it.
// It is what the message reporting a process gone carries, so a death and the lines the process left
// behind stay in one record instead of one of them being lost with the buffer.
func (c *Client) StderrTail() string {
	c.mu.Lock()
	w := c.stderr
	c.mu.Unlock()
	if sink, ok := w.(*stderrSink); ok && sink != nil {
		return sink.StderrTail()
	}
	return ""
}

func (c *Client) SetOnExit(fn func()) {
	c.mu.Lock()
	c.onExit = fn
	c.mu.Unlock()
}

func (c *Client) Stop(ctx context.Context) error {
	c.mu.Lock()
	c.stopped = true
	c.mu.Unlock()
	if c.cmd != nil && c.cmd.Process != nil {
		// Ask the group to end first. What the child started belongs to this adapter, and the child can
		// close it itself: pi answers SIGTERM by killing the detached processes it tracks and disposing
		// its runtime (rpc-mode.js:275-287, :585-595), which is how its MCP servers - each started in a
		// group of its own, measured 2026-11-04: ripwire pgid 2775389, duckdu pgid 2775390 - reach the
		// end. A SIGKILL straight away skips that handler and leaves them for the supervisor, which is
		// the shape row 13.5 measured as "Killing process ... (ripwire) with signal SIGKILL" on every stop
		// job. The direct kill stays as the fallback for a child with no group of its own.
		endChildGroup(c.cmd.Process.Pid, retireChildGrace)
	}
	// A client being retired answers nothing more, so a sender must not be left waiting for an
	// answer from it either: the send that is in flight learns the client is stopped now, rather
	// than waiting out rpcTimeout to learn it.
	c.releasePending(ErrStopped)
	return nil
}

// releasePending hands every request still waiting on pi the reason it will never be answered.
// It drains the map under the lock, so it is safe to call more than once and from more than one
// place — a response line racing the release resolves exactly one of the two, because
// takePending removes the entry. Each channel is buffered at 1, so the sweep never blocks.
// isStopped reports whether this client is being retired. A retired client has no process left to
// read an answer, so nothing writes to it any more — and that is true of the reader's tap arriving
// a minute after a stop as much as of a request asked after the fact.
func (c *Client) isStopped() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stopped
}

func (c *Client) releasePending(err error) {
	c.mu.Lock()
	waiters := make([]chan rpcReply, 0, len(c.pending))
	for id, ch := range c.pending {
		delete(c.pending, id)
		waiters = append(waiters, ch)
	}
	c.mu.Unlock()
	for _, ch := range waiters {
		ch <- rpcReply{err: err}
	}
}

// endChildGroup ends a started child and asks its group to end with it, giving the child the grace it
// needs to close the processes it spawned. A child that ignores the ask gets the hard signal, and a
// child with no group of its own gets the direct kill. The grace is a parameter rather than a constant
// because the two callers mean different things by it: a retiring client gives the child its measured
// window (retireChildGrace), while a cut that is out of options has only the room it took back from its
// own ceiling (cutValveEscalation).
func endChildGroup(pid int, grace time.Duration) {
	if err := syscall.Kill(-pid, syscall.SIGTERM); err != nil {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
	const poll = 100 * time.Millisecond
	for waited := time.Duration(0); waited < grace; waited += poll {
		if syscall.Kill(pid, 0) != nil {
			return
		}
		time.Sleep(poll)
	}
	if syscall.Kill(pid, 0) != nil {
		return
	}
	if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}

// Send sends a command pi answers from its event loop and waits for that answer within
// rpcTimeout. A command whose response is the end of a piece of work — a prompt, a manual
// compaction — is not this kind and goes through SendAwaiting.
func (c *Client) Send(ctx context.Context, command map[string]any) (*RpcResponse, error) {
	quick := loopReplyCeiling
	return c.awaitReply(ctx, command, quick, ErrRPCTimeout, "")
}

// SendAwaiting sends a command whose response is the end of a wait rather than a read, and
// waits for the work to end: a prompt (the response arrives when preflight ends, and
// preflight is where an automatic context compaction happens) or a manual compaction (the
// response is the summary itself). Such a wait is not measured by loopReplyCeiling, because
// the agent working is not a client failing — the journal of one day here shows a model call
// silent for 193s and a tool block followed 1480s later by its end.
//
// `ceiling` is the sender's own: the sender is the layer that knows what it asked the agent to
// do, so the state of pi is not something the adapter guesses at a fixed number, and a test
// states its bound in milliseconds rather than sitting through a production one. It is a
// backstop, never a measurement of honest work: reaching it returns ErrAwaitingCeiling carrying
// `why`, and reports a wait given up, not a piece of work finished. The response, the caller's
// context, or the process ending close the wait (releasePending) whatever the number says.
func (c *Client) SendAwaiting(ctx context.Context, command map[string]any, why string, ceiling AwaitingBound) (*RpcResponse, error) {
	return c.awaitReply(ctx, command, ceiling.duration(), ErrAwaitingCeiling, why)
}

// awaitReply is the one wait both classes share: write the request, then let the response
// resolve it, the ceiling fire, the caller's context end, or the process go away. The
// ceiling and the error it returns are the caller's, so each class carries its own reason
// and the code below cannot invent a third.
//
// The two halves are separate because the cut has to put a frame between them: `abort` has to be
// outstanding before the frame that releases a dialog goes out, and a cut that cannot do that is
// not a cut (see Cut).
func (c *Client) awaitReply(ctx context.Context, command map[string]any, ceiling time.Duration, ceilingErr error, why string) (*RpcResponse, error) {
	_, ch, err := c.sendFrame(command)
	if err != nil {
		return nil, err
	}
	return c.awaitFrame(ctx, ch, ceiling, ceilingErr, why)
}

// sendFrame writes one request to the agent and opens the channel its answer will arrive on. It
// returns the id the request went out on and that channel; a caller that only waits hands both
// straight to awaitFrame, and a caller with more frames to write in between keeps them.
func (c *Client) sendFrame(command map[string]any) (string, chan rpcReply, error) {
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return "", nil, ErrStopped
	}
	id := fmt.Sprintf("req_%d", c.nextID)
	c.nextID++
	full := map[string]any{"id": id}
	for k, v := range command {
		full[k] = v
	}
	full["id"] = id
	data, err := json.Marshal(full)
	if err != nil {
		c.mu.Unlock()
		return "", nil, err
	}
	if c.stopped {
		c.mu.Unlock()
		return "", nil, ErrStopped
	}
	ch := make(chan rpcReply, 1)
	c.pending[id] = ch
	c.mu.Unlock()
	if c.stdin != nil {
		if w, ok := c.stdin.(io.Writer); ok {
			_, _ = w.Write(append(data, '\n'))
		}
	}
	return id, ch, nil
}

// awaitFrame waits for the answer to a request already written: the response, the ceiling firing,
// the caller's context ending, or the process going away (releasePending).
func (c *Client) awaitFrame(ctx context.Context, ch chan rpcReply, ceiling time.Duration, ceilingErr error, why string) (*RpcResponse, error) {
	ctxTimeout, cancel := context.WithTimeout(ctx, ceiling)
	defer cancel()
	select {
	case reply := <-ch:
		return reply.resp, reply.err
	case <-ctxTimeout.Done():
		if ctx.Err() != nil {
			// The caller gave up before the bound its class was given, and the two classes read that
			// differently on purpose. A read the adapter bounds got no answer inside the window the
			// caller allowed, which is the client failing to answer: the timeout identity is kept and
			// the caller's reason is joined to it, so the bridge still replaces a client that answers
			// nothing in the time it was given. A wait on the agent's own work is not the client's
			// failure at all — a prompt's answer arrives when preflight ends, and a preflight can be a
			// context compaction — so the caller's reason comes back alone, and a client that is merely
			// working is never replaced by it.
			if why == "" {
				return nil, fmt.Errorf("%w: %w", ceilingErr, ctx.Err())
			}
			return nil, ctx.Err()
		}
		if why == "" {
			return nil, ceilingErr
		}
		return nil, fmt.Errorf("%w: %s", ceilingErr, why)
	}
}

func (c *Client) Data(ctx context.Context, command map[string]any) (map[string]any, error) {
	resp, err := c.Send(ctx, command)
	if err != nil {
		return nil, err
	}
	if !resp.Success {
		return nil, fmt.Errorf("pi rpc error: %s", resp.Error)
	}
	return resp.Data, nil
}

// Prompt asks the agent to work, and the answer arrives when preflight ends — which is why the
// caller states how long it will wait for that answer: a preflight can be an automatic context
// compaction. Nothing in this package picks the number.
func (c *Client) Prompt(ctx context.Context, message string, images []ImageContent, ceiling AwaitingBound) (*RpcResponse, error) {
	command := map[string]any{"type": "prompt", "message": message}
	if len(images) > 0 {
		converted := make([]map[string]any, 0, len(images))
		for _, img := range images {
			converted = append(converted, map[string]any{"type": img.Type, "data": img.Data, "mimeType": img.MimeType})
		}
		command["images"] = converted
	}
	return c.SendAwaiting(ctx, command, "prompt preflight", ceiling)
}

func (c *Client) Abort(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "abort"})
}

// Cut ends the run the agent is running and, in the same breath, answers the question its run is
// parked on. The order of the two frames is the mechanism, not a detail — measured on the pi this
// machine carries (1.5.0), and quoted frame by frame in `research.md` of `emergency-stop-for-runs`:
//
//   - a run blocked in a dialog answers no `abort` at all: the cut frame went in, pi emitted nothing
//     for 93 s and stayed `isStreaming: true`. That is the live wedge of 2026-11-06 07:09–07:13,
//     4 min 18.7 s of standing still, and this bridge reaches that state through its own question
//     surface more than through any other;
//   - the same cancellation written while an `abort` is already outstanding ends the tool, the run
//     and the session in 6 ms;
//   - the same cancellation written with no `abort` outstanding is not a cut. The tool returns, the
//     run continues, and the model reads the cancellation as the reader having answered — it wrote a
//     turn with a thinking block and no text, and settled `aborted: false`, an ending that owes the
//     reader a report. A reader who stops a run must not be made to look like a reader who answered.
//
// So `abort` goes out first, the cancellations of the questions still outstanding follow it, and the
// answer is awaited within `ceiling` — the bound of whoever asked for the cut, not the read ceiling
// of this package. Reaching that bound returns ErrCutUnacknowledged, which is a fact about the run
// rather than a read that came back late, and `why` says who asked.
// retireChildGrace is how long a retiring client lets its child close the processes the child itself
// started. pi answers SIGTERM by killing the detached processes it tracks (rpc-mode.js:275-287,
// :585-595) - its MCP servers each live in a group of their own (measured 2026-11-04: ripwire pgid
// 2775389, duckdu pgid 2775390) - and skipping that handler is what row 13.5 measured as
// "Killing process ... (ripwire) with signal SIGKILL" on every stop job.
const retireChildGrace = 3 * time.Second

// cutValveEscalation is the room a cut keeps back from its own ceiling for the last resort: when the
// agent never acknowledges the end-of-turn request, the process this client owns is ended, and the ask
// to close it has to be made and finished inside the ceiling the caller named rather than added onto it.
// Two seconds is that room: enough for a pi that answers SIGTERM to go, and short enough that a reader
// waiting on a stop notice cannot feel it.
const cutValveEscalation = 2 * time.Second

// Cut ends a run the only way pi can end one: the abort frame first, then the cancellation of every
// question the run is parked in, then the wait for the agent's own end of work. The ceiling the caller
// names covers all of it - including the valve, whose room is taken out of the ceiling rather than
// added to it, so a cut given thirty seconds answers inside thirty seconds whatever it ends up doing.
//
// `valve` is not this client's decision to make. Whether a process may be ended for not answering is a
// fact about the conversation above it - a session mid-compaction holds eleven minutes of local work that
// nothing can resume (AGENTS.md), and killing that is not what a reader's stop asks for - so the caller
// says whether the valve is open and this client only carries it out.
func (c *Client) Cut(ctx context.Context, why string, ceiling AwaitingBound, valve bool) error {
	// Marked before the abort is written, so a reader tapping between the two frames cannot have
	// their answer written to a question this cut is already releasing. A request that never left
	// this client leaves the questions as they were: nothing was cut, so nothing was answered.
	ids := c.markDialogsCut()
	_, ch, err := c.sendFrame(map[string]any{"type": "abort"})
	if err != nil {
		c.unmarkDialogsCut(ids)
		return err
	}
	for _, dialogID := range ids {
		c.cancelDialog(dialogID)
	}
	// The ceiling covers both halves, so the room is taken back from it rather than added to it: the
	// acknowledgement gets the ceiling less what the valve may need, and a ceiling too small to hold the
	// full room shrinks the room rather than the promise - a caller who hands over milliseconds is
	// testing the shape of the wait, and both halves of a millisecond ceiling still get to be waited on.
	room := cutValveEscalation
	if half := ceiling.duration() / 2; room > half {
		room = half
	}
	resp, err := c.awaitFrame(ctx, ch, ceiling.duration()-room, ErrCutUnacknowledged, why)
	if errors.Is(err, ErrCutUnacknowledged) && valve {
		// The agent had its whole bound and did not say the run ended. Leaving the process standing is
		// what the reader's stop was meant to stop: the run is parked in a state where pi cannot end it,
		// and the next thing this bridge can do about it is end what it owns.
		if c.killUnresponsive(room) {
			// The fact the reader's chat is shown does not change: the agent never said the run ended, and a
			// kill this bridge performed does not put words in its mouth. What the journal gains is that the
			// process this bridge owns really was ended.
			return fmt.Errorf("%w; the process this bridge owns for this conversation was ended: %s", ErrCutUnacknowledged, why)
		}
	}
	if err != nil {
		return err
	}
	if !resp.Success {
		return fmt.Errorf("pibot: the agent refused the cut: %s", resp.Error)
	}
	return nil
}

// killUnresponsive is the valve's arm. It ends the process this client owns, in the direction a stop
// goes: the group is asked first, because the child's own shutdown handler is what closes the processes
// it spawned (see Stop), and the hard signal is only for a child that ignored the ask. Nothing else is
// touched - another conversation's session holds a client of its own, with a group of its own, and it
// does not learn that this one was cut.
func (c *Client) killUnresponsive(escalation time.Duration) (ended bool) {
	c.mu.Lock()
	pid := 0
	if c.cmd != nil && c.cmd.Process != nil {
		pid = c.cmd.Process.Pid
	}
	// A client whose process had to be ended answers nothing more, and the difference between that and
	// a retirement is a reason in a log line, not a rule about what may still be written to it. A client
	// with no process is not being retired by this door, so it is not marked as one either.
	c.stopped = pid != 0
	c.mu.Unlock()
	if pid == 0 {
		// Nothing owned, so nothing ended - and the cut says exactly that rather than claiming a kill
		// this bridge did not perform.
		return false
	}
	endChildGroup(pid, escalation)
	return true
}

func (c *Client) GetState(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "get_state"})
}

// SessionInfo returns the current session file path and id via get_state.
// new_session only returns {cancelled}, so the reference must be captured here.
// ChannelState says what the channel to this client's process produced and whether that process is still
// there: how many protocol lines were read, whether the process exited, and the tail of its error stream.
// A raise that gives up reports it, because three different failures - a process that is gone, a process
// that says nothing, and a process that says something other than the reply asked for - all arrive at the
// caller as the same timeout.
func (c *Client) ChannelState() (framesRead int, exited bool, stderrTail string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tail := ""
	if sink, ok := c.stderr.(*stderrSink); ok && sink != nil {
		tail = strings.TrimSpace(sink.StderrTail())
	}
	return c.framesRead, c.exited || c.stopped, tail
}

func (c *Client) SessionInfo(ctx context.Context) (sessionPath string, sessionID string, err error) {
	resp, err := c.GetState(ctx)
	if err != nil {
		return "", "", err
	}
	return ParseSessionInfo(resp)
}

// parseSessionInfo extracts the session file path and id from a get_state response.
func ParseSessionInfo(resp *RpcResponse) (string, string, error) {
	if !resp.Success {
		return "", "", fmt.Errorf("pi get_state failed: %s", resp.Error)
	}
	var sessionPath, sessionID string
	if resp.Data != nil {
		if v, ok := resp.Data["sessionFile"].(string); ok {
			sessionPath = v
		}
		if v, ok := resp.Data["sessionId"].(string); ok {
			sessionID = v
		}
	}
	return sessionPath, sessionID, nil
}

// Compact asks pi for a summary of the context and waits for the summary itself, so the sender
// states the bound it will give it.
func (c *Client) Compact(ctx context.Context, customInstructions string, ceiling AwaitingBound) (*RpcResponse, error) {
	command := map[string]any{"type": "compact"}
	if customInstructions != "" {
		command["customInstructions"] = customInstructions
	}
	return c.SendAwaiting(ctx, command, "compaction", ceiling)
}

func (c *Client) NewSession(ctx context.Context, parentSession string) (*RpcResponse, error) {
	command := map[string]any{"type": "new_session"}
	if parentSession != "" {
		command["parentSession"] = parentSession
	}
	return c.Send(ctx, command)
}

func (c *Client) GetCommands(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "get_commands"})
}

func (c *Client) SetModel(ctx context.Context, provider string, modelId string) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "set_model", "provider": provider, "modelId": modelId})
}

func (c *Client) GetAvailableModels(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "get_available_models"})
}

func (c *Client) SetThinkingLevel(ctx context.Context, level string) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "set_thinking_level", "level": level})
}

func (c *Client) GetAvailableThinkingLevels(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "get_available_thinking_levels"})
}

func (c *Client) SetSteeringMode(ctx context.Context, mode string) (*RpcResponse, error) {
	return c.Send(ctx, SteeringModeCommand(mode))
}

func (c *Client) SetFollowUpMode(ctx context.Context, mode string) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "set_follow_up_mode", "mode": mode})
}

func (c *Client) SetAutoCompaction(ctx context.Context, enabled bool) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "set_auto_compaction", "enabled": enabled})
}

func (c *Client) SetAutoRetry(ctx context.Context, enabled bool) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "set_auto_retry", "enabled": enabled})
}

func (c *Client) AbortRetry(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "abort_retry"})
}

func (c *Client) Bash(ctx context.Context, command string) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "bash", "command": command})
}

func (c *Client) AbortBash(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "abort_bash"})
}

func (c *Client) GetSessionStats(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "get_session_stats"})
}

func (c *Client) ExportHTML(ctx context.Context, outputPath string) (*RpcResponse, error) {
	command := map[string]any{"type": "export_html", "outputPath": outputPath}
	return c.Send(ctx, command)
}

func (c *Client) SwitchSession(ctx context.Context, sessionPath string) (*RpcResponse, error) {
	command := map[string]any{"type": "switch_session", "sessionPath": sessionPath}
	return c.Send(ctx, command)
}

func (c *Client) Fork(ctx context.Context, entryId string) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "fork", "entryId": entryId})
}

func (c *Client) Clone(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "clone"})
}

func (c *Client) GetForkMessages(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "get_fork_messages"})
}

func (c *Client) GetEntries(ctx context.Context, since string) (*RpcResponse, error) {
	command := map[string]any{"type": "get_entries"}
	if since != "" {
		command["since"] = since
	}
	return c.Send(ctx, command)
}

func (c *Client) GetTree(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "get_tree"})
}

func (c *Client) GetLastAssistantText(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "get_last_assistant_text"})
}

func (c *Client) SetSessionName(ctx context.Context, name string) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "set_session_name", "name": name})
}

func (c *Client) GetMessages(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "get_messages"})
}

func (c *Client) Steer(ctx context.Context, message string, images []ImageContent) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "steer", "message": message})
}

func (c *Client) FollowUp(ctx context.Context, message string, images []ImageContent) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "follow_up", "message": message})
}

func (c *Client) ClearQueue(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "clear_queue"})
}

func (c *Client) CycleModel(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "cycle_model"})
}

func (c *Client) CycleThinkingLevel(ctx context.Context) (*RpcResponse, error) {
	return c.Send(ctx, map[string]any{"type": "cycle_thinking_level"})
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
