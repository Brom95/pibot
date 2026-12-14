// A download the transport answers with no path is a failure, not an empty success. Row 5.2 of
// files-travel-between-the-chat-and-the-project: getFile can answer ok with no file_path in the result, and a
// caller that reads that as success is handed a destination file that was never written and an agent told a
// path leads to something.
package telegram

import (
	"bytes"
	"context"
	"fmt"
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

// fileReadLimitForTest sits above the read limit the transport is meant to enforce: Telegram's own download
// budget (FileDownloadMaxBytes, 20 MiB) plus a margin of a few MiB. The margin the transport states is its own
// business; a body this long is past budget+margin for any margin under a MiB of slack, which is what the
// requirement asks for. Row 5.3 of files-travel-between-the-chat-and-the-project.
const fileReadLimitForTest = FileDownloadMaxBytes + 4*1024*1024 + 1024

// TestABodyOverTheReadLimitIsRefusedNotWritten: the bridge used to read the first 50 MiB of any body and write
// them as the document. Row 5.3 of files-travel-between-the-chat-and-the-project: the read limit is Telegram's
// own download budget (FileDownloadMaxBytes) with a stated margin, and a body past that limit is refused with its
// size named instead of stored short.
func TestABodyOverTheReadLimitIsRefusedNotWritten(t *testing.T) {
	body := make([]byte, fileReadLimitForTest)
	for i := range body {
		body[i] = 'x'
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getFile") {
			w.Write([]byte("{\"ok\":true,\"result\":{\"file_id\":\"DocBig\",\"file_path\":\"big.bin\"}}"))
			return
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(body)))
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "downloaded.bin")
	err := NewWithBase("TESTTOKEN", srv.URL).DownloadFile(context.Background(), "DocBig", dest)
	if err == nil {
		t.Fatalf("DownloadFile answered nil for a body of %d bytes: the first bytes of it were written as though they were the whole document", len(body))
	}
	if !strings.Contains(err.Error(), "longer than the read limit") {
		t.Fatalf("DownloadFile answered %q, which does not say that the body ran past the read limit", err.Error())
	}
	assertNothingWrittenAt(t, dest)
}

// TestABodyShorterThanTheServerAnnouncedIsRefusedNotWritten: a read that stops in the middle is the same danger
// wearing different clothes. The status is 200, the bytes are a whole answer as far as the transport read them,
// and the file written from them is a document with its end missing.
func TestABodyShorterThanTheServerAnnouncedIsRefusedNotWritten(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getFile") {
			w.Write([]byte("{\"ok\":true,\"result\":{\"file_id\":\"DocShort\",\"file_path\":\"short.bin\"}}"))
			return
		}
		w.Header().Set("Content-Length", "5000")
		w.WriteHeader(http.StatusOK)
		w.Write(bytes.Repeat([]byte("y"), 100)) // 4900 of the announced bytes never arrive
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "downloaded.bin")
	err := NewWithBase("TESTTOKEN", srv.URL).DownloadFile(context.Background(), "DocShort", dest)
	if err == nil {
		t.Fatalf("DownloadFile answered nil for 100 bytes of a body the server announced at 5000: the agent would be handed a file whose end is missing")
	}
	// The transport does not invent its own words for a read that stopped in the middle: the HTTP layer reports
	// the body that ended before it was promised, and the transport says which file it lost the rest of.
	if !strings.Contains(err.Error(), "EOF") || !strings.Contains(err.Error(), "DocShort") {
		t.Fatalf("DownloadFile answered %q, which does not say which file lost its end", err.Error())
	}
	assertNothingWrittenAt(t, dest)
}

// TestARefusedReadIsAnsweredBeforeItsBodyIsRead: a status that refuses the file is answered before the body is
// read, so a refusal is not mistaken for a short file and the body of a refusal is never stored.
func TestARefusedReadIsAnsweredBeforeItsBodyIsRead(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getFile") {
			w.Write([]byte("{\"ok\":true,\"result\":{\"file_id\":\"DocGone\",\"file_path\":\"gone.bin\"}}"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("the server says the file is gone"))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "downloaded.bin")
	err := NewWithBase("TESTTOKEN", srv.URL).DownloadFile(context.Background(), "DocGone", dest)
	if err == nil {
		t.Fatalf("DownloadFile answered nil for a read the server refused with 404")
	}
	if !strings.Contains(err.Error(), "status 404") {
		t.Fatalf("DownloadFile answered %q: the status the transport was refused with has to reach the caller", err.Error())
	}
	if strings.Contains(err.Error(), "the file is gone") {
		t.Fatalf("DownloadFile answered %q: the body of the refusal was read, and a refusal body is not the file", err.Error())
	}
	assertNothingWrittenAt(t, dest)
}

// TestADownloadTravelsToTheFileEndpoint: the real Bot API serves a file at /file/bot<token>/<file_path> - the
// /file/ segment is part of the door. A download that skips it asks the API for a method that does not exist and
// is answered 404, which is how every photo and document went lost on 2026-12-14 while getFile itself answered
// ok and named a file_path. The mock serves only the file endpoint, as the real API does.
func TestADownloadTravelsToTheFileEndpoint(t *testing.T) {
	var askedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getFile") {
			w.Write([]byte("{\"ok\":true,\"result\":{\"file_id\":\"DocUrl\",\"file_path\":\"photos/file_0.jpg\"}}"))
			return
		}
		askedPath = r.URL.Path
		if !strings.HasPrefix(askedPath, "/file/botTESTTOKEN/") {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("Not Found"))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("the file bytes"))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "downloaded.jpg")
	err := NewWithBase("TESTTOKEN", srv.URL).DownloadFile(context.Background(), "DocUrl", dest)
	if err != nil {
		t.Fatalf("DownloadFile answered %q: the download must travel to /file/bot<token>/<file_path>, the door the real Bot API serves the file at; it asked %q", err, askedPath)
	}
	if askedPath != "/file/botTESTTOKEN/photos/file_0.jpg" {
		t.Fatalf("the download asked %q, which is not the file endpoint /file/botTESTTOKEN/photos/file_0.jpg", askedPath)
	}
	data, readErr := os.ReadFile(dest)
	if readErr != nil || string(data) != "the file bytes" {
		t.Fatalf("the file at %s was not written from the body the file endpoint served: %v", dest, readErr)
	}
}

// assertNothingWrittenAt refuses a file at path: a download that was refused leaves nothing behind, which is what
// keeps the bridge from offering a half file to the agent.
func assertNothingWrittenAt(t *testing.T, path string) {
	t.Helper()
	if info, statErr := os.Stat(path); statErr == nil {
		t.Fatalf("a file of %d bytes was written at %s although the read was refused", info.Size(), path)
	}
}
