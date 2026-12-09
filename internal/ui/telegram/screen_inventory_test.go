package telegram

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/manager"
)

// screenEntryPoints is the interface's own inventory: each entry point that draws a view, and the
// identity the centre names for it. The test below reads this module's sources so the table stays the
// truth rather than a summary of it. The mapping runs one way on purpose: the centre's vocabulary carries
// identities, and the interface turns an identity into a screen with its wording and its keys - which is
// what the layer-boundaries spec allows, and why Screens answers ui.View rather than ui.Screen.
var screenEntryPoints = map[string]string{
	"editToStartMenu":           "start",
	"SendManagementMenu":        "management",
	"SendProjectList":           "projects",
	"editToProjectList":         "projects",
	"SendManageMenu":            "manage-project",
	"SendSessionList":           "sessions",
	"SendDetailMenu":            "detail",
	"editToDetailMenu":          "detail",
	"SendDetailLevelMenu":       "detail-stream",
	"SendStatuslineMenu":        "statusline",
	"SendStatuslineElementMenu": "statusline-element",
	"SendCadenceMenu":           "cadence",
	"SendHarnessMenu":           "harness",
	"SendThinkingMenu":          "thinking",
	"SendDirBrowser":            "dir-browser",
	"SendDirBrowserPage":        "dir-browser",
	"SendFileListing":           "file-listing",
	"SendFileListingPage":       "file-listing",
}

// drawingEntryPointsAreNotViews names the senders that match the drawing pattern but are not views: they
// render whatever they are handed, so the view they draw is named by the entry point that calls them.
var drawingEntryPointsAreNotViews = map[string]string{
	"SendRichMenu":  "a sender of text plus rows given to it by a caller; the view is named by that caller",
	"SendRich":      "a sender of a rich message payload, with no view of its own to name",
	"SendMarkup":    "a sender of text with a caller-supplied keyboard; the view belongs to the caller",
	"SendNotifying": "a sender of a plain message; a notice is not a view a reader navigates",
	"SendStatus":    "the boot notice: one message about the daemon, not a view a conversation is shown",
}

// TestTheScreensTheCentreNamesAreTheScreensThisModuleDraws is the cross-check that keeps the centre's
// screens answer from being a fiction: every drawing entry point in this package has to be in the table
// above, and every identity in the centre's vocabulary has to be drawn by at least one entry point here.
//
// Fails when: a screen is added to this module without an identity in the centre's vocabulary, when the
// centre names a view nothing here draws, or when an entry point is renamed and the table stops matching
// the sources it claims to describe.
func TestTheScreensTheCentreNamesAreTheScreensThisModuleDraws(t *testing.T) {
	entryPoint := regexp.MustCompile(`^func \(b \*Bot\) ((?:Send|editTo)[A-Z][A-Za-z0-9]*)\(`)

	entries := map[string]bool{}
	sources, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("cannot list this module's sources: %v", err)
	}
	for _, name := range sources {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("cannot read %s: %v", name, err)
		}
		for _, line := range strings.Split(string(src), "\n") {
			if m := entryPoint.FindStringSubmatch(line); m != nil {
				entries[m[1]] = true
			}
		}
	}

	for entry := range entries {
		if _, mapped := screenEntryPoints[entry]; mapped {
			continue
		}
		if why, excused := drawingEntryPointsAreNotViews[entry]; excused {
			_ = why
			continue
		}
		t.Errorf("%s draws a screen but is neither in screenEntryPoints nor excused; the centre's screens answer cannot name a view it does not know about", entry)
	}

	for entry, id := range screenEntryPoints {
		if !entries[entry] {
			t.Errorf("screenEntryPoints names %s, which this module no longer declares", entry)
		}
		found := false
		for _, want := range manager.ScreenIDs() {
			if want == id {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("screenEntryPoints maps %s to %q, which the centre does not name in ScreenIDs", entry, id)
		}
	}

	drawn := map[string]bool{}
	for _, id := range screenEntryPoints {
		drawn[id] = true
	}
	for _, id := range manager.ScreenIDs() {
		if !drawn[id] {
			t.Errorf("the centre names view %q in ScreenIDs, but nothing in this module draws it", id)
		}
	}
}
