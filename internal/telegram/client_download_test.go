// A download the transport answers with no path is a failure, not an empty success. Row 5.2 of
// files-travel-between-the-chat-and-the-project: getFile can answer ok with no file_path in the result, and a
// caller that reads that as success is handed a destination file that was never written and an agent told a
// path leads to something.
package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func getFileAnswers(t *testing.T, resultJSON string, downloads *int) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getFile") {
			w.Write([]byte(`{"ok":true,"result":` + resultJSON + `}`))
			return
		}
		*downloads++
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("the bytes that should never be asked for"))
	}))
	t.Cleanup(srv.Close)
	return NewWithBase("TESTTOKEN", srv.URL)
}

// TestAGetFileAnswerWithNoFilePathIsAnError: an ok answer whose result carries no file_path is refused with a
// reason, and no download is attempted after it.
func TestAGetFileAnswerWithNoFilePathIsAnError(t *testing.T) {
	downloads := 0
	c := getFileAnswers(t, `{"file_id":"DocNoPath"}`, &downloads)
	dest := filepath.Join(t.TempDir(), "downloaded.bin")

	err := c.DownloadFile(context.Background(), "DocNoPath", dest)
	if err == nil {
		t.Fatalf("DownloadFile answered nil for a getFile result with no file_path: the caller is told the file is there, and %s is nowhere to be found. The agent would be handed that path.", dest)
	}
	if !strings.Contains(err.Error(), "no file path") {
		t.Fatalf("DownloadFile answered %q, which does not say that the trouble is a missing file path", err.Error())
	}
	if downloads != 0 {
		t.Fatalf("the transport asked for bytes %d time(s) after it was told there is no path to ask for", downloads)
	}
	if _, statErr := os.Stat(dest); statErr == nil {
		t.Fatalf("a file was written at %s anyway", dest)
	}
}

// TestAGetFileAnswerOfAnotherShapeIsAnError: a result that is not an object at all carries no path either, and
// it is the same fact for the caller.
func TestAGetFileAnswerOfAnotherShapeIsAnError(t *testing.T) {
	downloads := 0
	c := getFileAnswers(t, `"yes"`, &downloads)
	dest := filepath.Join(t.TempDir(), "downloaded.bin")

	err := c.DownloadFile(context.Background(), "DocOddShape", dest)
	if err == nil {
		t.Fatalf("DownloadFile answered nil for a getFile result that is not an object: an empty success hands the caller a path to nothing")
	}
	if downloads != 0 {
		t.Fatalf("the transport asked for bytes %d time(s) after a result it cannot read", downloads)
	}
}
