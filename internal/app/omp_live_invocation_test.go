package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// TestTheRealOmpHarnessRaisesAndAnswersAReaderPrompt is the live counterpart of the mocked-harness
// tests in this tree. Nothing here stands in for omp: the centre raises the real binary this machine
// has on its search path, a reader's words are sent to it, and the answer the model writes comes back
// on the centre's output bus as the run's ending - the same report the bridge would render to Telegram.
//
// It runs only where the operator asked for a real raise and omp stands on the path, because a real run
// spends model tokens and needs the harness installed. Set PIBOT_REAL_HARNESS_TEST=1 to let it raise.
func TestTheRealOmpHarnessRaisesAndAnswersAReaderPrompt(t *testing.T) {
	if os.Getenv("PIBOT_REAL_HARNESS_TEST") != "1" {
		t.Skip("set PIBOT_REAL_HARNESS_TEST=1 to raise the real omp harness; a real run spends model tokens")
	}
	if _, err := exec.LookPath("omp"); err != nil {
		t.Skip("omp is not on the search path, so there is no real harness to raise")
	}

	dir := t.TempDir()
	centre := manager.NewManager("omp", nil, dir, 4)
	centre.SetLiveAgent(agentpi.NewLauncher("omp", nil))
	centre.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	centre.SetWorkSource(workReader{})

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	if err := centre.Init(ctx); err != nil {
		t.Fatalf("the centre refused to initialise: %v", err)
	}

	// The output bus is where the run's ending lands, so subscribing before the prompt is sent captures
	// the answer the same way the bridge's JoinRunStream does.
	events := make(chan contract.Event, 512)
	centre.OutputBus().Subscribe(events)
	defer centre.CloseAll(context.WithoutCancel(ctx))

	const chatID int64 = 999001
	if _, err := centre.GetOrCreate(ctx, chatID, dir); err != nil {
		t.Fatalf("the centre could not raise the omp session: %v", err)
	}

	const prompt = "Привет! Это проверка живого вызова omp. Ответь одним коротким предложением."
	if err := centre.SendPrompt(ctx, chatID, dir, prompt, nil, nil); err != nil {
		t.Fatalf("the reader's prompt was not sent: %v", err)
	}

	deadline := time.After(3 * time.Minute)
	var answer string
	sawRunStart := false
	for answer == "" {
		select {
		case ev := <-events:
			t.Logf("event kind=%s text=%.160q", ev.Kind, ev.Text)
			switch ev.Kind {
			case contract.RunStart:
				sawRunStart = true
			case contract.RunEnd:
				answer = ev.Text
			case contract.RunError:
				t.Fatalf("the run ended in error rather than an answer: %s", ev.Text)
			}
		case <-deadline:
			t.Fatalf("the run never reached an ending within the bound (sawRunStart=%v)", sawRunStart)
		case <-ctx.Done():
			t.Fatalf("the context ended before the run did: %v", ctx.Err())
		}
	}
	if strings.TrimSpace(answer) == "" {
		t.Fatal("the run reached an ending but carried no answer text")
	}
	t.Logf("the real omp harness answered: %q", answer)
}
