package manager

import "time"

// AwaitingBound is how long this centre waits for the agent to answer something it was asked, and it is
// the centre's own name because the decision taken when a wait ends is the centre's: whether a prompt's
// wait ending licenses replacing the live agent, whether a reader's stop counts as acknowledged, whether
// a text joined a run or is waiting for one. The port asks for a plain duration (agent.Prompt.Patience,
// and the patience of a cut), so a bound stated here crosses the port as one; the type exists so a bound
// named for one purpose cannot be handed to another by mistake, and so that a centre can say what it
// waits for without borrowing the spelling of the side it is waiting on (row 16.5).
//
// The measurements behind the three defaults are written beside them where they are used: the healthy
// answer of a cut is measured in milliseconds on this machine's pi, and the backstop behind a run that is
// still working is measured in minutes.
type AwaitingBound time.Duration

// Minutes states a bound in minutes: what a sender writes when it means a long wait.
func Minutes(n int) AwaitingBound { return AwaitingBound(time.Duration(n) * time.Minute) }

// Milliseconds states a bound in milliseconds: what a test writes when it means the healthy case without
// sitting through it.
func Milliseconds(n int) AwaitingBound { return AwaitingBound(time.Duration(n) * time.Millisecond) }

// duration is the shape the port asks for.
func (b AwaitingBound) duration() time.Duration { return time.Duration(b) }
