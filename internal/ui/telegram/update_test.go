package telegram

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/build"
)

// The version this build carries and the latest release tag are compared as versions, not as
// strings: the stamp's describe suffix leaves the comparison, the tag's prefix leaves it, and a
// build no stamp named counts as older than any release.
func TestVersionIsComparedAsVersionsNotStrings(t *testing.T) {
	cases := []struct {
		current, latest string
		want            bool
	}{
		{"1.3.0", "v1.3.1", true},
		{"1.2.9", "v1.3.0", true},
		{"v1.3.0-3-gd5fbfe2d", "v1.3.0", false},
		{"v1.3.0", "v1.3.0", false},
		{"dev", "v1.0.0", true},
		{"", "v1.3.0", true},
		{"1.3.0", "garbage", false},
	}
	for _, tc := range cases {
		if got := versionIsNewer(tc.current, tc.latest); got != tc.want {
			t.Errorf("versionIsNewer(%q, %q) = %v, want %v", tc.current, tc.latest, got, tc.want)
		}
	}
}

// The platform artifact is picked by this machine's platform, and a release carrying no artifact
// for it answers an error the reader can be told.
func TestTheReleaseAssetIsPickedForThisPlatform(t *testing.T) {
	rel := &githubRelease{
		TagName: "v1.3.1",
		Assets: []releaseAsset{
			{Name: "pibot-linux-amd64.tar.gz", BrowserDownloadURL: "https://example.test/linux-amd64"},
			{Name: "pibot-linux-arm64.tar.gz", BrowserDownloadURL: "https://example.test/linux-arm64"},
			{Name: "pibot-windows-amd64.zip", BrowserDownloadURL: "https://example.test/win-amd64"},
		},
	}
	got, err := releaseAssetURL(rel, "linux", "amd64")
	if err != nil || got != "https://example.test/linux-amd64" {
		t.Fatalf("releaseAssetURL(linux, amd64) = %q, %v, want the linux-amd64 artifact", got, err)
	}
	if _, err := releaseAssetURL(rel, "darwin", "arm64"); err == nil {
		t.Fatal("a release with no artifact for the platform answered no error")
	}
}

// fakeUpdateSource is the seam the handler asks instead of GitHub: it answers the latest release,
// counts the installs it was asked for, and can fail either half.
type fakeUpdateSource struct {
	rel        *githubRelease
	checkErr   error
	installErr error
	installed  int
}

func (f *fakeUpdateSource) LatestRelease(ctx context.Context) (*githubRelease, error) {
	return f.rel, f.checkErr
}

func (f *fakeUpdateSource) InstallRelease(ctx context.Context, rel *githubRelease) error {
	f.installed++
	return f.installErr
}

func updateBot(t *testing.T, src *fakeUpdateSource) (*Bot, *restarterHarness) {
	t.Helper()
	h := &restarterHarness{}
	b := restartBot(t, h)
	b.updates = src
	return b, h
}

func withStampedVersion(t *testing.T, v string) {
	t.Helper()
	old := build.Version
	build.Version = v
	t.Cleanup(func() { build.Version = old })
}

// deliveredUpdateLines is what the update press said to the chat, as delivered.
func deliveredUpdateLines(t *testing.T, b *Bot) string {
	t.Helper()
	writes := chatWrites(b.tg.(*fakeTransport))
	if len(writes) == 0 {
		t.Fatal("the update press said nothing to the chat")
	}
	return strings.Join(writes, " | ")
}

// A service already on the latest release is told so, and nothing is downloaded or replaced.
func TestTheUpdateButtonReportsTheLatestWhenNothingIsFresher(t *testing.T) {
	src := &fakeUpdateSource{rel: &githubRelease{TagName: "v1.3.0"}}
	b, h := updateBot(t, src)
	withStampedVersion(t, "1.3.0")

	if err := b.handleUpdatePress(context.Background(), 42); err != nil {
		t.Fatalf("handleUpdatePress: %v", err)
	}
	if src.installed != 0 {
		t.Fatal("an install was asked over a service already on the latest release")
	}
	if h.requests != 0 {
		t.Fatal("a restart was asked over a service already on the latest release")
	}
	joined := deliveredUpdateLines(t, b)
	if !strings.Contains(joined, "latest release") || !strings.Contains(joined, "already on it or newer") {
		t.Fatalf("the chat was not told it is already on the latest release: %s", joined)
	}
}

// A fresher release is installed and the service is asked to come back up on it.
func TestTheUpdateButtonInstallsTheFresherReleaseAndRestarts(t *testing.T) {
	src := &fakeUpdateSource{rel: &githubRelease{TagName: "v1.3.1"}}
	b, h := updateBot(t, src)
	withStampedVersion(t, "1.3.0")

	if err := b.handleUpdatePress(context.Background(), 42); err != nil {
		t.Fatalf("handleUpdatePress: %v", err)
	}
	if src.installed != 1 {
		t.Fatalf("the fresher release was installed %d times, want once", src.installed)
	}
	if h.requests != 1 {
		t.Fatalf("the service was asked to come back up %d times, want once", h.requests)
	}
	joined := deliveredUpdateLines(t, b)
	if !strings.Contains(joined, "Installed the latest release") || !strings.Contains(joined, "coming back up on it") {
		t.Fatalf("the chat was not told the fresh release is installed and the service is on its way: %s", joined)
	}
}

// A check that fails is reported as the failure it is, and nothing is touched.
func TestTheUpdateButtonReportsAFailedCheck(t *testing.T) {
	src := &fakeUpdateSource{checkErr: errors.New("github is unreachable")}
	b, h := updateBot(t, src)
	withStampedVersion(t, "1.3.0")

	if err := b.handleUpdatePress(context.Background(), 42); err != nil {
		t.Fatalf("handleUpdatePress: %v", err)
	}
	if src.installed != 0 || h.requests != 0 {
		t.Fatalf("a failed check touched the service: installed=%d restarts=%d", src.installed, h.requests)
	}
	joined := deliveredUpdateLines(t, b)
	if !strings.Contains(joined, "github is unreachable") {
		t.Fatalf("the failure the check gave was not spoken to the chat: %s", joined)
	}
}

// An install that fails is reported as the failure it is, and the service is not asked to restart
// on a half-replaced artifact.
func TestTheUpdateButtonReportsAFailedInstall(t *testing.T) {
	src := &fakeUpdateSource{rel: &githubRelease{TagName: "v1.3.1"}, installErr: errors.New("the download broke")}
	b, h := updateBot(t, src)
	withStampedVersion(t, "1.3.0")

	if err := b.handleUpdatePress(context.Background(), 42); err != nil {
		t.Fatalf("handleUpdatePress: %v", err)
	}
	if src.installed != 1 {
		t.Fatal("the install was never asked over a fresher release")
	}
	if h.requests != 0 {
		t.Fatalf("a restart was asked over a failed install: %d requests", h.requests)
	}
	joined := deliveredUpdateLines(t, b)
	if !strings.Contains(joined, "the download broke") {
		t.Fatalf("the failure the install gave was not spoken to the chat: %s", joined)
	}
}
