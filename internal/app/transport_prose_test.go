package app

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestNoTransportNameIsSpelledAsProseOnTheAgentSideOrTheCore is 10.3 running the scenario "An
// implementation name stops at the adapter that knows it" from the direction the import guard cannot see.
// TestTheCoreSpeaksOnlyGeneralizedEntities refuses an import edge into a concrete side; it cannot see a
// transport name carried as a sentence - no import, no type, only words an adapter or the centre repeats to
// somebody. That is how an assumption about one transport ends up written into text a different interface
// would later have to un-say.
//
// The scan is over prose rather than identifiers: a double-quoted string literal of three words or more that
// names a transport, read out of the syntax tree so a comment or a constant name cannot trip it and a raw
// string (a block of shell, a block of JSON) is not prose. The concrete interface side - the transport
// client, the Telegram interface module, the bridge - is exempt for the same reason the import guard groups
// it that way: naming the transport is that side's job. The wiring is exempt because naming a concrete side
// is its job too.
// Two rules run over one scan. The first is a sentence of three words or more. The second, added by
// 14.6, is a single bracketed tag: the tag form slips past a word-count rule completely, because
// "[telegram]" is one word - and a tag is the cleanest case of the rule, since it is the transport’s
// own name stamped into text the other side must read.
func TestNoTransportNameIsSpelledAsProseOnTheAgentSideOrTheCore(t *testing.T) {
	root := filepath.Join("..", "..")
	exempt := map[string]bool{
		"internal/telegram":    true,
		"internal/ui/telegram": true,
		"internal/bot":         true,
		"internal/app":         true,
	}
	var offenders []string
	var tags []string
	checked := 0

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
		rel = filepath.ToSlash(rel)
		pkg := filepath.Dir(rel)
		if pkg == "internal" || exempt[pkg] {
			return nil
		}
		fileSet := token.NewFileSet()
		parsed, parseErr := parser.ParseFile(fileSet, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		checked++
		ast.Inspect(parsed, func(node ast.Node) bool {
			lit, ok := node.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING || !strings.HasPrefix(lit.Value, "\"") {
				return true
			}
			text, unquoteErr := strconv.Unquote(lit.Value)
			if unquoteErr != nil {
				return true
			}
			if !strings.Contains(strings.ToLower(text), "telegram") {
				return true
			}
			// The second rule is 14.6’s: a bracketed tag is not a sentence, so a word-count rule lets
			// it through, yet a tag is the strongest form of a transport assumption - it is stamped into
			// text another reader would later have to un-say. A tag naming the transport belongs to the
			// concrete interface side and nowhere else.
			tag := strings.ToLower(strings.TrimSpace(text))
			if strings.HasPrefix(tag, "[") && strings.HasSuffix(tag, "]") && len(strings.Fields(tag)) == 1 {
				tags = append(tags, fmt.Sprintf("%s:%d stamps %q in %s", rel, fileSet.Position(lit.Pos()).Line, text, pkg))
				return true
			}
			if len(strings.Fields(text)) < 3 {
				return true
			}
			offenders = append(offenders, fmt.Sprintf("%s:%d spells %q in %s", rel, fileSet.Position(lit.Pos()).Line, text, pkg))
			return true
		})
		return nil
	})
	if walkErr != nil {
		t.Fatalf("the scan over internal/ could not walk the tree: %v", walkErr)
	}
	if checked == 0 {
		t.Fatalf("no source file was scanned, so nothing was measured")
	}
	if len(tags) != 0 {
		t.Fatalf("%d bracketed transport tag(s) outside the concrete interface side: a transport stamped as a marker where only the bridge may name it: %s", len(tags), strings.Join(tags, "; "))
	}
	if len(offenders) != 0 {
		t.Fatalf("%d sentence(s) name a transport outside the concrete interface side: a transport assumption written as prose on the agent side or in the core is one another interface layer would have to erase, which is what 14.x refuses\n  %s", len(offenders), strings.Join(offenders, "\n  "))
	}
	fmt.Fprintf(os.Stderr, "transport-prose scan covered %d source file(s) outside the concrete interface side\n", checked)
}
