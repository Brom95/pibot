// The reader's word of 2026-12-09: «позволять переходы по символическим ссылкам», and on the scope question his tap «По любым ссылкам»:
// navigation works through links leading outside the project as well, and the ban on sending files outside the project stays in place.
package telegram

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// linkScreenFixture makes a project holding a link to a directory inside it, a link to a directory outside it, a link to the project's own
// parent, and a broken link. The outside directory holds a subdirectory of its own, so a listing walked into it carries an entry to name.
func linkScreenFixture(t *testing.T) (project, outside string) {
	t.Helper()
	project = t.TempDir()
	outside = t.TempDir()
	if err := os.Mkdir(filepath.Join(project, "realdir"), 0o755); err != nil {
		t.Fatalf("cannot make the inside directory: %v", err)
	}
	writeFile(t, filepath.Join(project, "realdir", "inner.txt"), "inside the project")
	if err := os.Mkdir(filepath.Join(outside, "secretdir"), 0o755); err != nil {
		t.Fatalf("cannot make the outside directory: %v", err)
	}
	if err := os.Mkdir(filepath.Join(outside, "secretdir", "innerdir"), 0o755); err != nil {
		t.Fatalf("cannot make the outside subdirectory: %v", err)
	}
	if err := os.Symlink(filepath.Join(project, "realdir"), filepath.Join(project, "linkdir")); err != nil {
		t.Fatalf("cannot link the inside directory: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "secretdir"), filepath.Join(project, "outlink")); err != nil {
		t.Fatalf("cannot link the outside directory: %v", err)
	}
	if err := os.Symlink(filepath.Dir(project), filepath.Join(project, "uplink")); err != nil {
		t.Fatalf("cannot link the project parent: %v", err)
	}
	if err := os.Symlink(filepath.Join(project, "nothing-here"), filepath.Join(project, "broken")); err != nil {
		t.Fatalf("cannot make the broken link: %v", err)
	}
	return project, outside
}

// TestALinkToADirectoryIsANavigableDirectoryControl: the kind a link carries comes from where it resolves. A link to a directory is a
// directory control on both screens, and its press walks into it - the defect of 2026-12-09 carried a link to a directory among the files,
// because entry.IsDir() is false for every symlink, so the reader could never navigate it.
func TestALinkToADirectoryIsANavigableDirectoryControl(t *testing.T) {
	project, _ := linkScreenFixture(t)
	b, ft := listingBot(t, project)

	if err := b.SendFileListing(context.Background(), 42, project, nil); err != nil {
		t.Fatalf("the file listing failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
	linkdir := filepath.Join(project, "linkdir")
	data, ok := controlForEntry(t, rows, b, linkdir)
	if !ok {
		t.Fatalf("the file listing offers no control for the link to a directory %q: labels %v", linkdir, buttonLabels(rows))
	}
	if !strings.HasPrefix(data, "nav:action:files:") {
		t.Fatalf("the link to a directory %q carries a file control %q, so pressing it asks to send a directory rather than walk into it: labels %v", linkdir, data, buttonLabels(rows))
	}
	if err := pressListing(b, data); err != nil {
		t.Fatalf("the press on the link failed: %v", err)
	}
	entries := strings.Join(listedEntries(t, pressedListingKeyboard(t, ft), b), ",")
	if !strings.Contains(entries, "inner.txt") {
		t.Fatalf("the press on the link to a directory drew no listing of where it leads: entries were %q", entries)
	}

	if err := b.SendDirBrowser(context.Background(), 42, project, nil); err != nil {
		t.Fatalf("the project browser failed: %v", err)
	}
	browserRows := sentListingKeyboard(t, ft)
	if _, ok := controlForEntry(t, browserRows, b, linkdir); !ok {
		t.Fatalf("the project browser offers no control for the link to a directory %q: labels %v", linkdir, buttonLabels(browserRows))
	}
}

// TestNavigationThroughALinkThatLeadsOutsideTheProject: the reader's tap «По любым ссылкам». A link leading outside the project navigates on
// both screens; a link leading above the chat's project carries no control on the file screen and the journal names it; a link that resolves
// to nothing is skipped and named in the journal; the listing outside the project offers no file control, because the send would refuse it.
func TestNavigationThroughALinkThatLeadsOutsideTheProject(t *testing.T) {
	project, _ := linkScreenFixture(t)
	b, ft := listingBot(t, project)

	var buf bytes.Buffer
	log.SetOutput(&buf)
	if err := b.SendFileListing(context.Background(), 42, project, nil); err != nil {
		t.Fatalf("the file listing failed: %v", err)
	}
	log.SetOutput(os.Stderr)
	rows := sentListingKeyboard(t, ft)
	recorded := buf.String()

	outlink := filepath.Join(project, "outlink")
	data, ok := controlForEntry(t, rows, b, outlink)
	if !ok {
		t.Fatalf("the file listing offers no control for the link leading outside the project %q: labels %v", outlink, buttonLabels(rows))
	}
	if !strings.HasPrefix(data, "nav:action:files:") {
		t.Fatalf("the link leading outside the project %q carries no directory control: data %q", outlink, data)
	}

	uplink := filepath.Join(project, "uplink")
	if _, ok := controlForEntry(t, rows, b, uplink); ok {
		t.Fatalf("the file listing offers a control for the link leading above the project %q: labels %v", uplink, buttonLabels(rows))
	}
	if !strings.Contains(recorded, "uplink") {
		t.Fatalf("the journal does not name the entry %q it refused to offer: %q", "uplink", recorded)
	}

	if _, ok := controlForEntry(t, rows, b, filepath.Join(project, "broken")); ok {
		t.Fatalf("the file listing offers a control for the broken link %q: labels %v", "broken", buttonLabels(rows))
	}
	if !strings.Contains(recorded, "broken") {
		t.Fatalf("the journal does not name the broken link %q: %q", "broken", recorded)
	}

	if err := pressListing(b, data); err != nil {
		t.Fatalf("the press on the outside link failed: %v", err)
	}
	joined := strings.Join(listedEntries(t, pressedListingKeyboard(t, ft), b), ",")
	if !strings.Contains(joined, "innerdir") {
		t.Fatalf("the press on the outside link drew no listing of where it leads: entries were %q", joined)
	}
	if strings.Contains(joined, "inner.txt") {
		t.Fatalf("the listing outside the project offers %q as sendable, but the send would refuse a file outside the project: entries were %q", "inner.txt", joined)
	}

	if err := b.SendDirBrowser(context.Background(), 42, project, nil); err != nil {
		t.Fatalf("the project browser failed: %v", err)
	}
	browserRows := sentListingKeyboard(t, ft)
	if _, ok := controlForEntry(t, browserRows, b, outlink); !ok {
		t.Fatalf("the project browser offers no control for the link leading outside the project %q: labels %v", outlink, buttonLabels(browserRows))
	}
}

// TestAFileLinkInsideTheProjectIsOffered: a file entry is offered only when the send that key resolves to will be honoured - the file stands
// inside the project the pressing chat works in, the same predicate the send uses. A file a link leads to inside the project is sendable, so
// the listing offers it even where it lies outside the directory being listed: the listing and the send keep one rule.
func TestAFileLinkInsideTheProjectIsOffered(t *testing.T) {
	project := t.TempDir()
	subA := filepath.Join(project, "subA")
	subB := filepath.Join(project, "subB")
	if err := os.Mkdir(subA, 0o755); err != nil {
		t.Fatalf("cannot make the first subdirectory: %v", err)
	}
	if err := os.Mkdir(subB, 0o755); err != nil {
		t.Fatalf("cannot make the second subdirectory: %v", err)
	}
	writeFile(t, filepath.Join(subB, "file.txt"), "in a sibling directory of the project")
	if err := os.Symlink(filepath.Join(subB, "file.txt"), filepath.Join(subA, "tob")); err != nil {
		t.Fatalf("cannot make the file link: %v", err)
	}

	b, ft := listingBot(t, project)
	if err := b.SendFileListing(context.Background(), 42, subA, nil); err != nil {
		t.Fatalf("the file listing of the subdirectory failed: %v", err)
	}
	rows := sentListingKeyboard(t, ft)
	if _, ok := controlForEntry(t, rows, b, filepath.Join(subA, "tob")); !ok {
		t.Fatalf("the listing of %q offers no control for the file link %q, which leads inside the project and its send would be honoured: labels %v", subA, "tob", buttonLabels(rows))
	}
}
