package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/brom/pibot/internal/tune"
)

// pibot-tune is the command entry of the config tuner. It is a tool the daemon is pointed at, not a
// second centre inside it: the only thing it may reach is the tuner package, which the dependency
// guard holds as a ceiling (architecture_test.go finalArrows). Today it carries the identity half and
// the measurement half of a tuning run, and it writes nothing at all: the write act arrives with its
// own tests and its own gate.
func main() {
	pibotHome := flag.String("pibot-home", "", "candidate pibot-owned pi kernel home, default <HOME>/.pibot/pi")
	homeDir := flag.String("home", "", "HOME to resolve under, default the environment")
	provider := flag.String("provider", "", "provider name, default the bridge file and then the pi settings file")
	modelFlag := flag.String("model", "", "model id, default the bridge file and then the pi settings file")
	measure := flag.Bool("measure", false, "run the bounded measurement suite against the engine and print what it measured, writing nothing")
	derive := flag.Bool("derive", false, "run the measurement suite, then print the candidate values the measurements produce against the live configuration, writing nothing")
	workerCost := flag.Int("worker-cost-seconds", 0, "slot time one worker attempt is allowed to cost, default the allowance written in tasks.md")
	contentionFactor := flag.Int("contention-factor", 0, "factor that turns a measured request wall into a timeout, default the allowance written in tasks.md")
	prefillSizes := flag.String("prefill-sizes", "", "comma-separated prompt sizes for the prefill probe, default the budget written in tasks.md row 4.1")
	queueSize := flag.Int("queue-size", 0, "requests the queue probe sends at once, default the budget")
	requestCeiling := flag.Int("request-ceiling-seconds", 0, "wall ceiling for one probe request, default the budget")
	suiteCeiling := flag.Int("suite-ceiling-seconds", 0, "wall ceiling for the whole measurement, default the budget")
	flag.Parse()
	home, err := tune.ResolveAgentHome(tune.ResolveOptions{PibotPiHome: *pibotHome, HomeDir: *homeDir})
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune:", err)
		os.Exit(1)
	}
	versions, err := tune.ReadEngineVersions(home.Dir)
	if err != nil {
		// The refusal names the home it tried, so a reader sees which branch produced that path.
		fmt.Fprintln(os.Stderr, "pibot-tune:", err)
		fmt.Fprintln(os.Stderr, "resolved pi home:", home)
		os.Exit(1)
	}
	fmt.Println(tune.IdentityReport(home, versions))
	model, err := tune.ReadModelConfig(home.Dir, *provider, *modelFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune:", err)
		os.Exit(1)
	}
	engine, err := tune.ReadEngineWindow(model.BaseURL, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune:", err)
		os.Exit(1)
	}
	fmt.Println(tune.EngineReport(model, engine))
	if !*measure && !*derive {
		fmt.Println("no measurement was run: pass -measure to ask the engine what it costs, or -derive to ask what the measurements produce. The command writes nothing either way.")
		return
	}
	budget := tune.DefaultBudget()
	if *prefillSizes != "" {
		sizes, sizeErr := parseIntList(*prefillSizes)
		if sizeErr != nil {
			fmt.Fprintln(os.Stderr, "pibot-tune:", sizeErr)
			os.Exit(1)
		}
		budget.PrefillSizes = sizes
	}
	if *queueSize > 0 {
		budget.QueueSize = *queueSize
	}
	if *requestCeiling > 0 {
		budget.PerRequestCeiling = time.Duration(*requestCeiling) * time.Second
	}
	if *suiteCeiling > 0 {
		budget.SuiteCeiling = time.Duration(*suiteCeiling) * time.Second
	}
	measurement, runErr := tune.RunMeasurement(context.Background(), model.BaseURL, model.ModelID, model, budget, nil)
	if runErr != nil {
		// A suite a ceiling stopped still prints the rows it reached, because a reader has to see how far the
		// measurement got before reading the refusal.
		if len(measurement.Thinking) > 0 || len(measurement.Prefill) > 0 || measurement.Worker.Label != "" || measurement.QueueParallel.Label != "" {
			fmt.Println(tune.MeasureReport(measurement))
		}
		fmt.Fprintln(os.Stderr, "pibot-tune:", runErr)
		os.Exit(1)
	}
	fmt.Println(tune.MeasureReport(measurement))
	if !*derive {
		return
	}
	allowance := tune.DefaultAllowance()
	if *workerCost > 0 {
		allowance.WorkerCost = time.Duration(*workerCost) * time.Second
	}
	if *contentionFactor > 0 {
		allowance.ContentionFactor = *contentionFactor
	}
	cfg, err := tune.ReadEngineConfig(home.EngineConfigPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune:", err)
		os.Exit(1)
	}
	candidates, err := tune.Derive(measurement, engine, cfg, allowance)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune:", err)
		os.Exit(1)
	}
	fmt.Printf("allowance used: %s of slot time for one worker attempt, contention factor %d\n", allowance.WorkerCost, allowance.ContentionFactor)
	fmt.Println(tune.DerivationReport(candidates))
	// The count of keys read is stated because the requirement that keys a tuner does not derive are left
	// alone has to be visible in the run, not only in a test.
	fmt.Printf("the derivation read %d keys from %s and wrote nothing\n", len(cfg.Order), cfg.Path)
}

// parseIntList reads the prompt sizes a person named on the command line. A size that is not a positive
// number is refused rather than skipped, because a silently dropped size would shrink the measurement.
func parseIntList(text string) ([]int, error) {
	parts := strings.Split(text, ",")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		value, err := strconv.Atoi(trimmed)
		if err != nil || value <= 0 {
			return nil, fmt.Errorf("-prefill-sizes carries %q which is not a positive prompt size", part)
		}
		out = append(out, value)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("-prefill-sizes names no prompt size")
	}
	return out, nil
}
