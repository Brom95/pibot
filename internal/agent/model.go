package agent

// ModelRef is one model the agent can be told to run. The identifiers are the
// agent's own - provider and model id as that agent names them - which is why the
// interface layer may display them but never constructs one, and why the centre only
// carries them.
//
// The figures are what the agent declares about the model: how much context it
// accepts, how much answer it may produce, whether it can reason on request. Costs
// are a per-million-tokens rate in US dollars, published by the agent's own
// configuration, not a measured spend.
type ModelRef struct {
	Provider string
	ID       string
	Label    string

	// Reasoning reports that this model can be given a thinking level at all.
	Reasoning bool

	ContextWindow int
	MaxOutput     int
}

// ThinkingLevel is how much an agent is allowed to reason before answering, named in
// that agent's own words. The set of names is the adapter's, read from what the agent
// reports for the model it is on; this package names the type and no value, and no
// layer orders or compares levels.
type ThinkingLevel string

// ModelModeRef is what a conversation is actually set to: the selection the user made
// and the level it was given.
//
// A selection and the model that answers are not always the same thing - an agent may
// route a selection to a different physical model per request - so both are carried.
// A context figure that came from the answering model describes that model's limits,
// not the selection's, and any layer that displays usage has to say which one it is
// showing.
type ModelModeRef struct {
	Selection  ModelRef
	Level      ThinkingLevel
	Dispatched ModelRef

	// Routed reports that Dispatched differs from Selection.
	Routed bool
}

// UsageCost is a cost in US dollars.
type UsageCost struct {
	Input      float64
	Output     float64
	CacheRead  float64
	CacheWrite float64
	Total      float64
}

// Usage is what a run cost: the tokens it read and wrote, including what came from and
// went to a cache, and the money that took.
type Usage struct {
	Input      int64
	Output     int64
	CacheRead  int64
	CacheWrite int64
	Total      int64
	Cost       UsageCost
}

// TokenStats is the live figure set one conversation's agent reports about itself: how
// full its context is against the limit of the model that last answered, and the totals
// for the session so far.
//
// A zero ContextWindow means the agent did not report a limit, and a zero percentage
// means it did not compute one. A layer that displays these has to distinguish "zero"
// from "unknown" in its own wording; this type does not decide how.
type TokenStats struct {
	ContextUsed    int
	ContextWindow  int
	ContextPercent float64

	Input  int64
	Output int64
	Total  int64

	Cost  float64
	Turns int
}
