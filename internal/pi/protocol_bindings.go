package pi

import agentpi "github.com/brom/pibot/internal/agent/pi"

// These are bindings, not declarations: each name below is another spelling of
// one declaration that now lives in internal/agent/pi, kept only so the shrinking
// bridge keeps compiling while its own copy of the protocol work is being moved
// out (task 3.3) and the bridge is deleted (task 3.7). They add no vocabulary and
// no policy — a type alias names the same type, and a bound function or error
// value is the adapter's own, so a call through one cannot diverge from a call
// through the other.
type (
	Client       = agentpi.Client
	RpcResponse  = agentpi.RpcResponse
	ImageContent = agentpi.ImageContent
	ToolAction   = agentpi.ToolAction
)

var (
	Start            = agentpi.Start
	newSilentClient  = agentpi.NewSilentClient
	parseSessionInfo = agentpi.ParseSessionInfo
	errStopped       = agentpi.ErrStopped
	errRPCTimeout    = agentpi.ErrRPCTimeout
)

// IdleWindow names a rule that left this package, and it is left named here rather
// than carried as a constant. The harness still starts the timer, still stops the
// client, and still exposes SetIdleTimeout to the bridge; internal/manager decides
// what the window is and when it has passed. Before 5.1 the number and the
// comparison lived here, and nothing outside could see that they were a rule.
