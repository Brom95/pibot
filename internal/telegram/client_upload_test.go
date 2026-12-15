package telegram

// A document upload carries the chat as a number, not as an empty field. The multipart writer turns every
// non-file body field into text through toStringMapValue, and a chat id arrives as an int64: a type the
// writer did not know, so the field left empty and Telegram answered the send with "chat not found" -
// the reader's own report from /files. The upload must post the chat's own digits under chat_id.

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestAFileUploadPostsTheChatAsItsOwnNumber(t *testing.T) {
	var gotChatID string
	var gotFileData []byte
	var gotFileHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			t.Errorf("the upload did not arrive as a multipart form: %v", err)
			w.Write([]byte("{\"ok\":false,\"error_code\":400,\"description\":\"not multipart\"}"))
			return
		}
		gotChatID = r.FormValue("chat_id")
		file, header, err := r.FormFile("document")
		if err != nil {
			t.Errorf("the upload carries no document part: %v", err)
			w.Write([]byte("{\"ok\":false,\"error_code\":400,\"description\":\"no document\"}"))
			return
		}
		gotFileHeader = header.Filename
		gotFileData, _ = io.ReadAll(file)
		file.Close()
		w.Write([]byte("{\"ok\":true,\"result\":{\"message_id\":42}}"))
	}))
	defer srv.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	body := []byte("the file the reader asked for")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}

	c := NewWithBase("TESTTOKEN", srv.URL)
	if err := c.SendDocumentFromPath(context.Background(), 42, path, "note.txt", "text/plain", ""); err != nil {
		t.Fatalf("SendDocumentFromPath: %v", err)
	}

	if gotChatID != "42" {
		t.Fatalf("the upload posted chat_id=%q, want \"42\": the chat left empty is the chat Telegram cannot find", gotChatID)
	}
	if gotFileHeader != "note.txt" {
		t.Fatalf("the document part carries the name %q, want \"note.txt\"", gotFileHeader)
	}
	if string(gotFileData) != string(body) {
		t.Fatalf("the document part carries %q, want %q", gotFileData, body)
	}
}

// The photo upload answers the file_id the upload produced, with the message_id
// of the message that carried it, so the file_id can ride in a photo block's
// media (row 1.3) and the message can be taken down again (row 1.4).
func TestThePhotoUploadAnswersTheFileIDItProduced(t *testing.T) {
	var gotChatID string
	var gotDisable string
	var gotFileData []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			t.Errorf("the upload did not arrive as a multipart form: %v", err)
			return
		}
		gotChatID = r.FormValue("chat_id")
		gotDisable = r.FormValue("disable_notification")
		file, _, err := r.FormFile("photo")
		if err != nil {
			t.Errorf("the upload carries no photo part: %v", err)
			return
		}
		gotFileData, _ = io.ReadAll(file)
		file.Close()
		w.Write([]byte(`{"ok":true,"result":{"message_id":42,"photo":[{"file_id":"AgADAQAAZx"}]}}`))
	}))
	defer srv.Close()

	c := NewWithBase("TESTTOKEN", srv.URL)
	body := []byte("raster bytes for the upload")
	fileID, messageID, err := c.UploadPhoto(context.Background(), 42, body, "image.png", "image/png", "", true)
	if err != nil {
		t.Fatalf("UploadPhoto: %v", err)
	}
	if fileID != "AgADAQAAZx" {
		t.Fatalf("the upload answered file_id=%q, want %q", fileID, "AgADAQAAZx")
	}
	if messageID != 42 {
		t.Fatalf("the upload answered message_id=%d, want 42", messageID)
	}
	if gotChatID != "42" {
		t.Fatalf("the upload posted chat_id=%q, want %q", gotChatID, "42")
	}
	if gotDisable != "true" {
		t.Fatalf("the upload posted disable_notification=%q, want %q", gotDisable, "true")
	}
	if string(gotFileData) != string(body) {
		t.Fatalf("the photo part carries %q, want %q", gotFileData, body)
	}
}
