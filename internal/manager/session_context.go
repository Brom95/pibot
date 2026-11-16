package manager

import (
	"context"
	"time"
)

// detachedContext keeps everything a context carries and drops everything that ends it. It exists because a
// session is longer-lived than the call that opened it: the prompt of a button press, the helper context of a
// warm-up, the short window a wake-up drive gives itself - each of those ends when its own call returns, and a
// session that inherits that ending is killed by the hand that opened it.
type detachedContext struct{ context.Context }

func (detachedContext) Deadline() (t time.Time, ok bool) { return }
func (detachedContext) Done() <-chan struct{}            { return nil }
func (detachedContext) Err() error                       { return nil }

// detachContext is how the centre says "keep what this was carrying, forget when it was to end". What the
// opener carried stays: a trace id written into the ask reaches the session's own journal lines, which is the
// only way the line about a run's end can be tied back to the ask that opened the run.
func detachContext(ctx context.Context) context.Context { return detachedContext{ctx} }
