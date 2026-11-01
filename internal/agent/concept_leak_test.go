package agent

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// This file is task 8.2's guard: the shared vocabulary packages must not declare a transport or
// agent-protocol name.
//
// internal/agent already has its own copy of this check — TestAbstractionNamesNoForeignProtocol and
// TestLeakGuardRejectsForeignNames, which use the vocabulary lists declared in this test file — so
// the two packages below are the ones that had no guard at all. They reuse the same lists rather
// than carrying a second vocabulary, because a guard with its own private idea of what "leak" means
// stops disagreeing with the rest of the tree.
//
// Why these two packages matter: internal/contract names the identities every layer passes, and
// internal/ui names what a reader is shown. A Telegram or pi wire spelling that lands in either one
// becomes a wire every adapter is obliged to know, which is the exact failure the layered design
// exists to prevent.

// uiNamesTheChangeDeclares are the presentation concepts task 4.1 and 4.2 of
// openspec/changes/layered-module-architecture prescribe by name. Several of them carry a wire noun
// — draft, message, callback, markup — deliberately: a draft, a callback key and a markup intent are
// what a reader and a presentation layer work with, and research.md §13 and §14 record the Telegram
// behaviour that makes those nouns load-bearing. The exemption is therefore the change's own decision,
// recorded per name, and it exempts the exact declared name and nothing that merely resembles it.
var uiNamesTheChangeDeclares = map[string]string{
	"DraftRef":       "task 4.1 names it; a draft handle, not Telegram's draft wire object",
	"DraftKind":      "task 4.1 names it; which kinds exist is the interface adapter's decision",
	"DraftUpdate":    "task 4.1 names it; what the centre may deliver about one draft",
	"MessageRef":     "task 4.1 names it; an opaque handle to a message the interface already delivered",
	"CallbackKey":    "task 4.1 names it; the value a button carries, never Telegram's callback_data",
	"CallbackOwner":  "task 4.1 names it; which part of the interface owns a key's meaning",
	"MarkupIntent":   "task 4.1 names it; what an interface is trying to show, with no Telegram object",
	"ShowDraft":      "task 4.2 names it; Presenter delivering one draft update",
	"EndDraft":       "task 4.2 names it; closing a draft, optionally persisting it",
	"ShowMessage":    "task 4.2 names it; delivering a message the centre has content for",
	"ReplaceMessage": "task 4.2 names it; a new body for a message the interface already delivered",
}

// telegramWireWords are Telegram's own spellings for the draft, keyboard and command plumbing the
// interface adapter will wrap (research.md §13 and §14). They are added on top of transportVocabulary
// because the drafts and rich-message methods are the transport task 4.4 and 4.5 move behind an
// adapter, and a name like RichMessageDraft or KeyboardButton inside internal/ui would be that
// transport wearing a shared-vocabulary coat.
// The fragments are lowercase because the match below is a case-insensitive substring match on a
// declared name, which is what catches a re-cased leak (`SetMyCommands` from `setMyCommands`,
// `RichMessageDraft` from `sendRichMessageDraft`). Distinctive fragments only: a fragment that an
// ordinary Russian-readable name could accidentally contain would report a leak that is not one.
var telegramWireWords = []string{
	"sendmessage", "editmessage", "deletemessage", "answercallback", "mycommands", "sendchat",
	"parsemode", "markdownv2", "replymarkup", "inlinekeyboard", "keyboardbutton", "callbackquery",
	"richmessage", "draftid", "webhook", "messagedraft", "stop_reason",
}

// presentationVocabularyViolations is the check itself, split from the package it reads so the same
// rule can be applied to a real package's declarations and to a synthetic bad one, which is the only
// way to know the guard has teeth instead of merely finding nothing.
func presentationVocabularyViolations(names []declaredName, exempt map[string]string, label string) []string {
	out := []string{}
	for _, d := range names {
		base := memberBase(d.name)
		if _, ok := exempt[base]; ok {
			continue
		}
		for _, word := range append(append([]string{}, transportVocabulary...), agentProtocolVocabulary...) {
			if word == "" {
				continue
			}
			if namesForeignWord(word, base) {
				out = append(out, fmt.Sprintf("%s: %s %q names a transport or agent-protocol spelling (%q) at %s", label, d.kind, d.name, word, d.site))
			}
			if d.value != "" && strings.EqualFold(d.value, word) {
				out = append(out, fmt.Sprintf("%s: %s %q has the value %q, which is a transport or agent-protocol spelling at %s", label, d.kind, d.name, d.value, d.site))
			}
		}
		lower := strings.ToLower(base)
		for _, word := range transportWords {
			if strings.Contains(lower, word) {
				out = append(out, fmt.Sprintf("%s: %s %q carries the transport word %q at %s", label, d.kind, d.name, word, d.site))
			}
		}
		for _, word := range telegramWireWords {
			if strings.Contains(lower, strings.ToLower(word)) {
				out = append(out, fmt.Sprintf("%s: %s %q carries the Telegram wire spelling %q at %s", label, d.kind, d.name, word, d.site))
			}
		}
	}
	return out
}

// TestSharedVocabularyPackagesNameNoWireSpelling is 8.2 for the packages that had no guard:
// internal/contract and internal/ui must declare no transport and no agent-protocol name, with the
// exemptions above applied only to the exact names the change prescribes.
func TestSharedVocabularyPackagesNameNoWireSpelling(t *testing.T) {
	for _, pkg := range []struct {
		dir, name, label string
		exempt           map[string]string
	}{
		{dir: "../contract", name: "contract", label: "internal/contract", exempt: nil},
		{dir: "../ui", name: "ui", label: "internal/ui", exempt: uiNamesTheChangeDeclares},
	} {
		names := collectDeclaredNamesFrom(t, pkg.dir, pkg.name)
		if len(names) == 0 {
			t.Fatalf("%s declares no names at all, so the guard is not covering it", pkg.label)
		}
		for _, violation := range presentationVocabularyViolations(names, pkg.exempt, pkg.label) {
			t.Error(violation)
		}
	}
}

// TestPresentationVocabularyGuardRejectsWireNames proves the guard above rejects a leak rather than
// happening to find nothing, using declarations that do not exist in the tree.
func TestPresentationVocabularyGuardRejectsWireNames(t *testing.T) {
	bad := []declaredName{
		{kind: "type", name: "InlineKeyboard", value: ""},
		{kind: "type", name: "KeyboardButton", value: ""},
		{kind: "method", name: "Presenter.ShowCallbackQuery", value: ""},
		{kind: "field", name: "RunView.ChatID", value: ""},
		{kind: "field", name: "Draft.DraftID", value: ""},
		{kind: "const", name: "KindRichMessage", value: "rich_message"},
		{kind: "type", name: "SendRichMessageDraft", value: ""},
		{kind: "method", name: "Host.SetMyCommands", value: ""},
		{kind: "type", name: "MessageUpdate", value: ""},
		{kind: "const", name: "StopEndTurn", value: "stopReason"},
		{kind: "type", name: "ReplyMarkup", value: ""},
	}
	for _, want := range bad {
		if len(presentationVocabularyViolations([]declaredName{want}, uiNamesTheChangeDeclares, "synthetic")) == 0 {
			t.Errorf("guard accepted %s %q = %q, which it must reject", want.kind, want.name, want.value)
		}
	}
}

// TestExemptPresentationNamesAreOnlyTheDeclaredOnes keeps the exemption honest: every exempted name
// must actually be declared by the package it exempts, and the reason must name the task that put the
// name in the plan. An exemption that outlives its reason is how a leak becomes permanent.
func TestExemptPresentationNamesAreOnlyTheDeclaredOnes(t *testing.T) {
	declared := map[string]bool{}
	for _, d := range collectDeclaredNamesFrom(t, "../ui", "ui") {
		declared[memberBase(d.name)] = true
	}
	for name, reason := range uiNamesTheChangeDeclares {
		if !declared[name] {
			t.Errorf("internal/ui does not declare %s, yet %q exempts it; drop the exemption", name, "uiNamesTheChangeDeclares")
		}
		if !strings.Contains(reason, "task 4.1") && !strings.Contains(reason, "task 4.2") {
			t.Errorf("exemption for %s has no task that put it in the plan: %q", name, reason)
		}
	}
}

// implementationWords are the nouns a *machinery* type carries — a client, a store, a loop. The
// shared vocabulary packages name what a layer may hold and what it may ask for; the thing that holds
// a process, owns a socket or drives a loop belongs to an adapter, and 8.2 asks for that to be checked
// by name rather than trusted.
var implementationWords = []string{
	"client", "manager", "driver", "adapter", "store", "registry", "runner", "builder", "handler",
	"server", "transport", "connection", "socket", "queue", "buffer", "cache", "pool", "loop",
	"codec", "encoder", "decoder", "renderer", "dispatcher", "scheduler", "executor", "watcher",
	"broker", "factory", "mutext", "mutex",
}

// portsNamedByThePlan are interface declarations in a shared vocabulary package whose names carry a
// machinery word, recorded with the plan entry that puts them there. A port is a request shape, not a
// machine, but the name still needs a reason behind it or the next machinery type arrives with no
// argument at all.
var portsNamedByThePlan = map[string]string{
	"RunDriver": "internal/agent/ports.go: the port task 3.2 names for putting a prompt in front of " +
		"an agent; the driver that drives is in internal/agent/pi, and its name is not this one",
}

// identityConversions are declared identity types — not structs, not ports — that carry a conversion
// method in a shared vocabulary package today, pinned with the task that put the type there. The list
// exists so the exception is countable: a second identity type growing a conversion method fails the
// guard instead of joining a precedent nobody wrote down.
var identityConversions = map[string]string{
	"ConversationID": "task 1.2 declares contract.ConversationID, and research.md pins the Telegram " +
		"update_id to int64, so the identity carries the number form and the text form it is read " +
		"through; the wire spelling stays out of the name and the conversion happens where a number " +
		"crosses into the shared vocabulary",
}

// typeDecl is one type declaration in a shared vocabulary package: whether it is an interface, whether
// it is a struct, and whether a method is attached to it.
type typeDecl struct {
	name        string
	isInterface bool
	isStruct    bool
	hasMethod   bool
	site        string
}

func collectTypeDecls(t *testing.T, dir, pkgName string) []typeDecl {
	t.Helper()
	fset := token.NewFileSet()
	pkg, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".go") && !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", dir, err)
	}
	obj := pkg[pkgName]
	if obj == nil || len(obj.Files) == 0 {
		t.Fatalf("%s declares nothing at all", dir)
	}
	var out []typeDecl
	for _, f := range obj.Files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					_, isInterface := ts.Type.(*ast.InterfaceType)
					_, isStruct := ts.Type.(*ast.StructType)
					rec := typeDecl{name: ts.Name.Name, isInterface: isInterface, isStruct: isStruct, site: fset.Position(ts.Pos()).String()}
					out = append(out, rec)
				}
			case *ast.FuncDecl:
				if d.Recv == nil || len(d.Recv.List) == 0 {
					continue
				}
				base := exprName(d.Recv.List[0].Type)
				for i := range out {
					if out[i].name == base {
						out[i].hasMethod = true
					}
				}
			}
		}
	}
	return out
}

func implementationTypeViolations(decls []typeDecl, exempt map[string]string, label string) []string {
	out := []string{}
	for _, d := range decls {
		lower := strings.ToLower(d.name)
		for _, word := range implementationWords {
			if !strings.Contains(lower, word) {
				continue
			}
			if _, ok := exempt[d.name]; ok && d.isInterface {
				continue
			}
			kind := "type"
			if d.isInterface {
				kind = "interface"
			}
			out = append(out, fmt.Sprintf("%s: %s %q carries the machinery word %q at %s; a shared vocabulary package names what a layer holds or asks for, and the machine belongs in an adapter%s",
				label, kind, d.name, word, d.site, func() string {
					if reason, ok := exempt[d.name]; ok {
						return " — the only exempted form is an interface, and this is not one: " + reason
					}
					return ""
				}()))
			break
		}
		if d.isStruct && d.hasMethod {
			out = append(out, fmt.Sprintf("%s: struct %q grows methods at %s; a shared vocabulary struct is a value shape, and behaviour attached to it is an implementation riding in on a name every layer can read",
				label, d.name, d.site))
			continue
		}
		if !d.isInterface && !d.isStruct && d.hasMethod {
			if _, ok := identityConversions[d.name]; ok {
				continue
			}
			out = append(out, fmt.Sprintf("%s: identity type %q grows methods at %s, and it is not in identityConversions, so nothing in the plan asked for it",
				label, d.name, d.site))
		}
	}
	return out
}

// TestSharedVocabularyPackagesDeclareNoImplementationType is the second half of 8.2: contract, agent
// and ui declare no machinery type, and a struct in one of them grows no methods.
func TestSharedVocabularyPackagesDeclareNoImplementationType(t *testing.T) {
	for _, pkg := range []struct{ dir, name, label string }{
		{dir: ".", name: "agent", label: "internal/agent"},
		{dir: "../contract", name: "contract", label: "internal/contract"},
		{dir: "../ui", name: "ui", label: "internal/ui"},
	} {
		decls := collectTypeDecls(t, pkg.dir, pkg.name)
		if len(decls) == 0 {
			t.Fatalf("%s declares no types at all, so the guard is not covering it", pkg.label)
		}
		for _, violation := range implementationTypeViolations(decls, portsNamedByThePlan, pkg.label) {
			t.Error(violation)
		}
	}
}

// TestImplementationTypeGuardRejectsMachinery proves that guard has teeth, with declarations that do
// not exist in the tree.
func TestImplementationTypeGuardRejectsMachinery(t *testing.T) {
	bad := []typeDecl{
		{name: "DraftAdapter", isInterface: false, site: "synthetic"},
		{name: "TelegramClient", isInterface: false, site: "synthetic"},
		{name: "RunLoop", isInterface: false, site: "synthetic"},
		{name: "DraftStore", isInterface: true, site: "synthetic"},
		{name: "MarkupRenderer", isInterface: false, site: "synthetic"},
		{name: "CommandRegistry", isInterface: true, site: "synthetic"},
	}
	for _, want := range bad {
		if len(implementationTypeViolations([]typeDecl{want}, portsNamedByThePlan, "synthetic")) == 0 {
			t.Errorf("guard accepted %q, which it must reject", want.name)
		}
	}
	// The exempted port is accepted only while it is an interface: same name, concrete struct, and the
	// exemption must not save it.
	if len(implementationTypeViolations([]typeDecl{{name: "RunDriver", isInterface: false, site: "synthetic"}}, portsNamedByThePlan, "synthetic")) == 0 {
		t.Error("guard accepted a concrete RunDriver, which the port exemption must not cover")
	}
	if len(implementationTypeViolations([]typeDecl{{name: "RunDriver", isInterface: true, site: "synthetic"}}, portsNamedByThePlan, "synthetic")) != 0 {
		t.Error("guard rejected the port the plan names, which it must accept")
	}
}

// TestIdentityConversionRuleRejectsUnlistedConversions proves the identity exception is a list and not a
// loophole: the same shape that ConversationID is allowed, unlisted, is reported.
func TestIdentityConversionRuleRejectsUnlistedConversions(t *testing.T) {
	if len(implementationTypeViolations([]typeDecl{{name: "RunLabel", isInterface: false, isStruct: false, hasMethod: true, site: "synthetic"}}, portsNamedByThePlan, "synthetic")) == 0 {
		t.Error("guard accepted an unlisted identity type growing methods, which it must reject")
	}
	if len(implementationTypeViolations([]typeDecl{{name: "ConversationID", isInterface: false, isStruct: false, hasMethod: true, site: "synthetic"}}, portsNamedByThePlan, "synthetic")) != 0 {
		t.Error("guard rejected the identity conversion the plan names, which it must accept")
	}
}

// TestExemptIdentityConversionsAreDeclared keeps the third exemption honest in the same way as the other
// two: the listed name must be a real declared identity type that really carries a method.
func TestExemptIdentityConversionsAreDeclared(t *testing.T) {
	declared := map[string]bool{}
	for _, pkg := range []struct{ dir, name string }{
		{dir: ".", name: "agent"},
		{dir: "../contract", name: "contract"},
		{dir: "../ui", name: "ui"},
	} {
		for _, d := range collectTypeDecls(t, pkg.dir, pkg.name) {
			if !d.isInterface && !d.isStruct && d.hasMethod {
				declared[d.name] = true
			}
		}
	}
	for name := range identityConversions {
		if !declared[name] {
			t.Errorf("no shared vocabulary package declares an identity type %s with methods, yet %q lists it; drop the entry", name, "identityConversions")
		}
	}
}

// TestExemptPortsAreDeclaredPorts keeps the port exemption honest in the same way the presentation
// exemption is kept honest: the exempted name must be an interface the package actually declares.
func TestExemptPortsAreDeclaredPorts(t *testing.T) {
	declared := map[string]bool{}
	for _, d := range collectTypeDecls(t, ".", "agent") {
		if d.isInterface {
			declared[d.name] = true
		}
	}
	for name := range portsNamedByThePlan {
		if !declared[name] {
			t.Errorf("internal/agent does not declare an interface named %s, yet %q exempts it; drop the exemption", name, "portsNamedByThePlan")
		}
	}
}
