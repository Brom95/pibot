package tune

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// EngineWindow is the window the engine reports for itself, read from both endpoints the engine
// answers on: /health carries max_context, and /v1/models carries meta.n_ctx. Two numbers are read
// because they can disagree, and a disagreement between them is a finding a reader has to see.
type EngineWindow struct {
	HealthMaxContext int
	ModelsNCtx       int
	EngineModel      string
	HealthFrom       string
	ModelsFrom       string
}

// ReadEngineWindow asks the engine what window it serves. baseURL is the provider base URL the model
// configuration carries, for example http://127.0.0.1:8080/v1: /models hangs off it, and /health hangs
// off the origin because it sits outside the version prefix. A failed request or a body without the
// number it should carry is a refusal that names the endpoint and the field.
func ReadEngineWindow(baseURL string, client *http.Client) (EngineWindow, error) {
	out := EngineWindow{}
	if baseURL == "" {
		return out, fmt.Errorf("the model configuration carries no provider base URL to ask")
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return out, fmt.Errorf("the provider base URL %q cannot be read as a URL: %w", baseURL, err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return out, fmt.Errorf("the provider base URL %q carries no scheme and host to ask", baseURL)
	}
	out.HealthFrom = parsed.Scheme + "://" + parsed.Host + "/health"
	out.ModelsFrom = strings.TrimSuffix(baseURL, "/") + "/models"

	healthBody, err := fetch(client, out.HealthFrom)
	if err != nil {
		return out, fmt.Errorf("cannot read %s: %w", out.HealthFrom, err)
	}
	var health struct {
		MaxContext int    `json:"max_context"`
		Model      string `json:"model"`
		Status     string `json:"status"`
	}
	if err := json.Unmarshal(healthBody, &health); err != nil {
		return out, fmt.Errorf("cannot parse the %s response: %w", out.HealthFrom, err)
	}
	if health.MaxContext <= 0 {
		return out, fmt.Errorf("the %s response carries no max_context (status %q)", out.HealthFrom, health.Status)
	}
	out.HealthMaxContext = health.MaxContext
	out.EngineModel = health.Model

	modelsBody, err := fetch(client, out.ModelsFrom)
	if err != nil {
		return out, fmt.Errorf("cannot read %s: %w", out.ModelsFrom, err)
	}
	var models struct {
		Data []struct {
			ID   string `json:"id"`
			Meta struct {
				NCtx int `json:"n_ctx"`
			} `json:"meta"`
		} `json:"data"`
	}
	if err := json.Unmarshal(modelsBody, &models); err != nil {
		return out, fmt.Errorf("cannot parse the %s response: %w", out.ModelsFrom, err)
	}
	if len(models.Data) == 0 {
		return out, fmt.Errorf("the %s response names no model, so it names no window", out.ModelsFrom)
	}
	if models.Data[0].Meta.NCtx <= 0 {
		return out, fmt.Errorf("the %s response carries no meta.n_ctx for %s", out.ModelsFrom, models.Data[0].ID)
	}
	out.ModelsNCtx = models.Data[0].Meta.NCtx
	if out.EngineModel == "" {
		out.EngineModel = models.Data[0].ID
	}
	return out, nil
}

func fetch(client *http.Client, endpoint string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %s: %s", endpoint, resp.Status, firstLine(string(body)))
	}
	return body, nil
}

func firstLine(text string) string {
	trimmed := strings.TrimSpace(text)
	if idx := strings.IndexByte(trimmed, 10); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	if len(trimmed) > 160 {
		trimmed = trimmed[:160] + "... (cut at 160 characters)"
	}
	return trimmed
}

// WindowFinding states the difference between the window the model configuration names and the window
// the engine reports. It names the configured number, both engine numbers and the size of the gap. An
// exact match produces no finding, and two engine numbers that disagree with each other are named as
// one disagreement rather than averaged into a number nobody measured.
func WindowFinding(configured int, engine EngineWindow) string {
	if engine.HealthMaxContext != engine.ModelsNCtx {
		return fmt.Sprintf("the two engine endpoints disagree: %s reports max_context %d and %s reports meta.n_ctx %d, while the model configuration names %d", engine.HealthFrom, engine.HealthMaxContext, engine.ModelsFrom, engine.ModelsNCtx, configured)
	}
	if configured == engine.HealthMaxContext {
		return ""
	}
	gap := engine.HealthMaxContext - configured
	if gap < 0 {
		gap = -gap
	}
	return fmt.Sprintf("the model configuration names %d tokens and the engine reports %d in %s and %d in %s, a difference of %d tokens", configured, engine.HealthMaxContext, engine.HealthFrom, engine.ModelsNCtx, engine.ModelsFrom, gap)
}
