package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/brom/pibot/internal/tune"
)

// pibot-tune is the command entry of the config tuner. It is a tool the daemon is pointed at, not a
// second centre inside it: the only thing it may reach is the tuner package, which the dependency
// guard holds as a ceiling (architecture_test.go finalArrows). Today it carries the identity half of
// a tuning run and writes nothing at all: the write act arrives with its own tests and its own gate.
func main() {
	pibotHome := flag.String("pibot-home", "", "candidate pibot-owned pi kernel home, default <HOME>/.pibot/pi")
	homeDir := flag.String("home", "", "HOME to resolve under, default the environment")
	provider := flag.String("provider", "", "provider name, default the bridge file and then the pi settings file")
	modelFlag := flag.String("model", "", "model id, default the bridge file and then the pi settings file")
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
}
