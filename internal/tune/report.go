package tune

import (
	"fmt"
	"strings"
)

// IdentityReport is the text the command prints for the identity half of a tuning run: the one home it
// read, the branch that resolved it, the input that produced that branch, and both engine version
// records with the file each one came from. It lives in the package rather than in the command entry
// so the rule a reader depends on - that a disagreement is printed as a disagreement - is testable.
func IdentityReport(home AgentHome, versions EngineVersions) string {
	lines := []string{
		"pi home: " + home.Dir,
		"  branch: " + home.Kind + ", from " + home.Source,
		"engine config: " + home.EngineConfigPath(),
		"engine package installed: " + versions.Installed + " (read from " + versions.InstalledFrom + ")",
	}
	if versions.Declared == "" {
		lines = append(lines, "engine package install record: none ("+versions.DeclaredFrom+")")
	} else {
		lines = append(lines, "engine package install record: "+versions.Declared+" (read from "+versions.DeclaredFrom+")")
	}
	if finding := versions.Disagreement(); finding != "" {
		lines = append(lines, "finding: "+finding)
	}
	return strings.Join(lines, "\n")
}

// EngineReport is the text the command prints for the identity of the engine and the model entry that
// describes it: the model the tuner was told to measure, where each name came from, the window the
// configuration claims, both window numbers the engine reported, the difference between them, and the
// findings about the files themselves.
func EngineReport(model ModelConfig, engine EngineWindow) string {
	lines := []string{
		"model: " + model.Provider + "/" + model.ModelID,
		"  provider from " + model.ProviderFrom + ", model from " + model.ModelFrom,
		"provider base url: " + model.BaseURL + " (api " + model.API + ")",
		"configured context window: " + fmt.Sprintf("%d", model.ConfiguredContextWindow) + " tokens, configured max tokens: " + fmt.Sprintf("%d", model.MaxTokens),
		"engine reports: max_context " + fmt.Sprintf("%d", engine.HealthMaxContext) + " at " + engine.HealthFrom,
		"engine reports: meta.n_ctx " + fmt.Sprintf("%d", engine.ModelsNCtx) + " at " + engine.ModelsFrom + " for " + engine.EngineModel,
	}
	if finding := WindowFinding(model.ConfiguredContextWindow, engine); finding != "" {
		lines = append(lines, "finding: "+finding)
	}
	for _, note := range model.Notes {
		lines = append(lines, "note: "+note)
	}
	return strings.Join(lines, "\n")
}
