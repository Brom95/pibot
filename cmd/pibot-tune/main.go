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
// second centre inside it: the only thing it may reach is the tuner package, which the dependency guard
// holds as a ceiling (architecture_test.go finalArrows). Every act except -write writes nothing, and a
// write act takes a stamped backup, refuses a candidate the engine reports as invalid, and installs the
// rest through a temporary file. The command never restarts the daemon: a restart costs a drain.
func main() {
	pibotHome := flag.String("pibot-home", "", "candidate pibot-owned pi kernel home, default <HOME>/.pibot/pi")
	homeDir := flag.String("home", "", "HOME to resolve under, default the environment")
	provider := flag.String("provider", "", "provider name, default the bridge file and then the pi settings file")
	modelFlag := flag.String("model", "", "model id, default the bridge file and then the pi settings file")
	measure := flag.Bool("measure", false, "run the bounded measurement suite against the engine and print what it measured, writing nothing")
	derive := flag.Bool("derive", false, "run the measurement suite, then print the candidate values the measurements produce against the live configuration, writing nothing")
	write := flag.Bool("write", false, "install the derived values: check the candidate with the engine first, take a stamped backup, and write through a temporary file")
	checkCandidate := flag.String("check", "", "run the engine load check on a candidate configuration file the reader names, compare it with the live file, and write nothing")
	piBinary := flag.String("pi", "", "pi binary used for the engine load check, default PATH and then the pi home")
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
	if *checkCandidate != "" {
		checkAct(home, *checkCandidate, *piBinary)
		return
	}
	if !*measure && !*derive && !*write {
		fmt.Println("no measurement was run: pass -measure to ask the engine what it costs, -derive to ask what the measurements produce, -check <file> to ask the engine whether a candidate file is readable, or -write to install what the measurements produced.")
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
	if !*derive && !*write {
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
	fmt.Printf("the derivation read %d keys from %s", len(cfg.Order), cfg.Path)
	if !*write {
		fmt.Println(" and wrote nothing")
		return
	}
	fmt.Println(", and the write act follows")
	writeAct(home, cfg, candidates, *piBinary)
}

// checkAct asks the engine whether a candidate file the reader named is readable, and compares the answer with
// the answer the engine gives about the file it reads today. It costs a process start and no model request.
func checkAct(home tune.AgentHome, candidatePath, piFlag string) {
	content, err := os.ReadFile(candidatePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune: cannot read the candidate file the reader named:", err)
		os.Exit(1)
	}
	added, _ := runChecks(home, home.EngineConfigPath(), content, "the candidate file "+candidatePath, piFlag)
	if len(added) == 0 {
		fmt.Println("the engine named nothing about the candidate that it does not already name about the file it reads today, so the candidate is installable")
		return
	}
	fmt.Printf("the engine named %d warning line(s) about the candidate that it did not name about the file it reads today:\n", len(added))
	for _, line := range added {
		fmt.Println("  - " + line)
	}
	os.Exit(1)
}

// writeAct installs the derived values. The engine load check runs on the candidate before the first byte of
// the live file can change, and a warning the candidate added stops the write.
func writeAct(home tune.AgentHome, cfg tune.EngineConfig, candidates []tune.Candidate, piFlag string) {
	content, _, err := tune.PlanWrite(cfg, candidates)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune:", err)
		os.Exit(1)
	}
	added, baseline := runChecks(home, cfg.Path, content, "the candidate file the derivation produced", piFlag)
	if len(added) > 0 {
		fmt.Printf("the write is refused: the engine named %d warning line(s) about the candidate that it did not name about the file it reads today:\n", len(added))
		for _, line := range added {
			fmt.Println("  - " + line)
		}
		fmt.Println("nothing was written: the live file keeps its bytes.")
		os.Exit(1)
	}
	stamp := time.Now().UTC().Format("20060102T1504")
	result, err := tune.InstallWrite(cfg, candidates, stamp)
	if result.Backup != "" {
		fmt.Println(tune.InstallReport(result))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune:", err)
		os.Exit(1)
	}
	installed, err := os.ReadFile(cfg.Path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune: cannot read the installed file for the check after the write:", err)
		os.Exit(1)
	}
	afterText, afterVerdict, afterErr := engineCheck(home, piFlag, installed, "the file the engine will read when the extension next loads")
	if afterErr != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune: the check after the write could not run, and the installed file is already in place. The copy of what the file carried before sits at", result.Backup, ":", afterErr)
		os.Exit(1)
	}
	fmt.Println(afterText)
	if extra := tune.NewWarnings(baseline.Warnings, afterVerdict.Warnings); len(extra) > 0 {
		fmt.Printf("the installed file made the engine name %d warning line(s) it did not name before the write. The copy of what the file carried before sits at %s\n", len(extra), result.Backup)
		for _, line := range extra {
			fmt.Println("  - " + line)
		}
		os.Exit(1)
	}
	fmt.Println("the reload question stays open in a new shape: the engine is measured to read this file when the extension loads at process start, and no measurement here shows a process that already read it reading it again.")
}

// runChecks runs the engine load check on the live file and on a candidate, prints both verdicts, and returns
// the warnings the candidate added. Only an added warning is a reason to stop a write: a warning the live file
// already causes is the reader own problem, reported instead of blamed on the tuner.
func runChecks(home tune.AgentHome, livePath string, content []byte, label, piFlag string) ([]string, tune.EngineVerdict) {
	live, err := os.ReadFile(livePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune: cannot read the live configuration for the baseline check:", err)
		os.Exit(1)
	}
	baselineText, baseline, verdictErr := engineCheck(home, piFlag, live, "the file the engine reads today")
	if verdictErr != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune:", verdictErr)
		os.Exit(1)
	}
	fmt.Println(baselineText)
	report, verdict, err := engineCheck(home, piFlag, content, label)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pibot-tune:", err)
		os.Exit(1)
	}
	fmt.Println(report)
	return tune.NewWarnings(baseline.Warnings, verdict.Warnings), baseline
}

func engineCheck(home tune.AgentHome, piFlag string, content []byte, label string) (string, tune.EngineVerdict, error) {
	binary, source, err := tune.ResolvePiBinary(piFlag, home)
	if err != nil {
		return "", tune.EngineVerdict{}, err
	}
	fmt.Printf("engine load check binary: %s, from %s\n", binary, source)
	check := tune.LoadCheck{PiBinary: binary, Timeout: 60 * time.Second}
	verdict, err := check.Run(home, content)
	if err != nil {
		return "", verdict, err
	}
	return tune.EngineCheckReport(label, verdict), verdict, nil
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
