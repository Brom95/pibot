package tune

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// The three kinds a configuration key can have for this tuner. The kind is what decides whether a number is
// ever written, and the spec requirement "A value with no measurement is never written" is enforced by the
// kind and by the Writable flag on Candidate.
const (
	// KindDerived names a key whose value comes out of a measurement in the suite.
	KindDerived = "derived"
	// KindReaderFacing names a key the person in front of the chat owns: the tuner reports the difference
	// and never writes it (row 5.2).
	KindReaderFacing = "reader-facing"
	// KindUnderived names a key the suite carries no measurement for. The row states the measurement it
	// would need, so a reader can see what is missing instead of reading a number that has no source.
	KindUnderived = "underived"
	// KindNeverWritten names a key the design forbids the tuner to write whatever the measurement says.
	KindNeverWritten = "never written"
)

// RuleRow is one row of the derivation table: the key, its kind, the rule, the measurement the rule consumes,
// the borrowed shape the rule comes from, and what the row would need to become derivable.
type RuleRow struct {
	Key         string
	Kind        string
	Rule        string
	Measurement string
	Source      string
	Needs       string
	Writable    bool
	// Ceiling marks a key whose larger value is a bigger allowance rather than a bigger demand on the
	// engine: a timeout may have to grow because a measurement says the current one cuts a real attempt
	// off. A prompt bound is not a ceiling, and a bound may only go down without a measurement that shows
	// the live value is too small for something the engine itself reports.
	Ceiling bool
}

// DerivationTable is the table itself, in code so that a test can read it and a reader can be shown it. The
// requirement "Every derived value carries the rule and the measurement that produced it" is a requirement
// about a table, and a table that only exists in a document cannot be checked by a test.
func DerivationTable() []RuleRow {
	return []RuleRow{
		{
			Key: "workerAttemptTimeoutMs", Kind: KindDerived, Writable: true, Ceiling: true,
			Rule:        "one worker attempt is given the measured cost of a worker-shaped request multiplied by the measured contention factor of this engine, rounded up to the next 5 seconds",
			Measurement: "the worker-attempt row (a prompt as large as the biggest worker prompt, an answer cap, thinking off)",
			Source:      "llama.cpp llama-bench measures the model on the machine and lets measured throughput set the numbers (ggml-org/llama.cpp tools/llama-bench README, read 2026-11-05); design D5 states worker timeouts come from the measured duration distribution",
		},
		{
			Key: "observerChunkMaxTokens", Kind: KindDerived, Writable: true,
			Rule:        "the live value is kept when the measured prefill cost of its own size band fits the cost allowance and the value sits under the vendor default share of the window the engine reported; otherwise it is lowered to the largest size the suite measured that satisfies both",
			Measurement: "the prefill rows at named sizes, the worker-attempt row",
			Source:      "the vendor default 60000 as this machine carried it, read against the window the vendor defaults target (vendor README:163, about 128k context models); the vendor checks a worker prompt against the effective context window before the worker loop (vendor llms.txt:111, src/om/model-budget.ts)",
		},
		{
			Key: "reflectorInputMaxTokens", Kind: KindDerived, Writable: true,
			Rule:        "the same feasibility test as observerChunkMaxTokens, against the vendor default share for the reflector input",
			Measurement: "the prefill rows at named sizes",
			Source:      "the vendor default 40000 as this machine carried it, read against the window the vendor defaults target (vendor README:163)",
		},
		{
			Key: "dropperInputMaxTokens", Kind: KindDerived, Writable: true,
			Rule:        "the same feasibility test, against the vendor default share for the dropper input",
			Measurement: "the prefill rows at named sizes",
			Source:      "the vendor default 40000 as this machine carried it, read against the window the vendor defaults target (vendor README:163)",
		},
		{
			Key: "observationsPoolMaxTokens", Kind: KindDerived, Writable: true,
			Rule:        "the same feasibility test: the pool is read back inside a worker prompt, so it costs the same slot time as a worker prompt",
			Measurement: "the prefill rows at named sizes",
			Source:      "the vendor default 60000 as this machine carried it, read against the window the vendor defaults target (vendor README:163)",
		},
		{
			Key: "observeAfterTokens", Kind: KindDerived, Writable: true,
			Rule:        "the pairing rule: the trigger may not ask the observer for more tokens than one observer batch can hold",
			Measurement: "the observer bound derived above",
			Source:      "measured on this machine on 2026-11-05 09:22 UTC: the engine warned when observeAfterTokens 59000 exceeded observerChunkMaxTokens 40000, because each pass then ran in several batches",
		},
		{
			Key: "observationsPoolTargetTokens", Kind: KindDerived, Writable: false,
			Rule:        "the loader resets this value to half of observationsPoolMaxTokens, so the tuner states the number and does not write it",
			Measurement: "the pool maximum above",
			Source:      "vendor docs/CONFIG.md:434-440 records that the loader resets this key to floor(max/2), which makes the stored value a no-op",
		},
		{
			Key: "dropperModel", Kind: KindDerived, Writable: true,
			Rule:        "each worker stage keeps the session model and turns its own thinking off, because thinking off is measured to produce no reasoning at all",
			Measurement: "the thinking rows at thinking off and at the configured level",
			Source:      "the standing decision of the Master on 2026-11-05: the observer, the reflector and the dropper run on the session model; measured at 14:00:23 UTC: thinking off produced 0 reasoning characters and 15 completion tokens against 684 and 154 at the configured level",
		},
		{
			Key: "reflectAfterTokens", Kind: KindUnderived, Writable: false,
			Rule:        "kept at the live value: the suite measures no trigger behaviour",
			Measurement: "none",
			Needs:       "a measurement of how many tokens a real session produces between observations, which no row of this suite takes",
			Source:      "vendor docs/CONFIG.md records the vendor default 25000 for this key",
		},
		{
			Key: "agentMaxTokens", Kind: KindUnderived, Writable: false,
			Rule:        "kept at the live value: the suite measures only probe answers",
			Measurement: "none",
			Needs:       "a measurement of the answer lengths a real run produces; the probe answers measured 15 to 154 completion tokens, which is not a run",
			Source:      "vendor docs/CONFIG.md records the vendor default 8192 for this key",
		},
		{
			Key: "agentMaxTurns", Kind: KindUnderived, Writable: false,
			Rule:        "kept at the live value: the suite measures no turns",
			Measurement: "none",
			Needs:       "a measurement of how many turns a real run takes",
			Source:      "vendor docs/CONFIG.md records the vendor default 8 for this key",
		},
		{
			Key: "providerIdleTimeoutMs", Kind: KindUnderived, Writable: false,
			Rule:        "kept at the live value: the suite measures queue waits, not how long a provider connection is held idle",
			Measurement: "none",
			Needs:       "a measurement of an idle provider connection, which no row of this suite takes",
			Source:      "vendor docs/CONFIG.md records the vendor default for this key",
		},
		{
			Key: "compactAfterPreset", Kind: KindNeverWritten, Writable: false,
			Rule:        "never written: the preset names a curve, and the tuner measures no curve",
			Measurement: "none",
			Needs:       "a measurement of when a real session must compact, which no row of this suite takes",
			Source:      "design D6 states the tuner never writes compactAfterPresets; the threshold curve this preset names is documented at vendor docs/CONFIG.md:31-38",
		},
		{
			Key: "statusBar", Kind: KindReaderFacing, Writable: false,
			Needs:       "a decision of the person in front of the chat, not a measurement",
			Rule:        "reported, never written: the gauge is what the person in front of the chat reads",
			Measurement: "none",
			Source:      "the gauge is the only visible sign of context pressure in this interface, and the daemon renders status text as chat elements (internal/agent/pi/showonly.go:30-55)",
		},
		{
			Key: "showWorkerNotifications", Kind: KindReaderFacing, Writable: false,
			Needs:       "a decision of the person in front of the chat, not a measurement",
			Rule:        "reported, never written",
			Measurement: "none",
			Source:      "measured on 2026-11-05: the engine gauge alone produced 302 setStatus records in 150 idle seconds, and the daemon turns every status text change into a chat message",
		},
		{
			Key: "recallResponseMaxChars", Kind: KindReaderFacing, Writable: false,
			Needs:       "a decision of the person in front of the chat, not a measurement",
			Rule:        "reported, never written",
			Measurement: "none",
			Source:      "the value bounds what the recall command prints for the reader (vendor CONFIG.md)",
		},
		{
			Key: "retainedToolOutputMaxTokens", Kind: KindReaderFacing, Writable: false,
			Needs:       "a decision of the person in front of the chat, not a measurement",
			Rule:        "reported, never written",
			Measurement: "none",
			Source:      "the value decides how much of a tool result the reader still sees later",
		},
	}
}

// Allowance is the cost ceiling the prompt bounds have to fit inside, plus the factor that turns a measured
// single request into a timeout. Both numbers come from a measured run, and DefaultAllowance names which run.
type Allowance struct {
	// WorkerCost is the slot time one worker attempt is allowed to take. The measured worker row cost
	// 21.004 s (14:02:54 UTC), and the allowance rounds that up to the next 5 seconds: 25 s.
	WorkerCost time.Duration
	// ContentionFactor turns a measured request wall into a timeout. The same request shape measured
	// 1.946 s at 13:48:13 UTC and 26.355 s at 14:00:23 UTC on this engine, an inflation of 13.5 times, so
	// the factor is 16: the next power of two above what was measured.
	ContentionFactor int
}

// DefaultAllowance states the two numbers a run has to carry, with the measurement each one came from named
// in the struct itself. A reader who wants a different cost ceiling passes the flags in main.go.
func DefaultAllowance() Allowance {
	return Allowance{WorkerCost: 25 * time.Second, ContentionFactor: 16}
}

// Candidate is one derived value: what the tuner would write, what the file carries today, the rule and the
// measured inputs that produced it, and whether the tuner is allowed to write it.
type Candidate struct {
	Key      string
	Kind     string
	Value    any
	Live     any
	Changed  bool
	Inputs   string
	Rule     string
	Writable bool
	// Recommendation carries what a measured finding asks for on a key the tuner may not write. It is not a
	// candidate value: the file keeps its own, and the report puts the two side by side so the person who
	// owns the switch can read what the measurement said.
	Recommendation any
	// Difference states, in one sentence, what the file carries and what the measured finding asks for.
	Difference string
}

// readerRecommendations holds, for each reader-facing key, what a measured fact on this machine asks for,
// with the measurement named. Two of the four keys carry no measurement at all, and that is stated as nil
// instead of being filled with a preference.
func readerRecommendations() map[string]any {
	return map[string]any{
		"statusBar": map[string]any{
			"value": true,
			"why":   "the gauge is the only visible sign of context pressure this interface carries, and the daemon renders status text as a chat status element and not as a chat sentence (internal/agent/pi/showonly.go:30-55 and the interface wording table, read 2026-11-05)",
		},
		"showWorkerNotifications": map[string]any{
			"value": false,
			"why":   "measured on 2026-11-05: the engine gauge alone produced 302 setStatus records in 150 idle seconds, and the daemon turns every status text change into a chat message, so each worker notification becomes one more message in the chat",
		},
		"recallResponseMaxChars":      nil,
		"retainedToolOutputMaxTokens": nil,
	}
}

// vendorDefaultTarget is the context size the vendor defaults were written for (vendor README:163: about
// 128k context models). A vendor default is a share of that size, and the share is what travels to a model
// of a different size.
const vendorDefaultTarget = 131072

// vendorShare caps a key at the vendor default share of the window the engine reports.
func vendorShare(vendorDefault int, window int) int {
	return int(float64(vendorDefault) / float64(vendorDefaultTarget) * float64(window))
}

// measuredPrefillRate returns the prefill rate of the smallest measured row whose measured prompt is at
// least as large as size, because the measurement is only about the size band it measured: the rate climbs
// with prompt size on this engine (953 tokens per second at 1012 tokens against 1966 at 40012, measured at
// 14:00:23 UTC), so a rate from a smaller band understates the cost of a bigger prompt.
// The second result names the row. When no measured row reaches the size, the third result says so, and the
// caller must not derive anything above the largest size the suite measured.
func measuredPrefillRate(rows []ProbeRow, size int) (float64, ProbeRow, bool) {
	best := -1
	for i, row := range rows {
		if row.PromptTokens >= size {
			if best < 0 || row.PromptTokens < rows[best].PromptTokens {
				best = i
			}
		}
	}
	if best < 0 {
		return 0, ProbeRow{}, false
	}
	return rows[best].Timings.PromptPerSecond, rows[best], true
}

// promptBound runs the feasibility test one worker prompt key has to pass: the live value under the vendor
// share cap, and the measured cost of its own size band inside the cost allowance. A value that fails is
// lowered to the largest size the suite actually measured that passes both tests, because a value with no
// measurement is never written.
func promptBound(key string, live int, rows []ProbeRow, window int, vendorDefault int, a Allowance) (Candidate, error) {
	row := Candidate{Key: key, Kind: KindDerived, Live: live, Value: live}
	if table, ok := tableRow(key); ok {
		// The rule and the permission to write come from the table row and not from this function: one place
		// decides whether a key may be written, and a second copy of that decision in the derivation code
		// would be free to disagree with the table a reader reads.
		row.Writable = table.Writable
		row.Rule = table.Rule
	}
	cap := vendorShare(vendorDefault, window)
	rate, band, reached := measuredPrefillRate(rows, live)
	if reached {
		cost := time.Duration(float64(live) / rate * float64(time.Second))
		row.Inputs = fmt.Sprintf("live value %d, vendor share cap %d for the engine window %d, measured prefill rate %s tokens per second at the row that measured %d tokens, so the measured cost of this prompt is %s against an allowance of %s", live, cap, window, fmt.Sprintf("%.0f", rate), band.PromptTokens, cost.Round(100*time.Millisecond), a.WorkerCost)
		if cost <= a.WorkerCost && live <= cap {
			row.Value = live
			row.Inputs += ", so the live value is affordable and is kept"
			return row, nil
		}
	}
	// The live value does not pass, or nothing was measured at its size band. Lower it to the largest
	// measured size that passes both tests.
	for i := len(rows) - 1; i >= 0; i-- {
		size := rows[i].PromptTokens
		if size > cap {
			continue
		}
		rateOfBand, bandOfSize, ok := measuredPrefillRate(rows, size)
		if !ok {
			continue
		}
		cost := time.Duration(float64(size) / rateOfBand * float64(time.Second))
		if cost > a.WorkerCost {
			continue
		}
		row.Value = size
		row.Changed = true
		row.Inputs = fmt.Sprintf("live value %d is not affordable: the vendor share cap is %d for the engine window %d, and the largest measured size that fits the allowance of %s is %d tokens, measured at %s tokens per second in the row that measured %d tokens, costing %s", live, cap, window, a.WorkerCost, size, fmt.Sprintf("%.0f", rateOfBand), bandOfSize.PromptTokens, cost.Round(100*time.Millisecond))
		return row, nil
	}
	return row, fmt.Errorf("the key %q cannot be derived: no measured prompt size fits the vendor share cap of %d and the cost allowance of %s", key, cap, a.WorkerCost)
}

// Derive produces the candidate values for the live configuration. A candidate never goes above the value
// the file carries today unless a measurement shows that the live value is too small for something the
// engine itself reports, and the only such rule in this table is the pairing rule, which lowers.
func Derive(m Measurement, window EngineWindow, live EngineConfig, a Allowance) ([]Candidate, error) {
	out := []Candidate{}
	worker := m.Worker
	if worker.Label == "" || worker.Wall <= 0 {
		return nil, fmt.Errorf("no worker-attempt row was measured, so workerAttemptTimeoutMs has no measurement to be derived from")
	}
	timeout := time.Duration(math.Ceil(float64(worker.Wall*time.Duration(a.ContentionFactor))/float64(5*time.Second))) * 5 * time.Second
	out = append(out, Candidate{
		Key:      "workerAttemptTimeoutMs",
		Kind:     KindDerived,
		Writable: writableOf("workerAttemptTimeoutMs"),
		Live:     live.Values["workerAttemptTimeoutMs"],
		Value:    int(timeout / time.Millisecond),
		Inputs:   fmt.Sprintf("the worker row cost %s (prompt %d tokens measured, answer %d tokens, engine-reported prefill %s at %s tokens per second), times the measured contention factor %d, rounded up to the next 5 seconds", worker.Wall.Round(time.Millisecond), worker.PromptTokens, worker.CompletionTokens, fmt.Sprintf("%.1f", worker.Timings.PromptMS), fmt.Sprintf("%.0f", worker.Timings.PromptPerSecond), a.ContentionFactor),
		Rule:     candidateRule("workerAttemptTimeoutMs"),
	})
	windowTokens := engineWindowFor(window)
	observer, err := promptBound("observerChunkMaxTokens", int(mustNumber(live, "observerChunkMaxTokens")), m.Prefill, windowTokens, 60000, a)
	if err != nil {
		return nil, err
	}
	out = append(out, observer)
	for _, spec := range []struct {
		key           string
		vendorDefault int
	}{
		{"reflectorInputMaxTokens", 40000},
		{"dropperInputMaxTokens", 40000},
		{"observationsPoolMaxTokens", 60000},
	} {
		cand, err := promptBound(spec.key, int(mustNumber(live, spec.key)), m.Prefill, windowTokens, spec.vendorDefault, a)
		if err != nil {
			return nil, err
		}
		out = append(out, cand)
	}
	trigger := Candidate{Key: "observeAfterTokens", Kind: KindDerived, Writable: writableOf("observeAfterTokens"), Rule: candidateRule("observeAfterTokens"), Live: live.Values["observeAfterTokens"]}
	triggerValue := int(mustNumber(live, "observeAfterTokens"))
	if triggerValue > observer.Value.(int) {
		triggerValue = observer.Value.(int)
		trigger.Changed = true
	}
	trigger.Value = triggerValue
	trigger.Inputs = fmt.Sprintf("the observer bound %d, and the measured warning of 2026-11-05 09:22 UTC, when observeAfterTokens 59000 against observerChunkMaxTokens 40000 made the engine report that each observation pass ran in several batches", observer.Value.(int))
	out = append(out, trigger)
	poolMax := 0
	for _, cand := range out {
		if cand.Key == "observationsPoolMaxTokens" {
			poolMax = cand.Value.(int)
		}
	}
	out = append(out, Candidate{
		Key:      "observationsPoolTargetTokens",
		Kind:     KindDerived,
		Writable: writableOf("observationsPoolTargetTokens"),
		Live:     live.Values["observationsPoolTargetTokens"],
		Value:    poolMax / 2,
		Inputs:   fmt.Sprintf("half of the pool maximum %d, which the vendor loader resets anyway (vendor docs/CONFIG.md:434-440)", poolMax),
		Rule:     candidateRule("observationsPoolTargetTokens"),
	})
	// The stage entry is a derived value, and the measurement it is derived from is the thinking probe. With
	// no thinking rows the entry would be written on the standing decision alone, which is what the
	// requirement forbids.
	if offRow(m).Label == "" || configuredRow(m).Label == "" {
		return nil, fmt.Errorf("the key dropperModel has no measurement to be derived from: the thinking probe measured %d rows and the derivation needs thinking off and the configured level", len(m.Thinking))
	}
	out = append(out, Candidate{
		Key:      "dropperModel",
		Kind:     KindDerived,
		Writable: writableOf("dropperModel"),
		Live:     live.Values["dropperModel"],
		Value:    map[string]any{"thinking": "off"},
		Inputs:   fmt.Sprintf("thinking off measured %d reasoning characters and %d completion tokens against %d and %d at the configured level %q (spelled %q for this model entry)", offReasoning(m), offCompletion(m), configuredReasoning(m), configuredCompletion(m), configuredLevel(m), configuredEffort(m)),
		Rule:     candidateRule("dropperModel"),
	})
	for _, row := range DerivationTable() {
		if row.Kind == KindUnderived || row.Kind == KindNeverWritten || row.Kind == KindReaderFacing {
			cand := Candidate{
				Key: row.Key, Kind: row.Kind, Live: live.Values[row.Key], Value: live.Values[row.Key],
				Inputs: underivedInputs(row), Rule: row.Rule, Writable: false,
			}
			if row.Kind == KindReaderFacing {
				cand.Recommendation, cand.Difference = readerDifference(row, live.Values[row.Key])
			}
			out = append(out, cand)
		}
	}
	if err := checkNoUnauthorisedRise(out); err != nil {
		return nil, err
	}
	return out, nil
}

// checkNoUnauthorisedRise is the monotonic rule of design D5 written down as code: a derived value may go
// below the value the file carries today, because a measurement can show the live value costs more than the
// allowance allows; it may go above only on a key the table marks as a ceiling, where a bigger number is a
// bigger allowance and not a bigger demand on the single slot. A candidate the tuner may not write is not
// checked, because it is never written.
func checkNoUnauthorisedRise(out []Candidate) error {
	ceilings := map[string]bool{}
	for _, row := range DerivationTable() {
		ceilings[row.Key] = row.Ceiling
	}
	for _, cand := range out {
		if !cand.Writable {
			continue
		}
		if above(cand.Value, cand.Live) && !ceilings[cand.Key] {
			return fmt.Errorf("the derivation raised the key %q from %v to %v: only a key the table marks as a ceiling may rise, because a bigger prompt bound is a bigger demand on the single slot and no measured row here asks for it", cand.Key, cand.Live, cand.Value)
		}
	}
	return nil
}

// DerivationReport is the reader-facing text of the derivation: every key, its kind, what the file carries
// today, what the derivation produced, the rule, and the measured numbers the value came from. The reader-
// facing keys and the underived keys are named as differences that are not written, which is what row 5.2
// asks for.
func DerivationReport(cands []Candidate) string {
	lines := []string{"derivation against the live configuration:"}
	for _, cand := range cands {
		action := "would be written"
		if !cand.Writable {
			action = "reported and not written"
		}
		line := fmt.Sprintf("%s [%s, %s]: file carries %v, derivation produced %v", cand.Key, cand.Kind, action, showValue(cand.Live), showValue(cand.Value))
		lines = append(lines, line)
		if cand.Rule != "" {
			lines = append(lines, "  rule: "+cand.Rule)
		}
		if cand.Inputs != "" {
			lines = append(lines, "  measured inputs: "+cand.Inputs)
		}
		if cand.Difference != "" {
			lines = append(lines, "  difference the reader decides: "+cand.Difference)
		}
	}
	lines = append(lines, reloadQuestion())
	return strings.Join(lines, "\n")
}

// reloadQuestion states the open question a derivation run leaves, because a report that ended with the
// numbers would read as if the numbers were already in force.
func reloadQuestion() string {
	return "the reload question stays open: this run wrote nothing, and whether a running engine process re-reads this file after a write is unmeasured on this machine (measured only that a hand-written configuration reached the workers of a process started after it, on 2026-11-05); the named path that ends the question is a fresh process, and this command never restarts the daemon because a restart costs a drain of up to 4 minutes (design D6)"
}

// showValue prints a configuration value the way a reader compares it: a number plain, a switch as yes or
// no, and a map or a missing key named as what it is.
// sortedKeys gives a map a stable order, so the report of a map value reads the same on two runs.
func sortedKeys(values map[string]any) []string {
	out := make([]string, 0, len(values))
	for key := range values {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func showValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return "nothing"
	case bool:
		if typed {
			return "yes"
		}
		return "no"
	case map[string]any:
		out := ""
		for _, key := range sortedKeys(typed) {
			out += " " + key + "=" + showValue(typed[key])
		}
		return strings.TrimPrefix(out, " ")
	}
	text, err := Number(value, "value")
	if err != nil {
		return fmt.Sprintf("%v", value)
	}
	return fmt.Sprintf("%d", text)
}

// engineWindowFor picks the window the derivation sizes a prompt against: the smaller of the two numbers
// the engine reported, because a prompt bound may not be built on the bigger of two numbers that disagree.
// tableRow reads one row of the derivation table by key.
func tableRow(key string) (RuleRow, bool) {
	for _, row := range DerivationTable() {
		if row.Key == key {
			return row, true
		}
	}
	return RuleRow{}, false
}

// candidateRule states the rule of a table key, so a candidate carries the same text a reader reads in the
// table instead of a shorter restatement of it written in the derivation code.
func candidateRule(key string) string {
	row, _ := tableRow(key)
	return row.Rule
}

func engineWindowFor(window EngineWindow) int {
	if window.ModelsNCtx > 0 && window.ModelsNCtx < window.HealthMaxContext {
		return window.ModelsNCtx
	}
	return window.HealthMaxContext
}

// The thinking rows the stage-thinking derivation quotes are found by the level name the probe put in the
// label: the rows are labelled thinking-1-off, thinking-2-<configured level> and thinking-3-low.
func thinkingRow(m Measurement, suffix string) (ProbeRow, bool) {
	for _, row := range m.Thinking {
		if strings.HasSuffix(row.Label, "-"+suffix) {
			return row, true
		}
	}
	return ProbeRow{}, false
}

func offRow(m Measurement) ProbeRow {
	row, _ := thinkingRow(m, "off")
	return row
}

func configuredRow(m Measurement) ProbeRow {
	for _, row := range m.Thinking {
		if !strings.HasSuffix(row.Label, "-off") && !strings.HasSuffix(row.Label, "-low") {
			return row
		}
	}
	return ProbeRow{}
}

func offReasoning(m Measurement) int { return offRow(m).ReasoningChars }

func offCompletion(m Measurement) int { return offRow(m).CompletionTokens }

func configuredReasoning(m Measurement) int { return configuredRow(m).ReasoningChars }

func configuredCompletion(m Measurement) int { return configuredRow(m).CompletionTokens }

// configuredLevel names the thinking level the probe labelled the row with.
func configuredLevel(m Measurement) string {
	parts := strings.Split(configuredRow(m).Label, "-")
	if len(parts) < 3 {
		return "unlabelled"
	}
	return parts[2]
}

func configuredEffort(m Measurement) string { return configuredRow(m).Effort }

// writableOf reads the write permission of a key out of the table, so the table is the only place that
// decides it.
// readerDifference states what a measured finding asks for on a reader-facing key and names the difference
// against the value the file carries. It changes no value: it puts two values side by side for the person
// who owns the switch, which is what row 5.2 asks the tuner to do.
func readerDifference(row RuleRow, liveValue any) (any, string) {
	item := readerRecommendations()[row.Key]
	finding, ok := item.(map[string]any)
	if !ok {
		return nil, "no measurement in the suite bears on this switch, so the tuner reports the value the file carries and asks for nothing"
	}
	if equalValue(finding["value"], liveValue) {
		return finding["value"], "the file already carries what the measured finding asks for"
	}
	return finding["value"], fmt.Sprintf("the file carries %s and the measured finding asks for %s: %s", showValue(liveValue), showValue(finding["value"]), finding["why"])
}

// equalValue compares the two kinds a reader-facing value carries: a number or a switch.
func equalValue(a, b any) bool {
	if an, aerr := Number(a, "a"); aerr == nil {
		bn, berr := Number(b, "b")
		return berr == nil && an == bn
	}
	ab, aok := a.(bool)
	bb, bok := b.(bool)
	return aok && bok && ab == bb
}

func writableOf(key string) bool {
	row, _ := tableRow(key)
	return row.Writable
}

func underivedInputs(row RuleRow) string {
	if row.Needs == "" {
		return "no measurement in the suite reaches this key, and no reason to write it"
	}
	return "kept at the live value: " + row.Needs
}

// above compares a candidate with the value the file carries today. Numbers compare as numbers, and a value
// the file does not carry counts as nothing to rise above.
func above(candidate, live any) bool {
	cn, cerr := Number(candidate, "candidate")
	ln, lerr := Number(live, "live")
	if cerr != nil || lerr != nil {
		return false
	}
	return cn > ln
}

func mustNumber(cfg EngineConfig, key string) int64 {
	value, err := Number(cfg.Values[key], key)
	if err != nil {
		return -1
	}
	return value
}
