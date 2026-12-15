package telegram

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// imageFetchTimeout bounds one image fetch; an address that does not answer in time
// is a failure the delivery pipeline falls back on, not a hang.
const imageFetchTimeout = 30 * time.Second

// imageFetchUserAgent shapes the request the way a browser fetches, so an address
// that refuses a bare client's fetcher answers the bridge. Telegram's own fetcher is
// refused by some hosts (measured 2026-12-15: arXiv answered "failed to get HTTP URL
// content"); the bridge's client is not, which is why the bridge fetches the image
// itself instead of handing the address to Telegram.
const imageFetchUserAgent = "Mozilla/5.0 (compatible; pibot/1.0)"

// fetchImageData retrieves the bytes of an image at an HTTP address using the
// bridge's own HTTP client. It returns the bytes and the content type the server
// reported, so the delivery pipeline can tell a vector source (image/svg+xml) from a
// raster one and convert accordingly. Row 1.1 of the-bridge-inserts-article-images-itself.
func fetchImageData(ctx context.Context, address string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", imageFetchUserAgent)
	client := &http.Client{Timeout: imageFetchTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("image fetch %s answered %d", address, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 20*1024*1024))
	if err != nil {
		return nil, "", err
	}
	return data, resp.Header.Get("Content-Type"), nil
}
