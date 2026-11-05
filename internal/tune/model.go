package tune

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/brom/pibot/internal/config"
)

// ModelConfig is what the model files say about the model the tuner measures against. Every value
// carries the name of the file that supplied it, because three files disagree on this machine in three
// different ways: the bridge configuration file carries an empty piProvider and piModel (measured
// 13:14:49 UTC on ~/.pi/agent/pibot.json), the pi settings file carries defaultProvider and
// defaultModel, and models.json is not strict JSON (measured 13:01 UTC: a trailing comma).
type ModelConfig struct {
	Provider                string
	ProviderFrom            string
	ModelID                 string
	ModelFrom               string
	BaseURL                 string
	API                     string
	ConfiguredContextWindow int
	MaxTokens               int
	Reasoning               bool
	// DefaultThinkingLevel is the level the machine names for its session agent, read from the pi
	// settings file. The thinking probe compares thinking off against this level, because a derivation
	// that keeps workers on the session model has to say what the level would have cost.
	DefaultThinkingLevel string
	ThinkingLevelMap     map[string]string
	// Notes carries the findings about the files themselves, including a malformed model file. A note
	// never changes a file: the tuner writes the engine configuration and nothing else.
	Notes []string
}

type modelFileModel struct {
	ID               string            `json:"id"`
	Reasoning        bool              `json:"reasoning"`
	ContextWindow    int               `json:"contextWindow"`
	MaxTokens        int               `json:"maxTokens"`
	ThinkingLevelMap map[string]string `json:"thinkingLevelMap"`
}

type modelFileProvider struct {
	BaseURL string           `json:"baseUrl"`
	API     string           `json:"api"`
	Models  []modelFileModel `json:"models"`
}

// ReadModelConfig names the model to measure and reads the entry the model configuration carries for
// it. Order for provider and model: a flag, then the bridge configuration file, then the pi settings
// file. A value that is present but empty is named in a note and skipped, which is how the live
// bridge file reads on this machine.
func ReadModelConfig(agentHome, providerFlag, modelFlag string) (ModelConfig, error) {
	out := ModelConfig{Notes: []string{}}
	settingsPath := filepath.Join(agentHome, "settings.json")
	bridgePath := filepath.Join(agentHome, config.ConfigFileName)
	modelsPath := filepath.Join(agentHome, "models.json")
	var bridge struct {
		PiProvider string `json:"piProvider"`
		PiModel    string `json:"piModel"`
	}
	if data, err := os.ReadFile(bridgePath); err != nil {
		out.Notes = append(out.Notes, fmt.Sprintf("no bridge configuration file at %s, so the pi settings file supplies the model", bridgePath))
	} else if err := json.Unmarshal(data, &bridge); err != nil {
		out.Notes = append(out.Notes, fmt.Sprintf("%s cannot be parsed (%v), so the pi settings file supplies the model", bridgePath, err))
	}
	var settings struct {
		DefaultProvider      string `json:"defaultProvider"`
		DefaultModel         string `json:"defaultModel"`
		DefaultThinkingLevel string `json:"defaultThinkingLevel"`
	}
	if data, err := os.ReadFile(settingsPath); err != nil {
		out.Notes = append(out.Notes, fmt.Sprintf("no pi settings file at %s", settingsPath))
	} else if err := json.Unmarshal(data, &settings); err != nil {
		return out, fmt.Errorf("cannot parse %s: %w", settingsPath, err)
	}
	var note string
	out.Provider, out.ProviderFrom, note = pickValue(providerFlag, "flag -provider", bridge.PiProvider, bridgePath+" piProvider", settings.DefaultProvider, settingsPath+" defaultProvider")
	if note != "" {
		out.Notes = append(out.Notes, note)
	}
	out.ModelID, out.ModelFrom, note = pickValue(modelFlag, "flag -model", bridge.PiModel, bridgePath+" piModel", settings.DefaultModel, settingsPath+" defaultModel")
	if note != "" {
		out.Notes = append(out.Notes, note)
	}
	if out.Provider == "" || out.ModelID == "" {
		return out, fmt.Errorf("cannot name a model to measure: provider %q from %s, model %q from %s; pass -provider and -model to name one", out.Provider, out.ProviderFrom, out.ModelID, out.ModelFrom)
	}
	raw, err := os.ReadFile(modelsPath)
	if err != nil {
		return out, fmt.Errorf("cannot read the model configuration at %s: %w", modelsPath, err)
	}
	cleaned, commaLine := stripTrailingCommas(string(raw))
	if commaLine > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("%s is not strict JSON: a trailing comma at line %d; the tuner read it with the comma removed for parsing only and did not change the file", modelsPath, commaLine))
	}
	var doc struct {
		Providers map[string]modelFileProvider `json:"providers"`
	}
	if err := json.Unmarshal([]byte(cleaned), &doc); err != nil {
		return out, fmt.Errorf("cannot parse the model configuration at %s even after the lenient read: %w", modelsPath, err)
	}
	provider, ok := doc.Providers[out.Provider]
	if !ok {
		return out, fmt.Errorf("the model configuration at %s names no provider %q; it names %s", modelsPath, out.Provider, joinedProviders(doc.Providers))
	}
	var found *modelFileModel
	ids := make([]string, 0, len(provider.Models))
	for i := range provider.Models {
		ids = append(ids, provider.Models[i].ID)
		if provider.Models[i].ID == out.ModelID {
			found = &provider.Models[i]
		}
	}
	if found == nil {
		return out, fmt.Errorf("the provider %q in %s names no model %q; it names %s", out.Provider, modelsPath, out.ModelID, strings.Join(ids, ", "))
	}
	out.BaseURL = provider.BaseURL
	out.API = provider.API
	out.ConfiguredContextWindow = found.ContextWindow
	out.MaxTokens = found.MaxTokens
	out.Reasoning = found.Reasoning
	out.ThinkingLevelMap = found.ThinkingLevelMap
	out.DefaultThinkingLevel = settings.DefaultThinkingLevel
	if out.DefaultThinkingLevel == "" {
		out.Notes = append(out.Notes, fmt.Sprintf("%s names no defaultThinkingLevel, so the thinking probe has no configured level to compare thinking off against", settingsPath))
	}
	return out, nil
}

// pickValue takes the first candidate that carries a value and names where it came from. A candidate
// that is present and empty is named in the note so a reader can see that a fallback happened.
func pickValue(flag, flagName, bridgeValue, bridgeName, settingsValue, settingsName string) (string, string, string) {
	candidates := []struct {
		value string
		name  string
	}{
		{flag, flagName},
		{bridgeValue, bridgeName},
		{settingsValue, settingsName},
	}
	var skipped []string
	for _, candidate := range candidates {
		if candidate.value != "" {
			note := ""
			if len(skipped) > 0 {
				note = fmt.Sprintf("%s carried no value, so %s supplied it", strings.Join(skipped, " and "), candidate.name)
			}
			return candidate.value, candidate.name, note
		}
		if candidate.name != flagName {
			skipped = append(skipped, candidate.name)
		}
	}
	return "", "nothing", ""
}

func joinedProviders(m map[string]modelFileProvider) string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}

// stripTrailingCommas removes a comma that sits directly before a closing bracket, which is what makes
// the live models.json unparseable, and reports the line of the first comma it removed. The scan
// tracks JSON string literals so a comma inside a value is never removed, and it keeps its line count
// honest across the blank it skips. The bytes it compares are named below rather than written as
// character literals, so this file carries no escape sequences of its own.
func stripTrailingCommas(text string) (string, int) {
	var out strings.Builder
	line := 1
	firstRemovedLine := 0
	inString := false
	escaped := false
	for i := 0; i < len(text); {
		c := text[i]
		if inString {
			out.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == jsonBackslash {
				escaped = true
			} else if c == jsonQuote {
				inString = false
			}
			if c == jsonNewline {
				line++
			}
			i++
			continue
		}
		if c == jsonQuote {
			inString = true
			out.WriteByte(c)
			i++
			continue
		}
		if c == jsonNewline {
			line++
			out.WriteByte(c)
			i++
			continue
		}
		if c == jsonComma {
			j := i + 1
			skippedLines := 0
			for j < len(text) {
				if text[j] == jsonSpace || text[j] == jsonTab || text[j] == jsonCarriageReturn {
					j++
					continue
				}
				if text[j] == jsonNewline {
					skippedLines++
					j++
					continue
				}
				break
			}
			if j < len(text) && (text[j] == jsonCloseBracket || text[j] == jsonCloseBrace) {
				if firstRemovedLine == 0 {
					firstRemovedLine = line
				}
				line += skippedLines
				i = j
				continue
			}
		}
		out.WriteByte(c)
		i++
	}
	return out.String(), firstRemovedLine
}

// The bytes the JSON scans in this package compare, named once. A JSON string ends at 34 and an escape
// starts at 92. The config reader and the lenient reader of the model file share this one family.
const (
	jsonQuote          = 34
	jsonBackslash      = 92
	jsonNewline        = 10
	jsonComma          = 44
	jsonSpace          = 32
	jsonTab            = 9
	jsonCarriageReturn = 13
	jsonCloseBracket   = 93
	jsonCloseBrace     = 125
	jsonOpenBrace      = 123
	jsonColon          = 58
)
