package tune

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// The fixtures below are bodies this engine actually answered, recorded at 13:35:45 UTC on
// 2026-11-05 from /tmp/livebodies.json. usage and timings are copied verbatim. The message text of the
// thinking pair was recorded as its length (435 reasoning characters and 12 answer characters at max, 15
// completion tokens and no reasoning at off) because the recording step dropped the text to keep the
// fixture small, so the fixture re-expands the message to exactly those lengths.
const recordedUsageNone = `{"prompt_tokens": 262, "completion_tokens": 15, "total_tokens": 277}`
const recordedTimingsNone = `{"cache_n": 0, "prompt_n": 262, "prompt_ms": 899.4, "prompt_per_second": 291.3, "predicted_n": 15, "predicted_ms": 290.6, "predicted_per_second": 51.6, "draft_n": 9, "draft_n_accepted": 8}`
const recordedUsageMax = `{"prompt_tokens": 302, "completion_tokens": 96, "total_tokens": 398}`
const recordedTimingsMax = `{"cache_n": 0, "prompt_n": 302, "prompt_ms": 866.6, "prompt_per_second": 348.5, "predicted_n": 96, "predicted_ms": 1477.2, "predicted_per_second": 65.0, "draft_n": 55, "draft_n_accepted": 52}`
const recordedUsagePrefill = `{"prompt_tokens": 40012, "completion_tokens": 8, "total_tokens": 40020}`
const recordedTimingsPrefill = `{"cache_n": 0, "prompt_n": 40012, "prompt_ms": 20825.0, "prompt_per_second": 1921.3, "predicted_n": 8, "predicted_ms": 129.1, "predicted_per_second": 62.0, "draft_n": 3, "draft_n_accepted": 3}`

type recordedAnswer struct {
	promptTokens     int
	completionTokens int
	promptMS         float64
	promptPerSecond  float64
	completionMS     float64
	draftN           int
	draftAccepted    int
	reasoningChars   int
	contentChars     int
}

// Each row below is one recorded answer: prompt_tokens, completion_tokens, prompt_ms, prompt_per_second,
// predicted_ms, draft_n, draft_n_accepted, reasoning characters, answer characters. The four recorded rows
// copy the bodies this engine answered at 13:35:45 UTC, except answerLow, taken from the first thinking
// measurement at 13:30:23 UTC, which was recorded without a timings dump, so its engine-side numbers are 0.
var answerNone = recordedAnswer{262, 15, 899.4, 291.3, 290.6, 9, 8, 0, 63}
var answerMax = recordedAnswer{302, 96, 866.6, 348.5, 1477.2, 55, 52, 435, 12}
var answerLow = recordedAnswer{460, 72, 0, 0, 0, 0, 0, 291, 39}
var answerPrefill = recordedAnswer{40012, 8, 20825.0, 1921.3, 129.1, 3, 3, 0, 8}
var answerQueue = recordedAnswer{19, 2, 190.0, 36.8, 57.3, 4, 1, 0, 2}

func (a recordedAnswer) body() string {
	usage := fmt.Sprintf(`{"prompt_tokens": %d, "completion_tokens": %d, "total_tokens": %d}`, a.promptTokens, a.completionTokens, a.promptTokens+a.completionTokens)
	timings := fmt.Sprintf(`{"cache_n": 0, "prompt_n": %d, "prompt_ms": %.1f, "prompt_per_second": %.1f, "predicted_n": %d, "predicted_ms": %.1f, "predicted_per_second": 50.0, "draft_n": %d, "draft_n_accepted": %d}`, a.promptTokens, a.promptMS, a.promptPerSecond, a.completionTokens, a.completionMS, a.draftN, a.draftAccepted)
	msg := map[string]any{"role": "user", "content": strings.Repeat("x", a.contentChars)}
	if a.reasoningChars > 0 {
		msg["reasoning_content"] = strings.Repeat("r", a.reasoningChars)
	}
	body := map[string]any{
		"model":   "qwen3.8-flash-next-iq3_xxs",
		"object":  "chat.completion",
		"usage":   json.RawMessage(usage),
		"timings": json.RawMessage(timings),
		"choices": []any{map[string]any{"finish_reason": "stop", "index": 0, "message": msg}},
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

type probeLog struct {
	paths   []string
	bodies  []map[string]any
	auth    []string
	sleep   time.Duration
	answers []recordedAnswer
}

func (l *probeLog) handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		l.paths = append(l.paths, r.URL.Path)
		l.bodies = append(l.bodies, payload)
		l.auth = append(l.auth, r.Header.Get("Authorization"))
		if l.sleep > 0 {
			time.Sleep(l.sleep)
		}
		answer := answerQueue
		if len(l.answers) > 0 {
			index := len(l.paths) - 1
			if index >= len(l.answers) {
				index = len(l.answers) - 1
			}
			answer = l.answers[index]
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(answer.body()))
	}
}

func testConfig() ModelConfig {
	return ModelConfig{
		Provider:             "strata",
		ModelID:              "qwen3.8-flash-next-iq3_xxs",
		BaseURL:              "http://127.0.0.1:8080/v1",
		API:                  "openai-completions",
		DefaultThinkingLevel: "max",
		// The map is the one this machine carries, read from ~/.pi/agent/models.json at 13:44:55 UTC.
		ThinkingLevelMap: map[string]string{
			"off":    "none",
			"low":    "low",
			"medium": "medium",
			"high":   "high",
			"max":    "xhigh",
		},
	}
}

func testBudget() Budget {
	b := DefaultBudget()
	b.PrefillSizes = []int{1000, 4000}
	b.ThinkingPromptTokens = 60
	b.QueuePromptTokens = 24
	return b
}

func TestThinkingProbeSpellsLevelsTheWayTheEngineWants(t *testing.T) {
	log := &probeLog{answers: []recordedAnswer{answerNone, answerMax, answerLow}}
	server := httptest.NewServer(log.handler())
	defer server.Close()
	rows, err := ThinkingProbe(context.Background(), server.URL+"/v1", "qwen3.8-flash-next-iq3_xxs", testConfig(), testBudget(), server.Client())
	if err != nil {
		t.Fatalf("ThinkingProbe: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("thinking probe produced %d rows and the machine names off, max and the vendor default low", len(rows))
	}
	// max becomes xhigh because the model entry names that spelling, which the live suite confirmed at 13:43:16 UTC.
	want := []string{"none", "xhigh", "low"}
	for i, row := range rows {
		if row.Effort != want[i] {
			t.Errorf("row %d carried effort %q, want %q: the model entry maps off to none and an unmapped level is passed unchanged", i, row.Effort, want[i])
		}
	}
	for _, path := range log.paths {
		if path != "/v1/chat/completions" {
			t.Errorf("the probe asked %s; this engine answers /v1/chat/completions and refuses /v1/completions with 404 (measured 13:28:36 UTC)", path)
		}
	}
	for _, body := range log.bodies {
		if _, ok := body["reasoning_effort"]; !ok {
			t.Errorf("the probe sent no reasoning_effort: %v", body)
		}
		if _, ok := body["chat_template_kwargs"]; ok {
			t.Errorf("the probe sent chat_template_kwargs, which is measured not honoured on this engine: %v", body)
		}
	}
	for _, header := range log.auth {
		if header != "" {
			t.Errorf("the probe sent a credential %q, and the engine on this machine answered unauthenticated requests (measured 13:29:03 UTC)", header)
		}
	}
	if rows[0].ReasoningChars != 0 || rows[1].ReasoningChars != 435 {
		t.Errorf("reasoning characters read %d and %d, want 0 at none and 435 at max (recorded 13:35:45 UTC)", rows[0].ReasoningChars, rows[1].ReasoningChars)
	}
}

func TestThinkingCostNamesReasoningCharactersAndCompletionTokens(t *testing.T) {
	log := &probeLog{answers: []recordedAnswer{answerNone, answerMax, answerLow}}
	server := httptest.NewServer(log.handler())
	defer server.Close()
	rows, err := ThinkingProbe(context.Background(), server.URL, "qwen3.8-flash-next-iq3_xxs", testConfig(), testBudget(), server.Client())
	if err != nil {
		t.Fatalf("ThinkingProbe: %v", err)
	}
	cost := ThinkingCost(rows)
	want := []string{"435 reasoning characters", "96 completion tokens", "against 0 and 15 at none"}
	for _, piece := range want {
		if !strings.Contains(cost, piece) {
			t.Errorf("the cost text %q does not carry %q", cost, piece)
		}
	}
}

func TestPrefillProbeCarriesTheNumbersTheEngineReportedAboutItself(t *testing.T) {
	b := testBudget()
	b.PrefillSizes = []int{40000}
	log := &probeLog{answers: []recordedAnswer{answerPrefill}}
	server := httptest.NewServer(log.handler())
	defer server.Close()
	rows, err := PrefillProbe(context.Background(), server.URL+"/v1", "qwen3.8-flash-next-iq3_xxs", b, server.Client())
	if err != nil {
		t.Fatalf("PrefillProbe: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("prefill probe produced %d rows for 1 named size", len(rows))
	}
	row := rows[0]
	if row.PromptTokens != 40012 {
		t.Errorf("prompt tokens read %d, want 40012 (recorded 13:35:45 UTC)", row.PromptTokens)
	}
	if row.Timings.PromptMS != 20825.0 || row.Timings.PromptPerSecond != 1921.3 {
		t.Errorf("engine timings read %s ms at %s tokens per second, want 20825.0 at 1921.3", fmt.Sprintf("%.1f", row.Timings.PromptMS), fmt.Sprintf("%.1f", row.Timings.PromptPerSecond))
	}
	if row.Timings.DraftN != 3 {
		t.Errorf("draft_n read %d, want 3: the engine reports its speculative decoding counters and the report carries them", row.Timings.DraftN)
	}
	if row.Timings.PredictedMS <= 0 {
		t.Errorf("generation time read %s, want a positive number read from the engine answer", fmt.Sprintf("%.1f", row.Timings.PredictedMS))
	}
}

func TestAProbeRowOverTheCeilingIsRefused(t *testing.T) {
	b := testBudget()
	b.PrefillSizes = []int{1000}
	b.PerRequestCeiling = 20 * time.Millisecond
	log := &probeLog{sleep: 80 * time.Millisecond, answers: []recordedAnswer{answerQueue}}
	server := httptest.NewServer(log.handler())
	defer server.Close()
	_, err := PrefillProbe(context.Background(), server.URL+"/v1", "qwen3.8-flash-next-iq3_xxs", b, server.Client())
	if err == nil {
		t.Fatalf("the suite accepted a row that took longer than its ceiling of %s", b.PerRequestCeiling)
	}
	for _, piece := range []string{"refused rather than believed", "20ms"} {
		if !strings.Contains(err.Error(), piece) {
			t.Errorf("the refusal %q does not carry %q: the report has to name the ceiling that stopped a measurement", err.Error(), piece)
		}
	}
}

func TestQueueProbeSeparatesTheCostOfAQueueFromTheCostOfASeries(t *testing.T) {
	b := testBudget()
	b.QueueSize = 3
	log := &probeLog{sleep: 60 * time.Millisecond, answers: []recordedAnswer{answerQueue}}
	server := httptest.NewServer(log.handler())
	defer server.Close()
	parallel, serial, err := QueueProbe(context.Background(), server.URL+"/v1", "qwen3.8-flash-next-iq3_xxs", b, server.Client())
	if err != nil {
		t.Fatalf("QueueProbe: %v", err)
	}
	if len(parallel.SubWalls) != 3 || len(serial.SubWalls) != 3 {
		t.Fatalf("the queue rows carry %d and %d per-request walls, want 3 and 3 so a reader sees the spread", len(parallel.SubWalls), len(serial.SubWalls))
	}
	if parallel.Wall >= serial.Wall {
		t.Errorf("3 requests at once took %s and the same 3 in series took %s; a fake engine that sleeps per request makes the series the slower one, so a comparison that says otherwise is measuring the wrong thing", parallel.Wall, serial.Wall)
	}
}

func TestQueueProbeRefusesABudgetTooSmallToCompareAnything(t *testing.T) {
	b := testBudget()
	b.QueueSize = 1
	server := httptest.NewServer((&probeLog{}).handler())
	defer server.Close()
	_, _, err := QueueProbe(context.Background(), server.URL, "x", b, server.Client())
	if err == nil || !strings.Contains(err.Error(), "names 1") {
		t.Fatalf("queue probe with a budget of 1 returned %v; it has to refuse and name the number", err)
	}
}

func TestTheSuiteCeilingIsNamedWhenItStopsARun(t *testing.T) {
	b := testBudget()
	b.PrefillSizes = []int{1000, 1000, 1000, 1000}
	b.ThinkingPromptTokens = 12
	b.SuiteCeiling = 60 * time.Millisecond
	log := &probeLog{sleep: 50 * time.Millisecond, answers: []recordedAnswer{answerQueue}}
	server := httptest.NewServer(log.handler())
	defer server.Close()
	m, err := RunMeasurement(context.Background(), server.URL, "x", testConfig(), b, server.Client())
	if err == nil {
		t.Fatalf("the suite ran past its ceiling of %s and returned no error", b.SuiteCeiling)
	}
	if !strings.Contains(err.Error(), "suite ceiling of 60ms") {
		t.Errorf("the refusal %q does not name the suite ceiling that stopped the run", err.Error())
	}
	if len(m.Prefill) == 0 && len(m.Thinking) == 0 {
		t.Errorf("the run came back with no rows at all; a stopped suite has to carry how far it got (%+v)", m)
	}
}

func TestDefaultBudgetCarriesTheNumbersTheMeasuredRunProduced(t *testing.T) {
	b := DefaultBudget()
	wantSizes := []int{1000, 4000, 8000, 16000, 40000}
	if len(b.PrefillSizes) != len(wantSizes) {
		t.Fatalf("prefill sizes %v, want %v as written in tasks.md row 4.1", b.PrefillSizes, wantSizes)
	}
	for i, size := range wantSizes {
		if b.PrefillSizes[i] != size {
			t.Errorf("prefill size %d is %d, want %d", i, b.PrefillSizes[i], size)
		}
	}
	if b.PerRequestCeiling != 90*time.Second {
		t.Errorf("per-request ceiling %s, want 90s: the slowest measured request was 20.98s at 40012 tokens, so the ceiling leaves four times the measured headroom for a queue", b.PerRequestCeiling)
	}
	if b.SuiteCeiling != 300*time.Second {
		t.Errorf("suite ceiling %s, want 300s", b.SuiteCeiling)
	}
	if b.QueueSize != 4 {
		t.Errorf("queue size %d, want 4: four concurrent requests is the number measured on 2026-11-05 and the bridge allows 8 sessions", b.QueueSize)
	}
	if b.ThinkingPromptTokens != 1200 || b.QueuePromptTokens != 24 {
		t.Errorf("thinking and queue prompt sizes are %d and %d tokens, want 1200 and 24: the sizes a budget names are token sizes", b.ThinkingPromptTokens, b.QueuePromptTokens)
	}
	if b.PrefillMaxTokens != 8 {
		t.Errorf("prefill generation cap %d, want 8: a prefill probe has to keep generation tiny so the number it measures is the cost of reading a prompt", b.PrefillMaxTokens)
	}
}

func TestAPromptThatCameOutADifferentSizeIsAFinding(t *testing.T) {
	finding := PromptSizeFinding(40000, 6678)
	want := []string{"asked for 40000 prompt tokens", "measured 6678", "does not describe a 40000-token prompt"}
	for _, piece := range want {
		if !strings.Contains(finding, piece) {
			t.Errorf("the size finding %q does not carry %q: the first live run of this suite made this exact mistake at 13:43:16 UTC", finding, piece)
		}
	}
	if PromptSizeFinding(40000, 40012) != "" {
		t.Errorf("a prompt 12 tokens off its named size of 40000 was reported as a finding; the prompt wrapper accounts for that and the engine measured it")
	}
}

func TestEngineEffortForUsesTheMapThisMachineCarries(t *testing.T) {
	m := testConfig().ThinkingLevelMap
	want := map[string]string{"off": "none", "low": "low", "medium": "medium", "high": "high", "max": "xhigh"}
	for level, expected := range want {
		if got := EngineEffortFor(m, level); got != expected {
			t.Errorf("level %q became %q, want %q as the model entry spells it", level, got, expected)
		}
	}
	if got := EngineEffortFor(m, "ultra"); got != "ultra" {
		t.Errorf("a level the entry does not name became %q, want it passed unchanged so the engine can answer for itself", got)
	}
}

func TestTheWorkerProbeRefusesABudgetThatNamesNoWorkerRow(t *testing.T) {
	server := httptest.NewServer((&probeLog{}).handler())
	defer server.Close()
	b := testBudget()
	b.WorkerPromptTokens = 0
	_, err := WorkerProbe(context.Background(), server.URL+"/v1", "x", testConfig(), b, server.Client())
	if err == nil || !strings.Contains(err.Error(), "names no prompt size") {
		t.Fatalf("the worker probe accepted a budget with no prompt size and returned %v; it has to refuse and name what is missing", err)
	}
}

func TestTheWorkerProbeIsHeldToItsOwnWiderCeiling(t *testing.T) {
	b := testBudget()
	b.WorkerPromptTokens = 10
	b.WorkerMaxTokens = 20
	log := &probeLog{sleep: 300 * time.Millisecond, answers: []recordedAnswer{answerPrefill}}
	server := httptest.NewServer(log.handler())
	defer server.Close()
	// The prefill ceiling is narrowed to 100ms. A worker row is allowed twice it, so a 300ms request
	// outlives the doubled ceiling and the refusal has to name the worker ceiling, not the prefill one.
	b.PerRequestCeiling = 100 * time.Millisecond
	_, err := WorkerProbe(context.Background(), server.URL+"/v1", "x", testConfig(), b, server.Client())
	if err == nil {
		t.Fatalf("a worker row of 300ms was accepted under a ceiling of %s", b.WorkerCeiling())
	}
	if !strings.Contains(err.Error(), "200ms") || !strings.Contains(err.Error(), "refused rather than believed") {
		t.Errorf("the refusal %q does not name the worker ceiling of 200ms (twice the 100ms prefill ceiling)", err.Error())
	}
}

func TestMeasureReportNamesTheBudgetTheWaitsAndTheCaveat(t *testing.T) {
	m := Measurement{
		Budget:     DefaultBudget(),
		EngineBase: "http://127.0.0.1:8080/v1",
		ModelID:    "qwen3.8-flash-next-iq3_xxs",
		Thinking: []ProbeRow{
			{Label: "thinking-1-off", Effort: "none", PromptTokens: 262, CompletionTokens: 15, ReasoningChars: 0, ContentChars: 63, Wall: 1205 * time.Millisecond},
			{Label: "thinking-2-max", Effort: "max", PromptTokens: 302, CompletionTokens: 96, ReasoningChars: 435, ContentChars: 12, Wall: 2347 * time.Millisecond},
			{Label: "thinking-3-low", Effort: "low", PromptTokens: 460, CompletionTokens: 72, ReasoningChars: 291, ContentChars: 39, Wall: 2190 * time.Millisecond},
		},
		Prefill:       []ProbeRow{{Label: "prefill-5-of-5", PromptTokens: 40012, NamedPromptTokens: 40000, CompletionTokens: 8, Wall: 20976 * time.Millisecond, Timings: ChatTimings{PromptTokens: 40012, PromptMS: 20825.0, PromptPerSecond: 1921.3, PredictedMS: 129.1}}},
		Worker:        ProbeRow{Label: "worker-attempt", Effort: "none", NamedPromptTokens: 40000, PromptTokens: 40012, CompletionTokens: 640, ReasoningChars: 0, Wall: 60900 * time.Millisecond, Timings: ChatTimings{PromptTokens: 40012, PromptMS: 20481.3, PromptPerSecond: 1954, PredictedMS: 40000, PredictedPerSecond: 57}},
		QueueParallel: ProbeRow{Label: "queue-parallel-all", Wall: 480 * time.Millisecond, SubWalls: []time.Duration{120 * time.Millisecond, 480 * time.Millisecond, 250 * time.Millisecond, 360 * time.Millisecond}},
		QueueSerial:   ProbeRow{Label: "queue-serial", Wall: 650 * time.Millisecond, SubWalls: []time.Duration{240 * time.Millisecond, 160 * time.Millisecond, 120 * time.Millisecond, 130 * time.Millisecond}},
		Fingerprints:  map[string]string{"queue": "abc123"},
	}
	report := MeasureReport(m)
	want := []string{
		"measurement against http://127.0.0.1:8080/v1 for qwen3.8-flash-next-iq3_xxs",
		"budget: 5 prefill sizes up to 40000 tokens",
		"a worker row of 40000 tokens with an answer capped at 2000 tokens",
		"ceiling 1m30s per prefill request, 3m0s for a worker row and 5m0s for the suite",
		"engine reports prompt_ms 20825.0 (1921 tokens per second)",
		"thinking at max produced 435 reasoning characters and 96 completion tokens against 0 and 15 at none",
		"4 requests at once took 480ms (spread 120ms to 480ms), the same 4 in series took 650ms",
		"caveat: the engine answers one slot at a time",
		"worker-attempt: effort none, asked for 40000 prompt tokens and the engine measured 40012",
		"prompt fingerprint queue: abc123",
	}
	for _, piece := range want {
		if !strings.Contains(report, piece) {
			t.Errorf("the report has no %q:\n%s", piece, report)
		}
	}
}
