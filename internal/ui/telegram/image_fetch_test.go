package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestFetchImageDataRetrievesAnImageOverTheBrowsersOwnClient is row 1.1: the bridge
// fetches an image address with its own HTTP client, reaching an address a stub server
// stands for. The bytes and the content type come back so the pipeline can tell a
// vector source from a raster one, and the request carries a User-Agent so an address
// that refuses a bare fetcher answers the bridge.
func TestFetchImageDataRetrievesAnImageOverTheBrowsersOwnClient(t *testing.T) {
	want := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a} // PNG magic
	var sawUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawUA = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "image/png")
		w.Write(want)
	}))
	defer srv.Close()

	data, contentType, err := fetchImageData(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("fetchImageData: %v", err)
	}
	if string(data) != string(want) {
		t.Errorf("fetched bytes = %v, want %v", data, want)
	}
	if contentType != "image/png" {
		t.Errorf("content type = %q, want image/png", contentType)
	}
	if sawUA == "" {
		t.Errorf("the fetch went without a User-Agent, so a host refusing a bare fetcher would refuse this too")
	}
}
