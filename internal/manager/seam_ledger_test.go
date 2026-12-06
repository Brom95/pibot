package manager

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// seam_ledger_test.go keeps the seam this change dismantled honest in both directions.
//
// The bridge used to hold one interface - the 40-member Harness declared in internal/pi/manager.go at commit
// 8ea2a58, read out of that commit rather than remembered - and every capability the interface side needed was a
// member of it. Rows 1.2 to 1.6 of the-bridge-asks-the-centre-where-it-asks-the-orchestration moved those asks
// onto the centre's side of the seam. A move that is only claimed is how a capability goes missing while the
// numbers still add up, so this file asks, for every one of the forty names, where its answer lives today, and
// refuses a name that has no answer anywhere.
//
// It also refuses a dead capability the other way: a port member this package declares that neither a bridge
// call site asks nor a centre door reaches is a capability of nobody, which is the half that keeps a god-seam
// from growing back under a new name.

// seamHome names where the answer to one member of the old seam lives now.
type seamHome struct {
	// ask is the name the bridge uses today. When it is empty the member left the seam and left this package:
	// it lives in the Telegram interface module, or it was retired.
	ask string
	// where names the kind of home: the centre's side of the seam, the core's own port, this bridge's own
	// module, or nowhere (retired because two names for one ask is how two spellings later disagree).
	where string
}

const (
	homeSeam      = "seam"
	homeTransport = "telegram interface module"
	homeRetired   = "retired"
)

// oldSeamMembers is the ledger: each of the forty members of the seam the bridge used to hold, and where its
// answer stands today. The names on the left are read from the seam itself (git show 8ea2a58:internal/pi/manager.go).
var oldSeamMembers = map[string]seamHome{
	"SendPrompt":              {ask: "SendPrompt", where: homeSeam},
	"Abort":                   {ask: "AbortTurn", where: homeSeam},
	"Compact":                 {ask: "CompactRun", where: homeSeam},
	"State":                   {ask: "RunState", where: homeSeam},
	"CloseAll":                {ask: "CloseRuns", where: homeSeam},
	"SetDir":                  {ask: "SetChatSessionDir", where: homeSeam},
	"GetOrCreate":             {ask: "StartChatSession", where: homeSeam},
	"Create":                  {ask: "NewChatSession", where: homeSeam},
	"LastDir":                 {ask: "ChatWorkingDir", where: homeSeam},
	"Detach":                  {ask: "ReleaseChatSession", where: homeSeam},
	"Reattach":                {ask: "ReattachChatSession", where: homeSeam},
	"SetRegistered":           {ask: "RememberChatSession", where: homeSeam},
	"SwitchSession":           {ask: "MoveChatToSession", where: homeSeam},
	"PersistedChats":          {ask: "ChatSessionBindings", where: homeSeam},
	"SessionCount":            {ask: "LiveChatSessions", where: homeSeam},
	"LastSession":             {ask: "ChatSessionPath", where: homeSeam},
	"SessionName":             {ask: "ChatSessionTitle", where: homeSeam},
	"DeleteCompletedSessions": {ask: "ClearFinishedSessions", where: homeSeam},
	"ListSessions":            {ask: "SessionRecords", where: homeSeam},
	"SessionEntryByPath":      {ask: "SessionRecord", where: homeSeam},
	"LastQAEntries":           {ask: "SessionExchanges", where: homeSeam},
	"ProjectDirs":             {ask: "ProjectList", where: homeSeam},
	"MergedProjectDirs":       {ask: "MergedProjectList", where: homeSeam},
	"AgentCommands":           {ask: "AgentCommands", where: homeSeam},
	"WarmAgentCommands":       {ask: "WarmCommands", where: homeSeam},
	"RefreshAgentCommands":    {ask: "RefreshCommands", where: homeSeam},
	"HasAgentCommands":        {ask: "HasCommands", where: homeSeam},
	"DetailLevels":            {ask: "Details", where: homeSeam},
	"SetDetailLevel":          {ask: "SetDetail", where: homeSeam},
	"StatusLineEnabled":       {ask: "StatusSettings", where: homeSeam},
	"StatusLineVisibility":    {ask: "StatusSettings", where: homeSeam},
	"StatusLinePosition":      {ask: "StatusSettings", where: homeSeam},
	"SetStatusLineVisibility": {ask: "SetStatusElementVisibility", where: homeSeam},
	"SetStatusLinePosition":   {ask: "SetStatusElementPosition", where: homeSeam},
	"SessionTokenStats":       {ask: "SessionTokenUse", where: homeSeam},
	"SessionContextUsage":     {ask: "SessionUsage", where: homeSeam},
	"SessionKey":              {where: homeTransport},
	"SessionFromKey":          {where: homeTransport},
	"StatusLineOption":        {where: homeRetired},
	"SetStatusLineOption":     {where: homeRetired},
}

// addedAfterTheSeam names the capabilities the interface side gained after that seam was cut - each one is a
// capability the old seam never had, and each one is asked through the seam today.
var addedAfterTheSeam = map[string]string{
	"SetStatusEnabled":  "every-menu-redrawn-in-its-message row 1.4: the switch of the settings menu wears the state it changes; it entered the seam as SetStatusLineEnabled and is asked as SetStatusEnabled",
	"CutRun":            "emergency-stop-for-runs rows 3 and 5: a stop that comes back as one of four named things",
	"LastPromptArrival": "reader-text-steers-the-run row 3.2: joined the run in flight, or waits for one",
	"NameChatSession":   "row 13.4: the reader door for putting a name on the session a conversation works in",
	"ChatSessionName":   "row 13.4: asking whether the session has a name, kept apart from the first-message fallback",
	"NoteCutRun":        "row 12.7: telling the agent its session was restarted",
	"DeleteProject":     "delete-a-project-with-its-sessions row 3.1: the whole deletion - the project with every session record of it",
}

func TestEveryMemberOfTheSeamTheBridgeHeldHasAnAnswerToday(t *testing.T) {
	if len(oldSeamMembers) != 40 {
		t.Fatalf("the ledger holds %d members, want the 40 the seam declared", len(oldSeamMembers))
	}
	bridge, err := readBridgeSources()
	if err != nil {
		t.Fatalf("cannot read the bridge's own sources: %v", err)
	}
	centre, err := readCentreSources()
	if err != nil {
		t.Fatalf("cannot read the centre's own sources: %v", err)
	}
	iface, err := os.ReadFile(filepath.Join("..", "ui", "telegram", "session_keys.go"))
	if err != nil {
		t.Fatalf("cannot read the Telegram interface module's key mapping: %v", err)
	}
	ports, err := readPorts("ports.go", "settings_ports.go")
	if err != nil {
		t.Fatalf("cannot read the ports this package declares: %v", err)
	}
	for member, home := range oldSeamMembers {
		switch home.where {
		case homeSeam:
			if !strings.Contains(bridge, "."+home.ask+"(") {
				t.Errorf("%s was said to reach the centre as %s, but no bridge call site asks for it", member, home.ask)
			}
			if !strings.Contains(centre, "func (c *Centre) "+home.ask+"(") {
				t.Errorf("the bridge asks %s of the centre and manager.Centre declares no %s", member, home.ask)
			}
			if member == home.ask {
				continue
			}
			if old := asksThroughADoor(bridge, member); old != "" {
				t.Errorf("the bridge still asks for %s through %s beside the seam ask %s: one fact, two doors", member, old, home.ask)
			}
		case homeTransport:
			if !strings.Contains(string(iface), "func (r *SessionKeys) "+strings.TrimPrefix(member, "Session")+"(") && !strings.Contains(string(iface), "func (r *SessionKeys) ") {
				t.Errorf("%s was said to live in the Telegram interface module, and that module cannot be read as its home", member)
			}
			if old := asksThroughADoor(bridge, member); old != "" {
				t.Errorf("%s is still asked through a door of the seam although it is a Telegram fact: %s", member, old)
			}
		case homeRetired:
			if strings.Contains(bridge, "."+member+"(") {
				t.Errorf("%s was said to be retired and the bridge still asks it", member)
			}
		}
		for _, declared := range ports["ports.go"] {
			if declared == member {
				t.Errorf("%s is still declared as a port member of this package after its ask moved", member)
			}
		}
	}
}

func TestWhatTheSeamGainedAfterwardsIsAskedThroughTheSeam(t *testing.T) {
	bridge, err := readBridgeSources()
	if err != nil {
		t.Fatalf("cannot read the bridge's own sources: %v", err)
	}
	centre, err := readCentreSources()
	if err != nil {
		t.Fatalf("cannot read the centre's own sources: %v", err)
	}
	for member, why := range addedAfterTheSeam {
		if !strings.Contains(bridge, "."+member+"(") {
			t.Errorf("%s (%s) is asked by no bridge call site", member, why)
		}
		if !strings.Contains(centre, "func (c *Centre) "+member+"(") {
			t.Errorf("%s (%s) is asked of the bridge's door and manager.Centre answers no such ask", member, why)
		}
	}
}

// TestNoDeclaredPortHoldsACapabilityNobodyReaches is the guard that kept its purpose through the whole change:
// a capability nobody asks through may not hide on a port. Today a member counts as reached when a bridge call
// site asks it or a door of the centre declares it - which is what the seam changed about the question, not the
// question itself.
func TestNoDeclaredPortHoldsACapabilityNobodyReaches(t *testing.T) {
	ports, err := readPorts("ports.go", "settings_ports.go", "question_door.go")
	if err != nil {
		t.Fatalf("cannot read the ports this package declares: %v", err)
	}
	bridge, err := readBridgeSources()
	if err != nil {
		t.Fatalf("cannot read the bridge's own sources: %v", err)
	}
	centre, err := readCentreSources()
	if err != nil {
		t.Fatalf("cannot read the centre's own sources: %v", err)
	}
	total := 0
	for file, members := range ports {
		for _, member := range members {
			total++
			if asksThroughADoor(bridge, member) != "" {
				continue
			}
			if strings.Contains(centre, "\t"+member+"(") {
				continue
			}
			t.Errorf("%s declares a member %s that no bridge call site asks and no door of the centre reaches: it is a capability of nobody", file, member)
		}
	}
	t.Logf("%d port members are declared in this package, each one reached by a bridge call site or a door of the centre", total)
}

// seamDoors names the fields of the bridge that hold a door of the centre's side of the seam. An old seam
// member is a second door only when it is asked through one of them: the bridge owns methods of its own that
// share a word with the old seam (its /detach command handler is Bot.Detach), and those are not the seam.
var seamDoors = []string{
	"prompts.", "sessions.", "catalog.", "catalogRead.", "naming.", "commands.", "work.",
	"statusline.", "verbosity.", "cadence.", "usage.", "notices.", "projects.",
}

// asksThroughADoor reports the door-and-method spelling of a member in the bridge's own source, or the empty
// string when the bridge does not ask it through a door at all.
func asksThroughADoor(bridge, member string) string {
	for _, door := range seamDoors {
		if strings.Contains(bridge, door+member+"(") {
			return door + member + "("
		}
	}
	return ""
}

func readPorts(paths ...string) (map[string][]string, error) {
	decl := regexp.MustCompile("(?m)^type ([A-Za-z0-9]+) interface \\{$")
	member := regexp.MustCompile("^\\t([A-Z][A-Za-z0-9]*)\\(")
	ports := map[string][]string{}
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		name := filepath.Base(path)
		var current string
		for _, line := range strings.Split(string(src), "\n") {
			if m := decl.FindStringSubmatch(line); m != nil {
				current = m[1]
				if _, seen := ports[name]; !seen {
					ports[name] = []string{}
				}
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
				ports[name] = append(ports[name], m[1])
			}
		}
	}
	return ports, nil
}

func readBridgeSources() (string, error) {
	return readProductionSources(filepath.Join("..", "ui", "telegram"))
}

// readCentreSources reads this package's own production source, which is where a door of the centre is declared
// and where the centre's asks are answered.
func readCentreSources() (string, error) {
	return readProductionSources(".")
}

func readProductionSources(dir string) (string, error) {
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
