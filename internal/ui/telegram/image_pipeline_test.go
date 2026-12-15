package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestThePhotoBlockRidesTheFileIDTheBridgeUploaded says the whole point of row 1.3:
// the photo block leaves the pipeline carrying a file_id the bridge uploaded itself,
// the caption kept, the raster uploaded and the upload message taken down again.
func TestThePhotoBlockRidesTheFileIDTheBridgeUploaded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write([]byte("rasterbytes"))
	}))
	defer srv.Close()

	tg := &fakeTransport{}
	blocks := []map[string]any{
		{"type": "photo", "photo": map[string]any{"type": "photo", "media": srv.URL}, "caption": "a caption"},
	}
	out := uploadPhotoBlocks(context.Background(), tg, 42, blocks)
	if len(out) != 1 {
		t.Fatalf("kept blocks = %d, want the one photo block", len(out))
	}
	photo, _ := out[0]["photo"].(map[string]any)
	if media, _ := photo["media"].(string); media != "stub-file-id" {
		t.Fatalf("media = %q, want the file_id the upload answered", media)
	}
	if caption, _ := out[0]["caption"].(string); caption != "a caption" {
		t.Fatalf("caption = %q, want it kept", caption)
	}

	tg.mu.Lock()
	defer tg.mu.Unlock()
	var sawUpload, sawDelete bool
	for _, c := range tg.calls {
		if c == "uploadPhoto" {
			sawUpload = true
		}
		if c == "deleteMessage" {
			sawDelete = true
		}
	}
	if !sawUpload {
		t.Fatal("the raster was not uploaded")
	}
	if !sawDelete {
		t.Fatal("the upload message was not taken down")
	}
}

// TestAPhotoWhoseImageCannotBeFetchedIsDropped says row 1.5: a photo whose image
// cannot be fetched is dropped, and the rest of the message still lands.
func TestAPhotoWhoseImageCannotBeFetchedIsDropped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no", http.StatusInternalServerError)
	}))
	defer srv.Close()

	tg := &fakeTransport{}
	blocks := []map[string]any{
		{"type": "text", "text": "hello"},
		{"type": "photo", "photo": map[string]any{"type": "photo", "media": srv.URL}},
	}
	out := uploadPhotoBlocks(context.Background(), tg, 42, blocks)
	if len(out) != 1 {
		t.Fatalf("kept blocks = %d, want only the text block", len(out))
	}
	if kind, _ := out[0]["type"].(string); kind != "text" {
		t.Fatalf("kept kind = %q, want the text block the photo gave way to", kind)
	}
}
