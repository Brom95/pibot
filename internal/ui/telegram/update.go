package telegram

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/brom/pibot/internal/build"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// update.go is the update button: a press checks GitHub for the latest release of this repository
// and, when that release is fresher than the version this build carries, installs it and brings the
// service back up on it. The reboot door is the one that builds nothing - the release binary is what
// the reader asked for, and a rebuild would overwrite it with the checkout's build.
//
// The replace of the artifact is not the bridge's either, the way the restart is not: the bridge
// prepares the fresh binary beside the artifact, but the door it was handed performs the replace,
// because a bridge that renamed its own artifact would be a bridge able to escape its own service
// unit. The composition root builds that door in internal/app, next to the restart.

// updateRepo is the repository whose releases this button checks.
const updateRepo = "Brom95/pibot"

// githubRelease is the shape of GitHub's latest release, of the parts this button reads.
type githubRelease struct {
	TagName string         `json:"tag_name"`
	Assets  []releaseAsset `json:"assets"`
}

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// updateSource is the seam the handler asks: the latest release, and the install of it. The running
// program asks GitHub through it; the tests answer it themselves.
type updateSource interface {
	LatestRelease(ctx context.Context) (*githubRelease, error)
	InstallRelease(ctx context.Context, rel *githubRelease) error
}

// ArtifactReplacer is the door the composition root hands the bridge to put a fresh release binary in
// place of the artifact a running service executes from. It is handed, not built: the bridge prepares
// the fresh binary beside the artifact, and the door moves it into place - the one step that would let
// a bridge escape its own service unit, and the one the bridge therefore does not do itself.
type ArtifactReplacer interface {
	ReplaceArtifact(fresh, artifact string) error
}

// githubUpdateSource is the real source: GitHub's releases API answers the latest release, and an
// install downloads the platform artifact and prepares its binary - the replace itself is the door it
// was handed.
type githubUpdateSource struct {
	replacer ArtifactReplacer
}

func (s githubUpdateSource) LatestRelease(ctx context.Context) (*githubRelease, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+updateRepo+"/releases/latest", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "pibot-update-check")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, err
	}
	if rel.TagName == "" {
		return nil, errors.New("GitHub's latest release carries no tag")
	}
	return &rel, nil
}

func (s githubUpdateSource) InstallRelease(ctx context.Context, rel *githubRelease) error {
	url, err := releaseAssetURL(rel, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("the artifact download answered %s", resp.Status)
	}
	archivePath, err := writeToTemp(resp.Body)
	if err != nil {
		return err
	}
	defer os.Remove(archivePath)
	return s.putInPlace(archivePath)
}

// putInPlace takes the binary this machine runs out of the release archive and puts it where the
// service runs from. The running process keeps its old file while the directory entry moves to the
// new one, so the replace lands under a process that is still answering - but the move is the door's,
// not the bridge's.
func (s githubUpdateSource) putInPlace(archivePath string) error {
	artifact, err := os.Executable()
	if err != nil {
		return err
	}
	if artifact == "" || !filepath.IsAbs(artifact) {
		return fmt.Errorf("the artifact this service runs from is not named (%q)", artifact)
	}
	fresh, err := extractBinary(archivePath, filepath.Dir(artifact))
	if err != nil {
		return err
	}
	if s.replacer == nil {
		os.Remove(fresh)
		return errors.New("this bridge holds no door a fresh release can be put in place through")
	}
	if err := s.replacer.ReplaceArtifact(fresh, artifact); err != nil {
		os.Remove(fresh)
		return err
	}
	return nil
}

// extractBinary takes the binary this machine runs out of the release archive and writes it to a fresh
// file beside the artifact, so the replace lands on the same filesystem and moves in one step.
func extractBinary(archivePath, dir string) (string, error) {
	file, err := os.Open(archivePath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return "", err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	want := fmt.Sprintf("pibot-%s-%s", runtime.GOOS, runtime.GOARCH)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		if filepath.Base(hdr.Name) != want {
			continue
		}
		out, err := os.CreateTemp(dir, "pibot-fresh-*")
		if err != nil {
			return "", err
		}
		if _, err := io.Copy(out, tr); err != nil {
			out.Close()
			os.Remove(out.Name())
			return "", err
		}
		if err := out.Close(); err != nil {
			os.Remove(out.Name())
			return "", err
		}
		if err := os.Chmod(out.Name(), 0o755); err != nil {
			os.Remove(out.Name())
			return "", err
		}
		return out.Name(), nil
	}
	return "", fmt.Errorf("the release artifact carries no %s binary", want)
}

// writeToTemp puts the download on disk and names it; the caller removes it when done.
func writeToTemp(body io.Reader) (string, error) {
	tmp, err := os.CreateTemp("", "pibot-release-*.tar.gz")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(tmp, body); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return "", err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}

// releaseAssetURL picks the artifact this machine's platform runs, by the name the release workflow
// gives it. A release carrying no such artifact answers the error the reader is told.
func releaseAssetURL(rel *githubRelease, goos, goarch string) (string, error) {
	want := fmt.Sprintf("pibot-%s-%s.tar.gz", goos, goarch)
	for _, a := range rel.Assets {
		if a.Name == want {
			return a.BrowserDownloadURL, nil
		}
	}
	return "", fmt.Errorf("the latest release (%s) carries no artifact for %s/%s", rel.TagName, goos, goarch)
}

// releaseVersion reduces a version to the three numbers that compare: a leading v, a describe
// suffix and a dirty marker leave it, and a version that is not three numbers is not a version.
func releaseVersion(v string) ([3]int, bool) {
	v = strings.TrimPrefix(v, "v")
	if i := strings.Index(v, "-"); i >= 0 {
		v = v[:i]
	}
	var out [3]int
	parts := strings.Split(v, ".")
	if len(parts) < 1 {
		return out, false
	}
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// versionIsNewer reports whether latest is fresher than current. A latest no version parses from is
// not fresher than anything; a current no version parses from - a build no stamp named - is older
// than any release.
func versionIsNewer(current, latest string) bool {
	lv, lok := releaseVersion(latest)
	if !lok {
		return false
	}
	cv, cok := releaseVersion(current)
	if !cok {
		return true
	}
	return lv[0] > cv[0] ||
		(lv[0] == cv[0] && (lv[1] > cv[1] || (lv[1] == cv[1] && lv[2] > cv[2])))
}

// updateRestartCause is what the centre is told when the update asks for the service back.
const updateRestartCause = contract.StopCause("the reader asked for the service to come back up on the fresh release from GitHub")

// handleUpdatePress is the button's flow: check, compare, install when fresher, restart on it. Every
// outcome is spoken to the chat; nothing is touched on a failure that stopped the check or the install.
func (b *Bot) handleUpdatePress(ctx context.Context, chatID int64) error {
	rel, err := b.updateSource().LatestRelease(ctx)
	if err != nil {
		log.Printf("pibot: chat %d asked for an update, but the check failed: %v", chatID, err)
		return b.Send(ctx, chatID, Failure(UpdateCheckFailed, err.Error()))
	}
	if !versionIsNewer(build.Version, rel.TagName) {
		return b.Send(ctx, chatID, fmt.Sprintf(Sentence(UpdateAlreadyLatest), rel.TagName))
	}
	if err := b.updateSource().InstallRelease(ctx, rel); err != nil {
		log.Printf("pibot: chat %d asked for an update, but the install failed: %v", chatID, err)
		return b.Send(ctx, chatID, Failure(UpdateInstallFailed, err.Error()))
	}
	// The artifact is in place. The reboot door builds nothing, so the service comes back up on the
	// release binary itself.
	drain := b.drainState()
	if drain == nil {
		return b.Send(ctx, chatID, fmt.Sprintf(Sentence(UpdateInstalledNoDoor), rel.TagName))
	}
	outcome, err := drain.RequestReboot(ctx, contract.ConversationIDFromInt64(chatID), updateRestartCause)
	switch outcome {
	case manager.RestartIssued, manager.RestartAlreadyPending, manager.RestartDuringShutdown:
		// The service is on its way back up on the artifact now in place.
		return b.Send(ctx, chatID, fmt.Sprintf(Sentence(UpdateInstalled), rel.TagName))
	case manager.RestartRefused:
		if errors.Is(err, manager.ErrNoRestartDoor) {
			return b.Send(ctx, chatID, fmt.Sprintf(Sentence(UpdateInstalledNoDoor), rel.TagName))
		}
		log.Printf("pibot: chat %d asked for an update; the restart after the install was refused: %v", chatID, err)
		return b.Send(ctx, chatID, Failure(RestartFailed, err.Error()))
	default:
		log.Printf("pibot: chat %d asked for an update; the install is in place, the restart is unreportable: %v", chatID, err)
		return b.Send(ctx, chatID, Sentence(RestartUnreportable))
	}
}

// updateSource hands the bridge the source it asks for: the one wired in, or GitHub - with the door
// the bridge was handed for the replace - when no test seam was set.
func (b *Bot) updateSource() updateSource {
	if b.updates != nil {
		return b.updates
	}
	return githubUpdateSource{replacer: b.replacer}
}
