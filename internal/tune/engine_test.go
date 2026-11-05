package tune

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Row 3.1, the engine half. Both response bodies below were recorded from this machine at 13:14:49 UTC
// and are used as fixtures: GET /health answers max_context, GET /v1/models answers meta.n_ctx.

const healthFixture = `{"status": "ok", "max_context": 262144, "model": "qwen3.8-flash-next-iq3_xxs", "images": true, "api_key": false, "image_generation": false, "loaded": true, "service": "strata"}`
const modelsListFixture = `{"object": "list", "data": [{"id": "qwen3.8-flash-next-iq3_xxs", "object": "model", "status": {"value": "loaded"}, "meta": {"n_ctx": 262144}, "architecture": {"input_modalities": ["text","image"], "output_modalities": ["text"]}}]}`

func engineServer(t *testing.T, health, models string, healthStatus int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			w.WriteHeader(healthStatus)
			_, _ = w.Write([]byte(health))
		case "/v1/models":
			_, _ = w.Write([]byte(models))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func TestEngineWindowReadsBothEndpoints(t *testing.T) {
	server := engineServer(t, healthFixture, modelsListFixture, http.StatusOK)
	defer server.Close()
	got, err := ReadEngineWindow(server.URL+"/v1", server.Client())
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	if got.HealthMaxContext != 262144 {
		t.Errorf("/health max_context: got %d", got.HealthMaxContext)
	}
	if got.ModelsNCtx != 262144 {
		t.Errorf("/v1/models meta.n_ctx: got %d", got.ModelsNCtx)
	}
	if got.EngineModel != "qwen3.8-flash-next-iq3_xxs" {
		t.Errorf("the engine model name: got %q", got.EngineModel)
	}
	if !strings.Contains(got.HealthFrom, "/health") || !strings.Contains(got.ModelsFrom, "/v1/models") {
		t.Errorf("the endpoints are not named: %q / %q", got.HealthFrom, got.ModelsFrom)
	}
}

func TestWindowFindingNamesBothEngineNumbersTheConfiguredNumberAndTheDifference(t *testing.T) {
	server := engineServer(t, healthFixture, modelsListFixture, http.StatusOK)
	defer server.Close()
	engine, err := ReadEngineWindow(server.URL+"/v1", server.Client())
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	finding := WindowFinding(250000, engine)
	if finding == "" {
		t.Fatal("a 12144-token gap was reported as no finding")
	}
	for _, want := range []string{"250000", "262144", "12144"} {
		if !strings.Contains(finding, want) {
			t.Errorf("the finding does not carry %q: %s", want, finding)
		}
	}
}

func TestWindowFindingNamesTwoEngineNumbersThatDisagreeWithEachOther(t *testing.T) {
	server := engineServer(t, healthFixture, `{"object":"list","data":[{"id":"m","meta":{"n_ctx":200000}}]}`, http.StatusOK)
	defer server.Close()
	engine, err := ReadEngineWindow(server.URL+"/v1", server.Client())
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	finding := WindowFinding(200000, engine)
	if !strings.Contains(finding, "262144") || !strings.Contains(finding, "200000") {
		t.Errorf("the two engine numbers are not both named: %s", finding)
	}
	if !strings.Contains(finding, "disagree") {
		t.Errorf("the finding does not name the two-endpoint disagreement: %s", finding)
	}
}

func TestWindowFindingEmptyWhenTheConfiguredWindowMatchesTheEngine(t *testing.T) {
	server := engineServer(t, healthFixture, modelsListFixture, http.StatusOK)
	defer server.Close()
	engine, err := ReadEngineWindow(server.URL+"/v1", server.Client())
	if err != nil {
		t.Fatalf("read refused: %v", err)
	}
	if finding := WindowFinding(262144, engine); finding != "" {
		t.Errorf("an exact match produced a finding: %s", finding)
	}
}

func TestEngineWindowRefusesNamedEndpointAndShape(t *testing.T) {
	server := engineServer(t, `{"error":"not here"}`, modelsListFixture, http.StatusNotFound)
	defer server.Close()
	_, err := ReadEngineWindow(server.URL+"/v1", server.Client())
	if err == nil {
		t.Fatal("a 404 on /health was accepted")
	}
	if !strings.Contains(err.Error(), "/health") {
		t.Errorf("the refusal does not name the endpoint: %v", err)
	}
}

func TestEngineWindowRefusesAMissingNumber(t *testing.T) {
	server := engineServer(t, `{"status":"ok"}`, modelsListFixture, http.StatusOK)
	defer server.Close()
	_, err := ReadEngineWindow(server.URL+"/v1", server.Client())
	if err == nil {
		t.Fatal("a /health body with no max_context was accepted")
	}
	if !strings.Contains(err.Error(), "max_context") {
		t.Errorf("the refusal does not name the missing field: %v", err)
	}
}
