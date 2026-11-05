package tune

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// The numbers below are the rows of the live run of 2026-11-05 14:00:23Z to 14:02:54Z, copied from the report
// that run printed: the engine-reported prefill rate of each size band, the worker row (40025 tokens measured,
// 21.004s, engine-reported prompt_ms 20515.8 at 1951 tokens per second), and the thinking rows (0 reasoning
// characters and 15 completion tokens at thinking off against 684 and 154 at the configured level max, spelled
// xhigh for this model entry). The window is the one the engine reports on both endpoints.
func measuredFixture() Measurement {
	return Measurement{
		Thinking: []ProbeRow{
			{Label: "thinking-1-off", Effort: "none", PromptTokens: 1222, CompletionTokens: 15, ReasoningChars: 0, ContentChars: 67, Wall: 26355 * time.Millisecond},
			{Label: "thinking-2-max", Effort: "xhigh", PromptTokens: 1262, CompletionTokens: 154, ReasoningChars: 684, ContentChars: 23, Wall: 32527 * time.Millisecond},
			{Label: "thinking-3-low", Effort: "low", PromptTokens: 1250, CompletionTokens: 54, ReasoningChars: 184, ContentChars: 54, Wall: 30662 * time.Millisecond},
		},
		Prefill: []ProbeRow{
			{Label: "prefill-1-of-5", NamedPromptTokens: 1000, PromptTokens: 1012, Wall: 1226 * time.Millisecond, Timings: ChatTimings{PromptTokens: 1012, PromptMS: 1061.6, PromptPerSecond: 953}},
			{Label: "prefill-2-of-5", NamedPromptTokens: 4000, PromptTokens: 4012, Wall: 3609 * time.Millisecond, Timings: ChatTimings{PromptTokens: 4012, PromptMS: 3467.3, PromptPerSecond: 1157}},
			{Label: "prefill-3-of-5", NamedPromptTokens: 8000, PromptTokens: 8012, Wall: 4493 * time.Millisecond, Timings: ChatTimings{PromptTokens: 8012, PromptMS: 4363.5, PromptPerSecond: 1836}},
			{Label: "prefill-4-of-5", NamedPromptTokens: 16000, PromptTokens: 16012, Wall: 8425 * time.Millisecond, Timings: ChatTimings{PromptTokens: 16012, PromptMS: 8295.0, PromptPerSecond: 1930}},
			{Label: "prefill-5-of-5", NamedPromptTokens: 40000, PromptTokens: 40012, Wall: 20488 * time.Millisecond, Timings: ChatTimings{PromptTokens: 40012, PromptMS: 20350.0, PromptPerSecond: 1966}},
		},
		Worker: ProbeRow{
			Label: "worker-attempt", Effort: "none", NamedPromptTokens: 40000, PromptTokens: 40025, CompletionTokens: 29, ReasoningChars: 0,
			Wall: 21004 * time.Millisecond, Timings: ChatTimings{PromptTokens: 40025, PromptMS: 20515.8, PromptPerSecond: 1951, PredictedMS: 466, PredictedPerSecond: 62},
		},
		QueueParallel: ProbeRow{Label: "queue-parallel", PromptTokens: 19, Wall: 1396 * time.Millisecond},
		QueueSerial:   ProbeRow{Label: "queue-serial", PromptTokens: 19, Wall: 918 * time.Millisecond},
		EngineBase:    "http://127.0.0.1:8080/v1", ModelID: "qwen3.8-flash-next-iq3_xxs",
		Started: time.Date(2026, 11, 5, 14, 0, 23, 0, time.UTC), WallTotal: 151 * time.Second,
	}
}

func measuredWindow() EngineWindow {
	return EngineWindow{HealthMaxContext: 262144, ModelsNCtx: 262144, EngineModel: "qwen3.8-flash-next-iq3_xxs"}
}

// measuredLiveConfig is the configuration this machine carries today, in the keys the derivation looks at, as
// the tuner read the real file at 14:11:16 UTC (41 keys).
func measuredLiveConfig(t *testing.T) EngineConfig {
	t.Helper()
	raw := map[string]any{
		"workerAttemptTimeoutMs":       300000,
		"providerIdleTimeoutMs":        60000,
		"agentMaxTokens":               3000,
		"agentMaxTurns":                4,
		"observeAfterTokens":           40000,
		"reflectAfterTokens":           100000,
		"observerChunkMaxTokens":       40000,
		"reflectorInputMaxTokens":      24000,
		"dropperInputMaxTokens":        20000,
		"observationsPoolMaxTokens":    20000,
		"observationsPoolTargetTokens": 10000,
		"retainedToolOutputMaxTokens":  20000,
		"recallResponseMaxChars":       48000,
		"statusBar":                    true,
		"showWorkerNotifications":      false,
		"compactAfterPreset":           "default",
		"dropperModel":                 map[string]any{"thinking": "off"},
	}
	rawJSON, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("the fixture cannot be built: %v", err)
	}
	path := t.TempDir() + "/pi-blackhole-config.json"
	if err := os.WriteFile(path, rawJSON, 0o600); err != nil {
		t.Fatalf("cannot write the fixture configuration: %v", err)
	}
	cfg, err := ReadEngineConfig(path)
	if err != nil {
		t.Fatalf("the fixture configuration does not read: %v", err)
	}
	return cfg
}

func deriveFixture(t *testing.T) ([]Candidate, Measurement) {
	t.Helper()
	m := measuredFixture()
	cands, err := Derive(m, measuredWindow(), measuredLiveConfig(t), DefaultAllowance())
	if err != nil {
		t.Fatalf("the derivation refused a configuration the measurements reach: %v", err)
	}
	return cands, m
}

func findCandidate(t *testing.T, cands []Candidate, key string) Candidate {
	t.Helper()
	for _, cand := range cands {
		if cand.Key == key {
			return cand
		}
	}
	t.Fatalf("the derivation produced no row for the key %q: every key of the table has to appear in the output", key)
	return Candidate{}
}

func TestWorkerTimeoutComesFromTheMeasuredWorkerRow(t *testing.T) {
	cands, m := deriveFixture(t)
	cand := findCandidate(t, cands, "workerAttemptTimeoutMs")
	// One measured worker attempt cost 21.004s. The contention factor 16 is the next power of two above the
	// 13.5 times inflation measured between the same request shape at 13:48:13Z and at 14:00:23Z. The product
	// 336.06s is rounded up to the next 5 seconds: 340s.
	if got, err := Number(cand.Value, "workerAttemptTimeoutMs"); err != nil || int(got) != 340000 {
		t.Fatalf("the derived worker timeout is %v, want 340000: the measured worker row was %s and the contention factor is 16", cand.Value, m.Worker.Wall.Round(time.Millisecond))
	}
	for _, want := range []string{"21.004s", "40025", "1951", "16"} {
		if !strings.Contains(cand.Inputs, want) {
			t.Errorf("the row that produced the timeout does not name %q; it reads: %s", want, cand.Inputs)
		}
	}
	if !cand.Writable {
		t.Errorf("the worker timeout is marked not writable: a worker timeout is what this tuner is for")
	}
}

func TestAnAffordableLivePromptIsKeptAndSaysWhy(t *testing.T) {
	cands, _ := deriveFixture(t)
	cand := findCandidate(t, cands, "observerChunkMaxTokens")
	if got, err := Number(cand.Value, "observerChunkMaxTokens"); err != nil || int(got) != 40000 {
		t.Fatalf("the observer bound is %v, want the live 40000: the measured cost of a 40000-token prompt at the measured rate 1966 is 20.3s against an allowance of 25s", cand.Value)
	}
	if cand.Changed {
		t.Errorf("the observer bound is marked changed although the measurement says the live value is affordable")
	}
	for _, want := range []string{"1966", "20.3s", "25s", "kept"} {
		if !strings.Contains(cand.Inputs, want) {
			t.Errorf("the row does not name %q: a reader has to see which measured number kept the value; it reads: %s", want, cand.Inputs)
		}
	}
}

func TestAnUnaffordableLivePromptIsLoweredToTheLargestSizeThatWasMeasured(t *testing.T) {
	m := measuredFixture()
	cfg := measuredLiveConfig(t)
	cfg.Values["observerChunkMaxTokens"] = 120000
	cands, err := Derive(m, measuredWindow(), cfg, DefaultAllowance())
	if err != nil {
		t.Fatalf("the derivation refused: %v", err)
	}
	cand := findCandidate(t, cands, "observerChunkMaxTokens")
	got, err := Number(cand.Value, "observerChunkMaxTokens")
	if err != nil || int(got) != 40012 {
		t.Fatalf("the lowered observer bound is %v, want 40012: that is the largest prompt size the suite measured, and a value with no measurement is never written", cand.Value)
	}
	if !cand.Changed {
		t.Errorf("the lowered value is not marked changed")
	}
	for _, want := range []string{"not affordable", "120000", "40012"} {
		if !strings.Contains(cand.Inputs, want) {
			t.Errorf("the row does not name %q: the reader has to see that the live value failed the test; it reads: %s", want, cand.Inputs)
		}
	}
}

func TestThePairingRuleLowersATriggerThatAsksForMoreThanOneBatchHolds(t *testing.T) {
	m := measuredFixture()
	cfg := measuredLiveConfig(t)
	cfg.Values["observeAfterTokens"] = 59000
	cands, err := Derive(m, measuredWindow(), cfg, DefaultAllowance())
	if err != nil {
		t.Fatalf("the derivation refused: %v", err)
	}
	cand := findCandidate(t, cands, "observeAfterTokens")
	if got, err := Number(cand.Value, "observeAfterTokens"); err != nil || int(got) != 40000 {
		t.Fatalf("the trigger is %v, want 40000: the measured warning of 2026-11-05 09:22 UTC says a trigger above the observer batch makes each pass run in several batches", cand.Value)
	}
	if !cand.Changed || !strings.Contains(cand.Inputs, "59000") {
		t.Errorf("the lowered trigger row does not name the value it lowered and why; it reads: %s", cand.Inputs)
	}
}

func TestAReaderFacingKeyIsReportedAndNeverWritten(t *testing.T) {
	cands, _ := deriveFixture(t)
	for _, key := range []string{"statusBar", "showWorkerNotifications", "recallResponseMaxChars", "retainedToolOutputMaxTokens"} {
		cand := findCandidate(t, cands, key)
		if cand.Kind != KindReaderFacing {
			t.Errorf("the key %q has kind %q, want %q", key, cand.Kind, KindReaderFacing)
		}
		if cand.Writable {
			t.Errorf("the key %q is marked writable: a switch the person in front of the chat owns is never written by a tuner", key)
		}
		if cand.Value != cand.Live {
			t.Errorf("the key %q produced %v against the live %v: a reported key keeps the value it reports", key, cand.Value, cand.Live)
		}
	}
	report := DerivationReport(cands)
	for _, key := range []string{"statusBar", "showWorkerNotifications", "recallResponseMaxChars", "retainedToolOutputMaxTokens"} {
		marker := key + " [" + KindReaderFacing + ", reported and not written]"
		if !strings.Contains(report, marker) {
			t.Errorf("the report carries no line %q for the reader-facing key %q", marker, key)
		}
	}
	if !strings.Contains(report, "yes") || !strings.Contains(report, "no") {
		t.Errorf("the report does not show the two switches as yes and no: a reader compares a switch, not a Go value")
	}
}

func TestAnUnderivedKeyNamesTheMeasurementItNeeds(t *testing.T) {
	cands, _ := deriveFixture(t)
	for _, key := range []string{"reflectAfterTokens", "agentMaxTokens", "agentMaxTurns", "providerIdleTimeoutMs"} {
		cand := findCandidate(t, cands, key)
		if cand.Kind != KindUnderived {
			t.Errorf("the key %q has kind %q, want %q", key, cand.Kind, KindUnderived)
		}
		if cand.Writable {
			t.Errorf("the key %q is marked writable although no measurement in the suite reaches it", key)
		}
		if !strings.Contains(cand.Inputs, "kept at the live value") || !strings.Contains(cand.Inputs, "measurement") {
			t.Errorf("the row for %q does not name the measurement it needs; it reads: %s", key, cand.Inputs)
		}
		if cand.Value != cand.Live {
			t.Errorf("the key %q produced %v against the live %v: an underived key is kept, not moved", key, cand.Value, cand.Live)
		}
	}
}

func TestThePoolTargetIsStatedAndNotWritten(t *testing.T) {
	cands, _ := deriveFixture(t)
	cand := findCandidate(t, cands, "observationsPoolTargetTokens")
	if got, err := Number(cand.Value, "observationsPoolTargetTokens"); err != nil || int(got) != 10000 {
		t.Fatalf("the pool target is %v, want 10000: half of the pool maximum 20000", cand.Value)
	}
	if cand.Writable {
		t.Errorf("the pool target is marked writable: vendor docs/CONFIG.md:434-440 records that the loader resets this key to floor(max/2), so writing it changes nothing")
	}
	if !strings.Contains(cand.Inputs, "CONFIG.md:434-440") {
		t.Errorf("the row does not name the vendor reset that makes the stored value a no-op; it reads: %s", cand.Inputs)
	}
}

func TestTheStageThinkingRowNamesBothSidesOfTheThinkingMeasurement(t *testing.T) {
	cands, _ := deriveFixture(t)
	cand := findCandidate(t, cands, "dropperModel")
	if !cand.Writable {
		t.Errorf("the stage thinking entry is marked not writable: it is the entry the standing decision of 2026-11-05 puts on the session model with thinking off")
	}
	for _, want := range []string{"0 reasoning characters and 15 completion tokens against 684 and 154", "max", "xhigh"} {
		if !strings.Contains(cand.Inputs, want) {
			t.Errorf("the stage row does not name %q; the reader has to see both sides of the measured thinking cost; it reads: %s", want, cand.Inputs)
		}
	}
}

func TestTheDerivationCarriesNoValueThatWasNotMeasured(t *testing.T) {
	cands, m := deriveFixture(t)
	largest := 0
	for _, row := range m.Prefill {
		if row.PromptTokens > largest {
			largest = row.PromptTokens
		}
	}
	for _, cand := range cands {
		if !cand.Writable {
			continue
		}
		value, err := Number(cand.Value, cand.Key)
		if err != nil {
			continue
		}
		if cand.Key == "observerChunkMaxTokens" && int(value) > largest {
			t.Fatalf("the observer bound %d is above the largest prompt size the suite measured (%d): a bound above the measured band is a value with no measurement", value, largest)
		}
	}
}

func TestOnlyACeilingKeyMayRiseAboveTheValueTheFileCarries(t *testing.T) {
	// The worker timeout is allowed to rise: the measured cost of a real worker attempt (336s) is bigger than
	// the 300s the file carries today, so the measurement says the live ceiling cuts a real attempt off.
	allowed := []Candidate{{Key: "workerAttemptTimeoutMs", Kind: KindDerived, Writable: true, Value: 340000, Live: 300000}}
	if err := checkNoUnauthorisedRise(allowed); err != nil {
		t.Fatalf("the guard refused a ceiling rise the table authorises: %v", err)
	}
	// A prompt bound is not a ceiling: a bigger bound is a bigger demand on the single slot, and no measured
	// row here asks for more than the file already carries.
	refused := []Candidate{{Key: "observerChunkMaxTokens", Kind: KindDerived, Writable: true, Value: 60000, Live: 40000}}
	err := checkNoUnauthorisedRise(refused)
	if err == nil {
		t.Fatalf("the guard accepted a prompt bound raised from 40000 to 60000 with no measured row asking for it")
	}
	if !strings.Contains(err.Error(), "ceiling") || !strings.Contains(err.Error(), "observerChunkMaxTokens") {
		t.Errorf("the refusal does not name the key and the rule: %v", err)
	}
	// A candidate the tuner may not write is not a rise at all.
	notWritten := []Candidate{{Key: "observationsPoolTargetTokens", Kind: KindDerived, Writable: false, Value: 30000, Live: 10000}}
	if err := checkNoUnauthorisedRise(notWritten); err != nil {
		t.Fatalf("the guard refused a candidate that is never written: %v", err)
	}
}

func TestCompactAfterPresetsIsNeverAmongTheCandidates(t *testing.T) {
	cands, _ := deriveFixture(t)
	for _, cand := range cands {
		if cand.Key == "compactAfterPresets" {
			t.Fatalf("the derivation produced a row for compactAfterPresets: design D6 forbids the tuner to write it")
		}
		if cand.Key == "compactAfterPreset" {
			if cand.Kind != KindNeverWritten {
				t.Errorf("compactAfterPreset has kind %q, want %q", cand.Kind, KindNeverWritten)
			}
			if cand.Writable {
				t.Errorf("compactAfterPreset is marked writable: design D6 states the tuner never writes the preset table")
			}
		}
	}
}

func TestEveryTableKeyAppearsInTheDerivationOutput(t *testing.T) {
	cands, _ := deriveFixture(t)
	seen := map[string]bool{}
	for _, cand := range cands {
		seen[cand.Key] = true
	}
	for _, row := range DerivationTable() {
		if !seen[row.Key] {
			t.Errorf("the table names the key %q and the derivation produced no row for it", row.Key)
		}
		if row.Kind != KindDerived && row.Needs == "" && row.Kind != KindNeverWritten {
			t.Errorf("the table row %q has kind %q and states no measurement it would need", row.Key, row.Kind)
		}
		if row.Kind == KindDerived && row.Measurement == "" {
			t.Errorf("the derived row %q names no measurement: the requirement says every derived value carries the measurement that produced it", row.Key)
		}
		if row.Source == "" {
			t.Errorf("the table row %q names no borrowed shape", row.Key)
		}
	}
}

func TestADerivedPromptBoundRowCarriesTheRuleAndThePermissionOfItsTableRow(t *testing.T) {
	cands, _ := deriveFixture(t)
	for _, key := range []string{"observerChunkMaxTokens", "reflectorInputMaxTokens", "dropperInputMaxTokens", "observationsPoolMaxTokens"} {
		cand := findCandidate(t, cands, key)
		row, ok := tableRow(key)
		if !ok {
			t.Fatalf("the table carries no row for %q", key)
		}
		if cand.Rule != row.Rule {
			t.Errorf("the candidate for %q states %q while the table row states %q: the rule a reader reads and the rule the code ran have to be one text", key, cand.Rule, row.Rule)
		}
		if cand.Writable != row.Writable {
			t.Errorf("the candidate for %q is writable=%v while the table row says writable=%v", key, cand.Writable, row.Writable)
		}
		if cand.Rule == "" {
			t.Errorf("the candidate for %q states no rule: the requirement says every derived value carries the rule that produced it", key)
		}
	}
	report := DerivationReport(cands)
	if !strings.Contains(report, "observerChunkMaxTokens ["+KindDerived+", would be written]") {
		t.Errorf("the report does not mark the observer bound as a value the tuner would write: a reader has to read the real permission, not a default value of a struct field")
	}
}

// TestNoDerivedValueSurvivesTheRemovalOfItsMeasurement is the verify line of row 5.1 written as code: take
// the measurement a row consumes away, and the derived value for that key has to refuse instead of standing
// on nothing.
func TestNoDerivedValueSurvivesTheRemovalOfItsMeasurement(t *testing.T) {
	m := measuredFixture()
	cfg := measuredLiveConfig(t)
	m.Worker = ProbeRow{}
	_, err := Derive(m, measuredWindow(), cfg, DefaultAllowance())
	if err == nil || !strings.Contains(err.Error(), "workerAttemptTimeoutMs") {
		t.Fatalf("the derivation produced values with no worker row measured; it has to refuse the key that measurement produces: %v", err)
	}

	m = measuredFixture()
	m.Prefill = nil
	cands, err := Derive(m, measuredWindow(), cfg, DefaultAllowance())
	if err == nil {
		for _, cand := range cands {
			if cand.Key == "observerChunkMaxTokens" && cand.Changed == false && cand.Inputs != "" {
				t.Fatalf("the observer bound row reads %q with no prefill row measured: a derived value with no measurement is what the requirement forbids", cand.Inputs)
			}
		}
	}
	if err != nil && !strings.Contains(err.Error(), "observerChunkMaxTokens") {
		t.Fatalf("the derivation refused for %v instead of naming the key whose measurement is gone", err)
	}

	// The stage thinking row needs the thinking rows: without them it has no measurement to quote.
	m = measuredFixture()
	m.Thinking = nil
	_, err = Derive(m, measuredWindow(), cfg, DefaultAllowance())
	if err == nil || !strings.Contains(err.Error(), "dropperModel") {
		t.Fatalf("the derivation kept the stage thinking entry with no thinking rows measured: it has to refuse and name the key, and it returned %v", err)
	}
}

// TestADifferenceOnAReaderFacingKeyIsNamedAndTheFileKeepsItsValue is the verify line of row 5.2 written as
// code: a reader-facing key the measured finding disagrees with, and the live value survives the run.
func TestADifferenceOnAReaderFacingKeyIsNamedAndTheFileKeepsItsValue(t *testing.T) {
	m := measuredFixture()
	cfg := measuredLiveConfig(t)
	cfg.Values["showWorkerNotifications"] = true
	cfg.Values["statusBar"] = false
	cands, err := Derive(m, measuredWindow(), cfg, DefaultAllowance())
	if err != nil {
		t.Fatalf("the derivation refused: %v", err)
	}
	notifications := findCandidate(t, cands, "showWorkerNotifications")
	if notifications.Value != true {
		t.Fatalf("the tuner produced %v for a reader-facing key: it reports the value the file carries and writes nothing else", notifications.Value)
	}
	if !strings.Contains(notifications.Difference, "the file carries yes and the measured finding asks for no") {
		t.Errorf("the difference is not named with both values; it reads: %s", notifications.Difference)
	}
	if !strings.Contains(notifications.Difference, "302 setStatus records") {
		t.Errorf("the difference does not name the measurement behind the request; a reader has to be able to check it; it reads: %s", notifications.Difference)
	}
	gauge := findCandidate(t, cands, "statusBar")
	if !strings.Contains(gauge.Difference, "the file carries no and the measured finding asks for yes") {
		t.Errorf("the gauge difference is not named; it reads: %s", gauge.Difference)
	}
	carried := findCandidate(t, cands, "recallResponseMaxChars")
	if !strings.Contains(carried.Difference, "no measurement in the suite bears on this switch") {
		t.Errorf("the key with no measurement does not say so; it reads: %s", carried.Difference)
	}
	report := DerivationReport(cands)
	if !strings.Contains(report, "difference the reader decides: the file carries yes and the measured finding asks for no") {
		t.Errorf("the report carries no difference line for the notification switch: the reader never sees what the measurement said")
	}
	// The value the derivation produced is the value the file carries, so a write of these keys is a write
	// that changes nothing: the only writes this tuner makes are on keys the table marks writable.
	for _, cand := range cands {
		if cand.Kind == KindReaderFacing && cand.Writable {
			t.Errorf("the reader-facing key %q is writable", cand.Key)
		}
	}
}

// TestASmallLivePromptIsCostedAtTheNearestMeasuredBandAboveIt holds the derivation to the direction of its
// own conservatism: on this engine the prefill rate climbs with prompt size (953 tokens per second at 1012
// tokens against 1966 at 40012), so the rate of a bigger band is the faster one and the cheaper estimate. The
// band that may cost a live prompt is the nearest measured band at or above its size.
func TestASmallLivePromptIsCostedAtTheNearestMeasuredBandAboveIt(t *testing.T) {
	m := measuredFixture()
	cfg := measuredLiveConfig(t)
	cfg.Values["observerChunkMaxTokens"] = 5000
	cands, err := Derive(m, measuredWindow(), cfg, DefaultAllowance())
	if err != nil {
		t.Fatalf("the derivation refused: %v", err)
	}
	cand := findCandidate(t, cands, "observerChunkMaxTokens")
	if !strings.Contains(cand.Inputs, "the row that measured 8012 tokens") {
		t.Errorf("the row for a 5000-token prompt was costed on a band away from it; the nearest measured band at or above 5000 is 8012: %s", cand.Inputs)
	}
	if strings.Contains(cand.Inputs, "1966") {
		t.Errorf("the row quoted the fastest rate the suite measured (1966 tokens per second at 40012) for a 5000-token prompt: that is the cheaper estimate, and a bound may not be built on the cheaper estimate: %s", cand.Inputs)
	}
	if !strings.Contains(cand.Inputs, "1836") {
		t.Errorf("the row does not state the rate of its own band (1836 tokens per second at 8012): %s", cand.Inputs)
	}
}

// TestAReaderFacingAgreementIsReadAsAnAgreement closes the other half of row 5.2: when the file already
// carries what the measurement asks for, the report says that and does not raise a difference the reader has
// nothing to decide.
func TestAReaderFacingAgreementIsReadAsAnAgreement(t *testing.T) {
	cands, _ := deriveFixture(t)
	for _, key := range []string{"statusBar", "showWorkerNotifications"} {
		cand := findCandidate(t, cands, key)
		if !strings.Contains(cand.Difference, "the file already carries what the measured finding asks for") {
			t.Errorf("the key %q does not read as an agreement; it reads: %s", key, cand.Difference)
		}
	}
	report := DerivationReport(cands)
	if strings.Contains(report, "the file carries no and the measured finding asks for no") || strings.Contains(report, "asks for yes: the gauge") {
		t.Errorf("the report states a difference where the file and the measurement agree: a reader would be asked to decide something already decided")
	}
	if !strings.Contains(report, "difference the reader decides: the file already carries what the measured finding asks for") {
		t.Errorf("the report does not carry the agreement line for either switch")
	}
}

// TestTheDerivationReportLeavesTheReloadQuestionOpen is row 8.2 written as code: the report a reader gets
// must not read as if the candidate numbers were already in force.
func TestTheDerivationReportLeavesTheReloadQuestionOpen(t *testing.T) {
	cands, _ := deriveFixture(t)
	report := DerivationReport(cands)
	for _, want := range []string{"the reload question stays open", "this run wrote nothing", "a fresh process", "never restarts the daemon"} {
		if !strings.Contains(report, want) {
			t.Errorf("the report does not state %q: a reader of a derivation has to know that the numbers it reads are not yet the numbers the engine runs on", want)
		}
	}
	if strings.Contains(report, "the file was written") || strings.Contains(report, "written to the file") {
		t.Errorf("the report claims a write that did not happen")
	}
}
