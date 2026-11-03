package app

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestOnlyThePlacesThatWireMayNameAnAdapter is the guard rows 14.1-14.3 of layered-module-architecture ask
// for, and it exists because the Master named replaceability as load-bearing rather than as an ideal
// (2026-11-03 evening): «мы не можем строить архитектуру ни с привязкой к телеграму, ни с привязкой к pi.
// сейчас все построенно на них, но это может быть изменено в любой момент». The change already specifies it
// ("One centre with two replaceable adapters", "The centre does not depend on an implementation", "Wiring is
// the only place a concrete adapter appears"), and a specified rule nothing checks is a wish. So this test
// walks every non-test Go file under internal/, reads what each package imports, and refuses a package that
// names a concrete adapter - the agent engine adapter (internal/agent/pi), the transport client
// (internal/telegram) or the Telegram interface module (internal/ui/telegram) - when it is not the place that
// was handed that adapter to wire.
//
// The debt map is not an excuse list: every entry names the row of this change that owns its removal, and a
// listed edge that has already gone away fails the test too, so the list can only shrink.
func TestOnlyThePlacesThatWireMayNameAnAdapter(t *testing.T) {
	root := filepath.Join("..", "..")
	const module = "github.com/brom/pibot/"

	adapters := map[string]string{
		"internal/agent/pi":    "the agent engine adapter",
		"internal/telegram":    "the transport client",
		"internal/ui/telegram": "the Telegram interface module",
	}
	allowed := map[string]bool{
		"app":                  true,
		"internal/telegram":    true,
		"internal/agent/pi":    true,
		"internal/ui/telegram": true,
	}
	allowedPair := map[string]bool{
		"internal/ui/telegram|internal/telegram": true,
	}
	debt := map[string]string{
		"internal/pi|internal/agent/pi":     "row 14.1: the centre imports the agent engine adapter directly (internal/pi/manager.go names agentpi), so today the centre knows which engine it was joined with",
		"internal/bot|internal/telegram":    "row 14.2: the bridge reaches the transport client for its limits and message shapes (telegram.MessageTextMaxLen, telegram.MenuDescriptionTotalMax, telegram.Characters, telegram.TelegramUpdate) instead of asking the interface module for them",
		"internal/bot|internal/ui/telegram": "row 14.3: the bridge drives the Telegram interface module directly; whether the bridge belongs inside that adapter or reaches it through a port is the shape the Master has to pick",
	}

	edges := map[string]bool{}
	reported := map[string]bool{}
	walkErr := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if len(parts) < 2 {
			return nil
		}
		from := strings.Join(parts[:len(parts)-1], "/")
		parsed, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		for _, imp := range parsed.Imports {
			importPath := strings.Trim(imp.Path.Value, "\"")
			if !strings.HasPrefix(importPath, module) {
				continue
			}
			to := strings.TrimPrefix(importPath, module)
			if to == from {
				continue
			}
			key := from + "|" + to
			edges[key] = true
			if adapters[to] == "" || allowed[from] || allowedPair[key] || debt[key] != "" {
				continue
			}
			if !reported[key] {
				reported[key] = true
				t.Errorf("%s imports %s (%s) with no row carrying it: a layer names a concrete adapter the wiring was supposed to name", from, to, adapters[to])
			}
		}
		return nil
	})
	if walkErr != nil {
		t.Fatalf("walking internal/: %v", walkErr)
	}
	for key, why := range debt {
		if !edges[key] {
			t.Errorf("the debt entry %q (%s) no longer names a real import edge: removed debt has to be taken out of the list rather than admired", key, why)
		}
	}
}
