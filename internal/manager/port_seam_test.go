package manager

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The ports in ports.go are what the bridge asks through. A member no call site in the bridge ever
// reaches is a capability hiding inside a port nobody uses - which is not hypothetical: the seam guard
// this one replaces (harness_seam_test.go, deleted by row 3.5 together with the 40-member seam it
// measured) found five such members the first time it ran, and the seam shrank from 42 to 37 because
// of them.
//
// What this guard does and does not do. It reads every port this package declares and, for each member,
// requires a call site in the bridge's own non-test sources - any call naming that method, because the
// bridge copies a port into a local value when it hands it to the centre (drain.go does exactly that
// with the turn cutter). It does not prove the member is used correctly: it refuses a declared
// capability the bridge never asks for, which is the half that keeps a god-seam from growing back.
func TestEachPortDeclaresOnlyWhatTheBridgeAsksThrough(t *testing.T) {
	ports, err := readPorts("ports.go")
	if err != nil {
		t.Fatalf("cannot read the ports this package declares: %v", err)
	}
	bridge, err := readBridgeSources()
	if err != nil {
		t.Fatalf("cannot read the bridge's own sources: %v", err)
	}
	if len(ports) == 0 {
		t.Fatalf("no port is declared in ports.go")
	}
	for port, members := range ports {
		for _, member := range members {
			if strings.Contains(bridge, "."+member+"(") {
				continue
			}
			t.Errorf("port %s declares %s which the bridge never calls: no call site in internal/ui/telegram asks for it, so it is a capability of nobody", port, member)
		}
	}
}

// TestThePortsCoverTheSeamTheyReplaced is the other direction, stated as the number the split was
// measured at: the seam the bridge used to hold declared 40 members, and the seven ports together must
// declare exactly that many - because the split row 3.5 made was a partition of that seam, not a new
// list invented on the way.
func TestThePortsCoverTheSeamTheyReplaced(t *testing.T) {
	ports, err := readPorts("ports.go")
	if err != nil {
		t.Fatalf("cannot read the ports this package declares: %v", err)
	}
	total := 0
	owner := map[string]string{}
	for port, members := range ports {
		for _, member := range members {
			if other, dup := owner[member]; dup {
				t.Errorf("%s is declared by both %s and %s: a capability the bridge asks through belongs to one port", member, other, port)
			}
			owner[member] = port
			total++
		}
	}
	bridge, err := readBridgeSources()
	if err != nil {
		t.Fatalf("cannot read the bridge's own sources: %v", err)
	}
	// movedToAbstractionPorts names each member of the old seam that no longer travels on
	// a pi port because the abstraction's own port answers it. Row 3.4 moved the project
	// reads onto agent.ProjectSource (Projects and MergedProjects), and the seam guard in
	// this very file is what proved the move had to take the reader's two project members
	// with it: a port may not keep a member no call site asks through.
	moved := map[string]string{
		// Row 3.4 put the project read onto the abstraction's own port (agent.ProjectSource), and row 1.6 of
		// the-bridge-asks-the-centre-where-it-asks-the-orchestration moved the bridge's ask for it onto the seam,
		// where it is ProjectList and MergedProjectList and the centre reaches the port through its own door.
		"ProjectDirs":       "ProjectList",
		"MergedProjectDirs": "MergedProjectList",
		// Row 3.4 closed the same way, one step later: the three session reads the bridge asked through a
		// centre-declared reader port are declared in the core's own session port (agent.SessionCatalog in
		// internal/agent), and the bridge asks them under those names now. The check below is what makes the
		// move a fact rather than a claim - the member has to be gone from every pi port, and a bridge call
		// site has to ask the abstraction's name. The entry type the two listing members spoke
		// (pi.SessionEntry) went with them; the core already carries the same fields (agent.SessionMeta).
		"ListSessions":       "Sessions",
		"SessionEntryByPath": "SessionByRef",
		"LastQAEntries":      "History",
	}
	// movedOntoTheSeam names each member of the old seam that the bridge now asks through the centre's
	// side of the seam rather than through a port of this package (row 1.3 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration). The capability is one answer in one place -
	// Manager still holds the command cache and its warming, and the centre reaches them through Doors.Commands
	// - so what left is the bridge's door onto it, not the work.
	movedOntoTheSeam := map[string]string{
		"AgentCommands":        "row 1.3: the commands the agent said it can do, asked through manager.Centre.AgentCommands",
		"WarmAgentCommands":    "row 1.3: the warm before a menu is offered, asked through manager.Centre.WarmCommands",
		"RefreshAgentCommands": "row 1.3: the drop that makes the agent answer again, asked through manager.Centre.RefreshCommands",
		"HasAgentCommands":     "row 1.3: whether a real answer is held, asked through manager.Centre.HasCommands",
		// Row 1.4 took the whole prompt path the same way: the reader's words, the drain's turn cut, the
		// compression, the run's state, what became of the last message, and the closing of every run at
		// shutdown are asked through the centre, which reaches them through its own Doors.Prompts.
		"SendPrompt":         "row 1.4: the reader's words, handed on by manager.Centre.SendPrompt",
		"Abort":              "row 1.4: the drain's end-of-turn, handed on by manager.Centre.AbortTurn",
		"Compact":            "row 1.4: the compression the reader asked for, handed on by manager.Centre.CompactRun",
		"State":              "row 1.4: what the run is doing, asked of manager.Centre.RunState",
		"CloseAll":           "row 1.4: the letting-go of every run at shutdown, asked of manager.Centre.CloseRuns",
		// Row 1.6 took the session's figures the same way: the bridge asks the centre what the conversation's
		// session has spent, and the centre answers from the session reader it already holds. The port that
		// carried these two members is gone, because no call site asks through it any more.
		"SessionTokenStats":   "row 1.6: the tokens a session spent, asked of manager.Centre.SessionTokenUse",
		"SessionContextUsage": "row 1.6: how full the model's window is, asked of manager.Centre.SessionUsage",
	}
	// addedThenMovedToSeam names the two members this package added to the ports that row 1.4 then moved
	// onto the centre's side of the seam: they were never members of the old 40, so they belong to the added
	// side of the arithmetic and not to the 40, exactly like the three that moved to their values' home.
	addedThenMovedToSeam := map[string]string{
		"CutRun":            "emergency-stop-for-runs rows 3 and 5, then row 1.4: a stop that comes back as one of four named things, now asked of manager.Centre.CutRun",
		"LastPromptArrival": "reader-text-steers-the-run row 3.2, then row 1.4: joined the run in flight, or waits for one - now asked of manager.Centre.LastPromptArrival",
	}
	// leftForTransport names each member of the old seam that left for the Telegram interface
	// module instead of joining any port, because what it does is a Telegram fact: mapping a long
	// session record path to the short key a button can carry. The Master ruled it so on 2026-11-03.
	// The accounting is honest only if the interface module really declares the replacement, so it
	// is read here rather than assumed.
	leftForTransport := map[string]string{
		"SessionKey":     "KeyFor",
		"SessionFromKey": "Resolve",
	}
	iface, err := os.ReadFile(filepath.Join("..", "ui", "telegram", "session_keys.go"))
	if err != nil {
		t.Fatalf("cannot read the Telegram interface module's key mapping: %v", err)
	}
	for seamMember, interfaceMember := range leftForTransport {
		if _, declared := owner[seamMember]; declared {
			t.Errorf("%s is still declared on a pi port after moving to the Telegram interface module", seamMember)
		}
		if !strings.Contains(string(iface), "func (r *SessionKeys) "+interfaceMember+"(") {
			t.Errorf("%s was said to move to the Telegram interface module's SessionKeys.%s, but that module does not declare it", seamMember, interfaceMember)
		}
	}
	for seamMember := range addedThenMovedToSeam {
		if _, declared := owner[seamMember]; declared {
			t.Errorf("%s is counted as added and then moved onto the seam but is still declared on a port of this package", seamMember)
		}
		if !strings.Contains(bridge, "."+seamMember+"(") {
			t.Errorf("%s was said to move onto the centre's side of the seam, but no bridge call site asks for it", seamMember)
		}
	}
	for seamMember := range movedOntoTheSeam {
		if _, declared := owner[seamMember]; declared {
			t.Errorf("%s is still declared on a port of this package after row 1.3 moved the ask onto the centre's side of the seam", seamMember)
		}
	}
	for seamMember, abstractionMember := range moved {
		if _, declared := owner[seamMember]; declared {
			t.Errorf("%s is still declared on a pi port after moving to the abstraction's project port", seamMember)
		}
		if !strings.Contains(bridge, "."+abstractionMember+"(") {
			t.Errorf("%s was said to move to the abstraction's own port as %s, but no bridge call site asks for it", seamMember, abstractionMember)
		}
	}
	// addedCount names members the old 40-member seam never had - capabilities this change added, each with
	// its reason named here rather than slipping in as an unexplained extra.
	addedCount := map[string]string{
		"NoteCutRun": "row 12.7: telling the agent its session was restarted is a capability the old seam never carried",
		// Row 13.4 added the naming door the reader was missing: naming the session a chat works in, and asking
		// what that session is called when it is called at all. Neither half existed in the old seam, and the
		// second one exists because a name and a display fallback are not the same answer.
		"NameChatSession": "row 13.4: the reader door for putting a name on the session this chat works in",
		"ChatSessionName": "row 13.4: asking whether the session has a name, kept apart from the first-message fallback",
		// emergency-stop-for-runs row 3: the reader's stop has to reach a centre that can end a turn the
		// reader is not waiting on. The old seam's Abort waited for the conversation to go idle and gave up
		// on the fact of whether the cut landed, so the interface had nothing honest to word (row 5).
		// send-each-block-as-its-own-message rows 4.1 and 4.2: a chat chooses how the stream of its run is
		// delivered - each block as a message, or 30-second windows - and the choice is the centre's to keep,
		// because it is the state a chat survives with. The door reads it for the delivery path and writes it
		// for the reader's tap; neither half existed in the old seam, which knew one delivery and no choice.
		// every-menu-redrawn-in-its-message row 1.4: the statusline switch of the settings menu wears the state
		// it changes, so a bridge call site now asks the setter that writes it. This member is not new to the
		// centre - it entered the old seam on 2026-10-31 beside the state it writes - but the capability ports
		// left it out when they replaced that seam, and this guard's arithmetic did not see the drop: a member
		// that left the ports and a member that joined them cancel out in the total. It is counted here because
		// the rule the guard exists for is the one it now meets: a port member is a member some call site asks.
	}
	// movedHome names the members whose port declaration left this package for the package that owns the
	// values they carry - the detail level, the cadence, the status line's parts (row 16.6 of
	// layered-module-architecture). They are still one declaration each, and the bridge still asks them;
	// only the door they are asked through moved, from the engine's door file to the home of the values.
	movedHome := map[string]string{
		"DetailLevels": "manager", "SetDetailLevel": "manager",
		"StatusLineEnabled": "manager", "SetStatusLineEnabled": "manager",
		"StatusLineVisibility": "manager", "SetStatusLineVisibility": "manager",
		"StatusLinePosition": "manager", "SetStatusLinePosition": "manager",
		"CadenceMode": "manager", "SetCadenceMode": "manager",
	}
	// retiredSeamMembers names members the old seam carried that this change took out of use rather than
	// moved. StatusLineOption and SetStatusLineOption were the bridge's second spelling of the element
	// switch: after the consolidation each was a two-line delegation to the other name, and the row that
	// spends this change's seam debt (5.2) removed the second spelling, because a port member is a member
	// some call site asks and two names for one ask is how two spellings can later disagree about what
	// "context" means. They are counted here, not dropped, so the arithmetic below still holds the old
	// seam's forty members to account.
	retiredSeamMembers := map[string]string{
		"StatusLineOption":    "row 5.2 of layered-module-architecture: the bridge's second spelling of the element switch, gone rather than kept as a delegation",
		"SetStatusLineOption": "row 5.2 of layered-module-architecture: the setter of that second spelling, gone for the same reason",
	}
	// The home of the values is read once, before both checks that need it: a member that moved there has
	// to be declared by it, and a member this change retired has to be gone from it.
	homeFile, err := os.ReadFile("settings_ports.go")
	if err != nil {
		t.Errorf("the settings ports row 16.6 moved have no home to read: %v", err)
	}
	for member, why := range retiredSeamMembers {
		if _, declared := owner[member]; declared {
			t.Errorf("%s is counted as retired (%s) but is still declared on a port of this package", member, why)
		}
		if err == nil && strings.Contains(string(homeFile), member+"(") {
			t.Errorf("%s is counted as retired but the package that owns its values still declares it", member)
		}
	}
	for member, why := range addedCount {
		if _, declared := owner[member]; !declared {
			t.Errorf("%s is counted as added (%s) but is declared on no port", member, why)
		}
	}
	for member := range movedHome {
		if _, declared := owner[member]; declared {
			t.Errorf("%s is still declared on a port of this package after row 16.6 moved it to the home of its values", member)
		}
		if err == nil && !strings.Contains(string(homeFile), member+"(") {
			t.Errorf("%s was said to move to the package that owns its values, but that package does not declare it", member)
		}
	}
	// Three of the members that moved home are members this change added to the ports, not members the old
	// seam had, so they belong to the added side of the arithmetic and not to the 40.
	movedHomeAdded := 3 // CadenceMode, SetCadenceMode, SetStatusLineEnabled
	if total+len(moved)+len(leftForTransport)+len(movedHome)+len(retiredSeamMembers)+len(movedOntoTheSeam)+len(addedThenMovedToSeam) != 40+len(addedCount)+movedHomeAdded+len(addedThenMovedToSeam) {
		t.Errorf("the ports declare %d members, %d moved to abstraction ports, %d left for the Telegram interface module, %d moved to the home of their values, %d retired by this change and %d moved onto the centre's side of the seam; the seam they replaced declared 40 with %d members added here, %d more added and then moved to their values' home and %d more added and then moved onto the seam", total, len(moved), len(leftForTransport), len(movedHome), len(retiredSeamMembers), len(movedOntoTheSeam), len(addedCount), movedHomeAdded, len(addedThenMovedToSeam))
	}
	if _, err := os.Stat("harness_seam_test.go"); err == nil {
		t.Errorf("harness_seam_test.go still exists: the seam interface it measured is gone, and the guard moved to this file")
	}
	src, err := os.ReadFile("manager.go")
	if err == nil && strings.Contains(string(src), "type Harness"+" interface {") {
		t.Errorf("manager.go still declares the god-seam interface row 3.5 removes")
	}
}

func readPorts(path string) (map[string][]string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	decl := regexp.MustCompile("(?m)^type ([A-Za-z0-9]+) interface \\{$")
	member := regexp.MustCompile("^\t([A-Z][A-Za-z0-9]*)\\(")
	ports := map[string][]string{}
	var current string
	for _, line := range strings.Split(string(src), "\n") {
		if m := decl.FindStringSubmatch(line); m != nil {
			current = m[1]
			ports[current] = nil
			continue
		}
		if current == "" {
			continue
		}
		if line == "}" {
			current = ""
			continue
		}
		if m := member.FindStringSubmatch(line); m != nil {
			ports[current] = append(ports[current], m[1])
		}
	}
	return ports, nil
}

func readBridgeSources() (string, error) {
	dir := filepath.Join("..", "ui", "telegram")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var all strings.Builder
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), "_test.go") || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return "", err
		}
		all.Write(src)
		all.WriteString("\n")
	}
	return all.String(), nil
}
