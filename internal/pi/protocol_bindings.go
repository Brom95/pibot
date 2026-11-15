package pi

import (
	agentpi "github.com/brom/pibot/internal/agent/pi"

	"github.com/brom/pibot/internal/manager"
)

// These are bindings, not declarations: each name below is another spelling of
// one declaration that now lives in internal/agent/pi, kept only so the shrinking
// bridge keeps compiling while its own copy of the protocol work is being moved
// out (task 3.3) and the bridge is deleted (task 3.7). They add no vocabulary and
// no policy — a type alias names the same type, and a bound function or error
// value is the adapter's own, so a call through one cannot diverge from a call
// through the other.
// The alias to the concrete client died with row 16.5: no production or test code of this package holds a
// client any more (row 16.2 moved the live agent to the launcher, and the tests answer through the ports
// fake), and the one helper that still spelled a client out had no caller left - the run answers of this
// package come from that fake. ToolAction went the same way: the only matches for that name in this
// package are the ToolAction field of the detail levels, which belongs to internal/manager.
type (
	ImageContent = agentpi.ImageContent
)

// The waiting bounds left this file with row 16.5: AwaitingBound and the two spellings of a bound a
// sender states (Minutes, Milliseconds) are declared in this package now, in waiting_bounds.go, because
// what a wait ending means - replace the agent, call a stop unacknowledged, park a text - is the centre's
// decision, and a bound crossing the port is a plain duration. The adapter keeps its own bound type for
// the waits it measures itself.

// Deleted with this edit, because nothing in the tree called them any more: RpcResponse (no caller),
// Start and NewSilentClient (the tests that raised a silent process in the old shape are gone, and the
// ports fake in agent_ports_fixture_test.go stands in their place), errProcessGone (the centre reads
// RunResult.Refusal and CutVerdict.Refusal now), and errRPCTimeout, whose fact is the core's
// agent.ErrReadUnanswered - the adapter's own sentinel wraps that name, so the wrap stays where the read
// is measured and the centre stops borrowing the spelling.

// The detail policy is the centre's now (task 5.1): the levels a chat shows, the
// names of the two intermediate streams, and the store that keeps them across a
// restart. The aliases below are the same declarations, and the seam that reads and
// changes them — Manager.DetailLevels, Manager.SetDetailLevel — stays here until
// group 5 moves the sessions with it. The stream names are bound as constants so
// the session code that reads a level keeps saying streamThinking, streamToolAction.
type (
	DetailLevel  = manager.DetailLevel
	DetailLevels = manager.DetailLevels
	DetailStore  = manager.DetailStore
)

const (
	DetailOff     = manager.DetailOff
	DetailSummary = manager.DetailSummary
	DetailFull    = manager.DetailFull

	streamThinking   = manager.StreamThinking
	streamToolAction = manager.StreamToolAction
)

var (
	// DetailLevelFromString is bound to no caller in this package and was deleted rather than kept as a
	// second spelling: the setting is read where it is parsed, in internal/manager.
	DefaultDetailLevels = manager.DefaultDetailLevels
	LoadDetailStore     = manager.LoadDetailStore
)

// The stream block tags this package used to carry alongside the detail levels
// ("preformatted", "blockquote", "paragraph", "heading") are gone rather than
// bound: nothing in this package read them, and the bridge names the tags it
// renders with on its own. Carrying an unread copy would be a second spelling of
// the same vocabulary, which is what 9.1 exists to delete.

// The output bus and its broadcast belong to the centre (task 5.1), and the bridge names them at
// that home now: manager.OutputHub and manager.NewBus. The bindings this file kept for them are
// deleted (row 14.5 progress): a second spelling of one declaration is what 9.1 exists to delete.

// IdleWindow names a rule that left this package, and it is left named here rather
// than carried as a constant. The harness still starts the timer, still stops the
// client, and still exposes SetIdleTimeout to the bridge; internal/manager decides
// what the window is and when it has passed. Before 5.1 the number and the
// comparison lived here, and nothing outside could see that they were a rule.
