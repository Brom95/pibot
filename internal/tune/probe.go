package tune

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// Budget bounds the measurement suite. Every number in DefaultBudget comes from the measured run
// recorded in tasks.md row 4.1 (13:29:03 to 13:30:23 UTC on this machine): the engine prefills 4012
// tokens in 3.57 s, 8012 in 4.42 s, 16012 in 8.35 s and 40012 in 20.55 s, so a 90 s ceiling per request
// leaves four times the measured headroom for the queue a live session puts in front of a probe.
//
// PrefillSizes, ThinkingPromptTokens and QueuePromptTokens are prompt sizes in TOKENS, and the probe
// builds a prompt of that size by repeating a unit the engine counts as one token. The first live run of
// this suite (13:43:16 UTC) measured the unit: 20000 units of "hello " came back as 40012 tokens only
// when the unit was the shorter one, and 3334 units of "hello world " came back as 6678 tokens. The
// report carries the token count the engine measured, and PromptSizeFinding names the difference when a
// prompt comes out a different size from the one the budget named.
type Budget struct {
	PrefillSizes         []int
	ThinkingPromptTokens int
	ThinkingMaxTokens    int
	QueueSize            int
	QueuePromptTokens    int
	QueueMaxTokens       int
	// WorkerPromptTokens and WorkerMaxTokens size the one row that measures a worker-shaped request: a
	// prompt as large as the biggest worker prompt the configuration can ask for, with an answer long
	// enough to be a real answer. Without that row nothing in the suite measures the cost of a worker
	// attempt, and row 5.1 has to derive a worker timeout from a measured cost.
	PrefillMaxTokens   int
	WorkerPromptTokens int
	WorkerMaxTokens    int
	PerRequestCeiling  time.Duration
	SuiteCeiling       time.Duration
}

func DefaultBudget() Budget {
	return Budget{
		PrefillSizes:         []int{1000, 4000, 8000, 16000, 40000},
		ThinkingPromptTokens: 1200,
		ThinkingMaxTokens:    300,
		QueueSize:            4,
		QueuePromptTokens:    24,
		QueueMaxTokens:       16,
		PrefillMaxTokens:     8,
		WorkerPromptTokens:   40000,
		WorkerMaxTokens:      2000,
		// 20.61 s was the slowest prefill row measured (13:48:13 UTC), against a 90 s ceiling: 4.4 times the
		// measured headroom for the queue a live session puts in front of a probe. A worker row uses twice
		// this ceiling, stated in WorkerCeiling.
		PerRequestCeiling: 90 * time.Second,
		SuiteCeiling:      300 * time.Second,
	}
}

// ChatTimings is the block the engine itself reports for one request. The engine answers with the
// llama.cpp timing shape: prompt_ms and prompt_per_second for prefill, predicted_ms and
// predicted_per_second for generation, and the speculative-decoding counters draft_n and draft_n_accepted.
type ChatTimings struct {
	PromptTokens       int     `json:"prompt_n"`
	PromptMS           float64 `json:"prompt_ms"`
	PromptPerSecond    float64 `json:"prompt_per_second"`
	PredictedTokens    int     `json:"predicted_n"`
	PredictedMS        float64 `json:"predicted_ms"`
	PredictedPerSecond float64 `json:"predicted_per_second"`
	DraftN             int     `json:"draft_n"`
	DraftAccepted      int     `json:"draft_n_accepted"`
}

type chatResponse struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Role             string `json:"role"`
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
	Timings ChatTimings `json:"timings"`
}

type probeRequest struct {
	Label     string
	Effort    string
	Prompt    string
	MaxTokens int
	NamedSize int
}

type ProbeRow struct {
	Label            string
	Effort           string
	PromptChars      int
	PromptTokens     int
	CompletionTokens int
	ReasoningChars   int
	ContentChars     int
	FinishReason     string
	Wall             time.Duration
	// NamedPromptTokens is the prompt size the budget asked for, kept beside the token count the engine
	// measured so a size difference shows up in the row instead of hiding in the label.
	NamedPromptTokens int
	// SubWalls carries the wall of each request inside a probe that sent more than one, so a reader sees
	// the spread and not only the total.
	SubWalls []time.Duration
	Timings  ChatTimings
}

// askEngine sends one chat request and reads one answer. It states the endpoint it asked: this engine
// answers /v1/chat/completions and refuses /v1/completions with 404 (measured 13:28:36 UTC), which is
// consistent with the api field openai-completions the model configuration names. The request carries no
// credential because the engine on this machine answered unauthenticated requests (measured 13:29:03 UTC).
func askEngine(ctx context.Context, baseURL, model string, req probeRequest, client *http.Client) (ProbeRow, error) {
	out := ProbeRow{Label: req.Label, Effort: req.Effort, PromptChars: len(req.Prompt), NamedPromptTokens: req.NamedSize}
	endpoint := strings.TrimSuffix(baseURL, "/") + "/chat/completions"
	payload := map[string]any{
		"model":       model,
		"messages":    []map[string]any{{"role": "user", "content": req.Prompt}},
		"max_tokens":  req.MaxTokens,
		"temperature": 0,
	}
	if req.Effort != "" {
		payload["reasoning_effort"] = req.Effort
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return out, fmt.Errorf("cannot build the probe request for %s: %w", req.Label, err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(body)))
	if err != nil {
		return out, fmt.Errorf("cannot build the probe call to %s: %w", endpoint, err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	started := time.Now()
	resp, err := client.Do(httpReq)
	if err != nil {
		out.Wall = time.Since(started)
		return out, fmt.Errorf("the probe %s cannot reach %s: %w", req.Label, endpoint, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		out.Wall = time.Since(started)
		return out, fmt.Errorf("the probe %s got %s from %s", req.Label, resp.Status, endpoint)
	}
	var answer chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		out.Wall = time.Since(started)
		return out, fmt.Errorf("the probe %s got an unreadable answer from %s: %w", req.Label, endpoint, err)
	}
	out.Wall = time.Since(started)
	if len(answer.Choices) == 0 {
		return out, fmt.Errorf("the probe %s got no choice from %s", req.Label, endpoint)
	}
	out.PromptTokens = answer.Usage.PromptTokens
	if out.PromptTokens == 0 {
		out.PromptTokens = answer.Timings.PromptTokens
	}
	out.CompletionTokens = answer.Usage.CompletionTokens
	out.ReasoningChars = len(answer.Choices[0].Message.ReasoningContent)
	out.ContentChars = len(answer.Choices[0].Message.Content)
	out.FinishReason = answer.Choices[0].FinishReason
	out.Timings = answer.Timings
	return out, nil
}

// promptForTokens builds a prompt of a named token size. The unit is one token on this engine: 20000
// units of "hello " came back as 20012 prompt tokens and 40000 units as 40012 (both measured 13:35:45
// UTC), so the size the budget names and the size the engine measures differ only by the prompt wrapper.
func promptForTokens(tokens int) string {
	unit := "hello "
	repeat := tokens
	if repeat < 1 {
		repeat = 1
	}
	return strings.Repeat(unit, repeat)
}

// ThinkingProbe runs the pair the row names: thinking off spelled the way this engine wants it, and the
// level the machine names as its default. The level reached the engine through reasoning_effort only:
// chat_template_kwargs is measured not honoured (design.md Context). The measured pair also carries the
// vendor default low as a third row, because the derivation reads the cost of raising a worker level and
// the vendor default is the level a worker gets when nobody names one.
func ThinkingProbe(ctx context.Context, baseURL, model string, cfg ModelConfig, b Budget, client *http.Client) ([]ProbeRow, error) {
	levels := []string{"off", cfg.DefaultThinkingLevel, "low"}
	rows := make([]ProbeRow, 0, len(levels))
	seen := map[string]bool{}
	for i, level := range levels {
		if level == "" || seen[level] {
			continue
		}
		seen[level] = true
		effort := EngineEffortFor(cfg.ThinkingLevelMap, level)
		prompt := "Read this text and answer with one short sentence. " + promptForTokens(b.ThinkingPromptTokens)
		row, err := askWithContext(ctx, b, client, baseURL, model, probeRequest{
			Label:     fmt.Sprintf("thinking-%d-%s", i+1, level),
			Effort:    effort,
			Prompt:    prompt,
			MaxTokens: b.ThinkingMaxTokens,
		})
		if err != nil {
			return rows, err
		}
		row.Effort = effort
		rows = append(rows, row)
	}
	if len(rows) < 2 {
		return rows, fmt.Errorf("the thinking probe needs two levels to compare and this machine names only %q; pass -thinking-level to name the second", levels[0])
	}
	return rows, nil
}

// EngineEffortFor spells a thinking level the way the model entry says this engine wants it. The map on
// this machine names off to none, low to low, medium to medium, high to high and max to xhigh (read from
// ~/.pi/agent/models.json at 13:44:55 UTC), and the live suite run proved the map is load-bearing: the
// thinking probe asked for the level the settings name as the default and the engine was handed xhigh
// (measured 13:43:16 UTC). A level the map does not name is passed unchanged.
func EngineEffortFor(m map[string]string, level string) string {
	if effort, ok := m[level]; ok && effort != "" {
		return effort
	}
	return level
}

// PrefillProbe measures prefill at the named prompt sizes with generation held at its smallest, because a
// worker prompt bound is about the cost of reading a prompt, not of writing an answer. The engine reports
// its own prefill time, so the row carries both the measured wall and the engine-reported prefill.
func PrefillProbe(ctx context.Context, baseURL, model string, b Budget, client *http.Client) ([]ProbeRow, error) {
	rows := make([]ProbeRow, 0, len(b.PrefillSizes))
	for i, size := range b.PrefillSizes {
		row, err := askWithContext(ctx, b, client, baseURL, model, probeRequest{
			Label:     fmt.Sprintf("prefill-%d-of-%d", i+1, len(b.PrefillSizes)),
			NamedSize: size,
			Prompt:    promptForTokens(size),
			MaxTokens: b.PrefillMaxTokens,
			Effort:    "none",
		})
		if err != nil {
			return rows, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// QueueProbe measures what a queue costs on this engine: the same small request sent QueueSize times at
// once, then the same number sent one after another. The engine serves one slot, so the comparison is what
// tells a reader whether a worker running beside a live session waits or shares.
func QueueProbe(ctx context.Context, baseURL, model string, b Budget, client *http.Client) (ProbeRow, ProbeRow, error) {
	empty := ProbeRow{}
	if b.QueueSize < 2 {
		return empty, empty, fmt.Errorf("the queue probe needs at least 2 requests and the budget names %d", b.QueueSize)
	}
	prompt := promptForTokens(b.QueuePromptTokens)
	results := make([]ProbeRow, b.QueueSize)
	errs := make([]error, b.QueueSize)
	started := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < b.QueueSize; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i], errs[i] = askOnce(context.WithoutCancel(ctx), b.PerRequestCeiling, client, baseURL, model, probeRequest{
				Label: fmt.Sprintf("queue-parallel-%d", i+1), Prompt: prompt, MaxTokens: b.QueueMaxTokens, Effort: "none",
			})
		}(i)
	}
	wg.Wait()
	all := ProbeRow{Label: "queue-parallel-all", Effort: "none", PromptChars: len(prompt)}
	all.Wall = time.Since(started)
	for i := 0; i < b.QueueSize; i++ {
		if errs[i] != nil {
			return empty, empty, errs[i]
		}
		all.SubWalls = append(all.SubWalls, results[i].Wall)
		all.CompletionTokens += results[i].CompletionTokens
		all.PromptTokens += results[i].PromptTokens
	}
	serial := ProbeRow{Label: "queue-serial", Effort: "none", PromptChars: len(prompt)}
	for i := 0; i < b.QueueSize; i++ {
		row, err := askOnce(ctx, b.PerRequestCeiling, client, baseURL, model, probeRequest{
			Label: fmt.Sprintf("queue-serial-%d", i+1), Prompt: prompt, MaxTokens: b.QueueMaxTokens, Effort: "none",
		})
		if err != nil {
			return empty, empty, err
		}
		serial.Wall += row.Wall
		serial.SubWalls = append(serial.SubWalls, row.Wall)
		serial.CompletionTokens += row.CompletionTokens
		serial.PromptTokens += row.PromptTokens
	}
	return all, serial, nil
}

// WorkerProbe measures the cost of one worker-shaped request: the largest prompt the configuration can
// hand a background worker, with an answer long enough to be a real answer, and thinking spelled the way
// the machine maps thinking off. The prefill rows cap generation at 8 tokens on purpose, so they measure
// the cost of reading a prompt and never the cost of a worker attempt. This row is what a worker timeout
// has to be derived from.
func WorkerProbe(ctx context.Context, baseURL, model string, cfg ModelConfig, b Budget, client *http.Client) (ProbeRow, error) {
	if b.WorkerPromptTokens <= 0 || b.WorkerMaxTokens <= 0 {
		return ProbeRow{}, fmt.Errorf("the worker probe names no prompt size and no answer cap: the budget names %d and %d", b.WorkerPromptTokens, b.WorkerMaxTokens)
	}
	row, err := askOnce(ctx, b.WorkerCeiling(), client, baseURL, model, probeRequest{
		Label:     "worker-attempt",
		Effort:    EngineEffortFor(cfg.ThinkingLevelMap, "off"),
		Prompt:    "Summarise this text as a compact record of what happened. " + promptForTokens(b.WorkerPromptTokens),
		MaxTokens: b.WorkerMaxTokens,
		NamedSize: b.WorkerPromptTokens,
	})
	if err != nil {
		return row, err
	}
	// No second ceiling check here: askOnce already holds this row to WorkerCeiling, and a second copy of
	// the same rule in one function is a rule that can drift out of agreement with itself.
	return row, nil
}

// WorkerCeiling is the wall a worker-shaped row may take: twice the prefill ceiling, because a worker row
// pays for a full prompt and a full answer. The measured worker row took 60.9 s (row 4.5) against 20.61 s
// for the slowest prefill row, so a ceiling sized for a prefill row is not a ceiling for this one.
func (b Budget) WorkerCeiling() time.Duration {
	return 2 * b.PerRequestCeiling
}

// refusedCeiling states one refusal sentence in both places a wall ceiling can fire, so a reader reads the
// same wording whichever probe the ceiling stopped.
func refusedCeiling(label string, wall, ceiling time.Duration) error {
	return fmt.Errorf("the probe %s waited %s against its ceiling of %s, so the measurement is refused rather than believed", label, wall.Round(time.Millisecond), ceiling)
}

func askWithContext(ctx context.Context, b Budget, client *http.Client, baseURL, model string, req probeRequest) (ProbeRow, error) {
	row, err := askOnce(ctx, b.PerRequestCeiling, client, baseURL, model, req)
	if err != nil {
		return row, err
	}
	if row.Wall > b.PerRequestCeiling {
		return row, refusedCeiling(req.Label, row.Wall, b.PerRequestCeiling)
	}
	return row, nil
}

// askOnce sends one request under the ceiling the caller names. The caller names it because the ceilings
// are not one number: a prefill row, a thinking row and a queue row are held to PerRequestCeiling, and a
// worker row is held to WorkerCeiling (Budget.WorkerCeiling). The ceiling passed here is also the number a
// refusal names, so the rule and the report read the same value.
func askOnce(ctx context.Context, ceiling time.Duration, client *http.Client, baseURL, model string, req probeRequest) (ProbeRow, error) {
	if client == nil {
		client = &http.Client{Timeout: ceiling}
	}
	callCtx, cancel := context.WithTimeout(ctx, ceiling)
	defer cancel()
	row, err := askEngine(callCtx, baseURL, model, req, client)
	// A ceiling that fired during the request is named here rather than left to the http client, because the
	// requirement says the report names the wait the measurement caused and the ceiling that bounded it.
	if callCtx.Err() == context.DeadlineExceeded {
		return row, fmt.Errorf("the probe %s did not answer inside its ceiling of %s, so the measurement is refused rather than believed", req.Label, ceiling)
	}
	return row, err
}

// PromptFingerprint names a probe prompt without carrying its text into the stored record: the same
// measurement on two machines is only comparable when the prompts were the same.
func PromptFingerprint(prompt string) string {
	sum := sha256.Sum256([]byte(prompt))
	return hex.EncodeToString(sum[:8])
}

// Measurement is one bounded run of the suite: the three probes, the budget that bounded them, the wall
// each probe waited, and the fingerprint of the prompts that produced the numbers.
type Measurement struct {
	// Worker is the one row measured as a worker attempt: a full prompt and a full answer.
	Thinking      []ProbeRow
	Prefill       []ProbeRow
	Worker        ProbeRow
	QueueParallel ProbeRow
	QueueSerial   ProbeRow
	Budget        Budget
	EngineBase    string
	ModelID       string
	Started       time.Time
	WallTotal     time.Duration
	Fingerprints  map[string]string
}

// RunMeasurement runs the suite against one engine inside the budget. A ceiling that fires is reported as
// the reason the measurement stopped, not as an empty result, and the rows produced before the ceiling are
// carried back so a reader can see how far the suite got.
func RunMeasurement(ctx context.Context, baseURL, model string, cfg ModelConfig, b Budget, client *http.Client) (Measurement, error) {
	m := Measurement{Budget: b, EngineBase: baseURL, ModelID: model, Started: time.Now().UTC()}
	if client == nil {
		client = &http.Client{Timeout: b.PerRequestCeiling}
	}
	if b.SuiteCeiling > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, b.SuiteCeiling)
		defer cancel()
	}
	thinking, err := ThinkingProbe(ctx, baseURL, model, cfg, b, client)
	m.Thinking = thinking
	if err != nil {
		return m, withCeiling(err, ctx, b)
	}
	prefill, err := PrefillProbe(ctx, baseURL, model, b, client)
	m.Prefill = prefill
	if err != nil {
		return m, withCeiling(err, ctx, b)
	}
	worker, workerErr := WorkerProbe(ctx, baseURL, model, cfg, b, client)
	m.Worker = worker
	if workerErr != nil {
		return m, withCeiling(workerErr, ctx, b)
	}
	parallel, serial, err := QueueProbe(ctx, baseURL, model, b, client)
	m.QueueParallel = parallel
	m.QueueSerial = serial
	if err != nil {
		return m, withCeiling(err, ctx, b)
	}
	m.Fingerprints = map[string]string{
		"thinking": PromptFingerprint(promptForTokens(b.ThinkingPromptTokens)),
		"queue":    PromptFingerprint(promptForTokens(b.QueuePromptTokens)),
		"prefill":  PromptFingerprint(promptForTokens(b.PrefillSizes[0])),
	}
	m.WallTotal = time.Since(m.Started)
	return m, nil
}

func withCeiling(err error, ctx context.Context, b Budget) error {
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("%w; the suite ceiling of %s is what stopped it", err, b.SuiteCeiling)
	}
	return err
}

// MeasureReport is the reader-facing text of one measurement. It names the budget that bounded the run, the
// wall each probe waited, the rate the engine reported for itself, and the caveat a reader needs before any
// of it becomes a configuration number: the engine serves one slot, and a live session may have queued in
// front of a probe.
func MeasureReport(m Measurement) string {
	lines := []string{
		"measurement against " + m.EngineBase + " for " + m.ModelID + " started " + m.Started.Format("2006-01-02T15:04:05Z"),
		"budget: " + fmt.Sprintf("%d", len(m.Budget.PrefillSizes)) + " prefill sizes up to " + fmt.Sprintf("%d", largest(m.Budget.PrefillSizes)) + " tokens, a worker row of " + fmt.Sprintf("%d", m.Budget.WorkerPromptTokens) + " tokens with an answer capped at " + fmt.Sprintf("%d", m.Budget.WorkerMaxTokens) + " tokens, generation capped at " + fmt.Sprintf("%d", m.Budget.PrefillMaxTokens) + " tokens on a prefill row, " + fmt.Sprintf("%d", m.Budget.QueueSize) + " concurrent requests, ceiling " + m.Budget.PerRequestCeiling.String() + " per prefill request, " + m.Budget.WorkerCeiling().String() + " for a worker row and " + m.Budget.SuiteCeiling.String() + " for the suite",
	}
	for _, row := range m.Thinking {
		lines = append(lines, fmt.Sprintf("%s: effort %s, %d prompt tokens, %d completion tokens, %d reasoning characters, %d answer characters, waited %s", row.Label, quoteOr(row.Effort, "unset"), row.PromptTokens, row.CompletionTokens, row.ReasoningChars, row.ContentChars, row.Wall.Round(time.Millisecond)))
	}
	if cost := ThinkingCost(m.Thinking); cost != "" {
		lines = append(lines, "finding: "+cost)
	}
	for _, row := range m.Prefill {
		lines = append(lines, fmt.Sprintf("%s: %d prompt tokens, engine reports prompt_ms %s (%s tokens per second), generation %s ms, waited %s", row.Label, row.PromptTokens, fmt.Sprintf("%.1f", row.Timings.PromptMS), fmt.Sprintf("%.0f", row.Timings.PromptPerSecond), fmt.Sprintf("%.0f", row.Timings.PredictedMS), row.Wall.Round(time.Millisecond)))
		if finding := PromptSizeFinding(row.NamedPromptTokens, row.PromptTokens); finding != "" {
			lines = append(lines, "finding: "+finding)
		}
	}
	if m.Worker.Label != "" {
		lines = append(lines, workerLine(m.Worker, m.Budget.WorkerCeiling()))
	}
	if m.QueueParallel.Label != "" {
		lines = append(lines, fmt.Sprintf("queue: %d requests at once took %s (spread %s to %s), the same %d in series took %s", m.Budget.QueueSize, m.QueueParallel.Wall.Round(time.Millisecond), shortest(m.QueueParallel.SubWalls), longest(m.QueueParallel.SubWalls), m.Budget.QueueSize, m.QueueSerial.Wall.Round(time.Millisecond)))
	}
	lines = append(lines, "caveat: the engine answers one slot at a time, and a live agent session may have queued in front of these probes, so a wall here is an upper bound and not the cost of an idle engine")
	for _, pair := range sortedFingerprints(m.Fingerprints) {
		lines = append(lines, "prompt fingerprint "+pair[0]+": "+pair[1])
	}
	return strings.Join(lines, "\n")
}

// ThinkingCost states what raising the thinking level from off to the configured level costs on this engine,
// in the two quantities the derivation reads: reasoning characters and completion tokens.
func ThinkingCost(rows []ProbeRow) string {
	var off, other *ProbeRow
	for i := range rows {
		if rows[i].Effort == "none" || rows[i].Effort == "off" {
			off = &rows[i]
			continue
		}
		if other == nil || rows[i].ReasoningChars > other.ReasoningChars {
			other = &rows[i]
		}
	}
	if off == nil || other == nil {
		return ""
	}
	return fmt.Sprintf("thinking at %s produced %d reasoning characters and %d completion tokens against %d and %d at %s, and took %s against %s", other.Effort, other.ReasoningChars, other.CompletionTokens, off.ReasoningChars, off.CompletionTokens, off.Effort, other.Wall.Round(time.Millisecond), off.Wall.Round(time.Millisecond))
}

// PromptSizeFinding names a prompt that came out a different size from the one the budget named, in the
// size the engine measured. A prompt that is more than 2 percent off its named size is a finding, not a
// rounding detail, because a derivation that reads a 40000-token prefill cost has to know it measured 6678.
func PromptSizeFinding(named, measured int) string {
	if named <= 0 || measured <= 0 {
		return ""
	}
	limit := named * 2 / 100
	if limit < 64 {
		limit = 64
	}
	gap := measured - named
	if gap < 0 {
		gap = -gap
	}
	if gap <= limit {
		return ""
	}
	return fmt.Sprintf("the probe asked for %d prompt tokens and the engine measured %d, so this row does not describe a %d-token prompt", named, measured, named)
}

// workerLine states one worker row: what it asked for, what the engine measured, and what the row cost.
func workerLine(row ProbeRow, ceiling time.Duration) string {
	return fmt.Sprintf("%s: effort %s, asked for %d prompt tokens and the engine measured %d, %d completion tokens, %d reasoning characters, engine reports prompt_ms %s at %s tokens per second and generation %s at %s tokens per second, waited %s against a ceiling of %s",
		row.Label, quoteOr(row.Effort, "unset"), row.NamedPromptTokens, row.PromptTokens, row.CompletionTokens, row.ReasoningChars,
		fmt.Sprintf("%.1f", row.Timings.PromptMS), fmt.Sprintf("%.0f", row.Timings.PromptPerSecond),
		fmt.Sprintf("%.0f", row.Timings.PredictedMS), fmt.Sprintf("%.0f", row.Timings.PredictedPerSecond),
		row.Wall.Round(time.Millisecond), ceiling.Round(time.Millisecond))
}

func quoteOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func largest(values []int) int {
	top := 0
	for _, value := range values {
		if value > top {
			top = value
		}
	}
	return top
}

func shortest(walls []time.Duration) time.Duration {
	best := time.Duration(0)
	for _, wall := range walls {
		if best == 0 || wall < best {
			best = wall
		}
	}
	return best.Round(time.Millisecond)
}

func longest(walls []time.Duration) time.Duration {
	best := time.Duration(0)
	for _, wall := range walls {
		if wall > best {
			best = wall
		}
	}
	return best.Round(time.Millisecond)
}

func sortedFingerprints(m map[string]string) [][2]string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([][2]string, 0, len(keys))
	for _, key := range keys {
		out = append(out, [2]string{key, m[key]})
	}
	return out
}
