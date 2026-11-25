// Package translate hands the bridge a translation of prose through a local translation model service -
// llama.cpp serving a Hy-MT3 GGUF behind its OpenAI-compatible endpoint (spec telegram-bridge, requirements
// "The reader's prose reaches the agent in English" and "Code, commands and tool names survive the round trip
// untouched"). Two facts shape it: the model carries no chat template, so the instruction is spelled out here in
// the publisher's own words; and a message is not one translatable thing - fenced code is placed back exactly as
// it arrived, and only the prose between the fences is asked for.
//
// A translator that is not there is an answer, not a stuck chat: every failure returns the original text with a
// named reason, and nothing retries (design decision 4 of the-readers-side-of-the-bridge-speaks-his-language -
// the reader's message is already waiting, and a second attempt only doubles the wait).
package translate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultTimeout bounds one translation call. Measured on this machine (llama.cpp b12588 CUDA build,
// Hy-MT3-1.8B Q4_K_M): 0.705 s for a 91-character question, 2.58 s for a 100-word paragraph. Twenty seconds is
// the point where a model that is not answering has stopped answering.
const DefaultTimeout = 20 * time.Second

// maxAnswerTokens is generous on purpose: cutting a translation short is a silent loss of the reader's words.
const maxAnswerTokens = 2048

// Config names the service and the reader's language. An empty Endpoint means "no translator here", which is the
// state a bridge with no translator section in pibot.json is in.
type Config struct {
	Endpoint       string
	ModelName      string
	ReaderLanguage string
	Timeout        time.Duration
}

// Result is either a translation or the original text plus the reason it stayed. Applied is the whole answer to
// "did the bridge change this text"; a caller that logs logs Reason instead of guessing.
type Result struct {
	Applied     bool
	OutBytes    int
	Reason      string
	Skipped     bool
	SourceBytes int
	Text        string
}

// JournalLine is the one line a failure is allowed to produce.
func (r Result) JournalLine(direction string) string {
	return fmt.Sprintf("pibot: translator %s not applied (%s); %d bytes travelled unchanged", direction, r.Reason, r.SourceBytes)
}

type Client struct {
	cfg  Config
	http *http.Client
}

func New(cfg Config) *Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

// Enabled is honest about what the client was given: no endpoint or no reader language means no translation.
func (c *Client) Enabled() bool {
	return c.cfg.Endpoint != "" && c.cfg.ReaderLanguage != ""
}

// instruction is the Hy-MT3 card's own default translation task, with the target language named in full.
func instruction(language, source string) string {
	return fmt.Sprintf("Translate the following text into %s. Note that you should only output the translated result without any additional explanation:\n\n%s", language, source)
}

type segment struct {
	code bool
	text string
}

// segments cuts a message into fenced blocks and the prose between them, keeping the bytes of both. A fence that
// opens without closing takes the rest of the message with it, which is what a reader who pasted half a block
// meant.
func segments(text string) []segment {
	var out []segment
	var pending []string
	var inCode bool
	flushProse := func() {
		if len(pending) == 0 {
			return
		}
		out = append(out, segment{code: false, text: strings.Join(pending, "\n")})
		pending = nil
	}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		isFence := strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
		if isFence && !inCode {
			flushProse()
			inCode = true
			pending = append(pending, line)
			continue
		}
		if inCode {
			pending = append(pending, line)
			if isFence {
				out = append(out, segment{code: true, text: strings.Join(pending, "\n")})
				pending = nil
				inCode = false
			}
			continue
		}
		pending = append(pending, line)
	}
	if inCode {
		out = append(out, segment{code: true, text: strings.Join(pending, "\n")})
	} else {
		flushProse()
	}
	return out
}

// ToEnglish is the direction the agent side uses.
func (c *Client) ToEnglish(ctx context.Context, text string) Result {
	return c.translate(ctx, text, "English")
}

// ToReaderLanguage is the direction the chat side uses.
func (c *Client) ToReaderLanguage(ctx context.Context, text string) Result {
	return c.translate(ctx, text, c.cfg.ReaderLanguage)
}

// skipReason names the text the translator is not for. The reader's word of 2026-11-25: the translator applies to
// prose and to questions - a slash command is the bridge's own speech, a lone word is not prose, and a message
// whose only content is a fenced block holds nothing a model could translate. Each of them would cost a round
// trip to the service for no gain.
func skipReason(text string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "no prose to translate"
	}
	if strings.HasPrefix(trimmed, "/") {
		return "a command is not prose"
	}
	proseRuns := 0
	words := 0
	for _, part := range segments(text) {
		if part.code || strings.TrimSpace(part.text) == "" {
			continue
		}
		proseRuns++
		words += len(strings.Fields(part.text))
	}
	if proseRuns == 0 {
		return "no prose to translate"
	}
	if words < 2 && !strings.HasSuffix(trimmed, "?") {
		return "a lone word is not prose"
	}
	return ""
}

func (c *Client) translate(ctx context.Context, text string, targetLanguage string) Result {
	sourceBytes := len([]byte(text))
	if !c.Enabled() {
		return Result{Reason: "not configured (no endpoint or no reader language)", Skipped: true, SourceBytes: sourceBytes, Text: text}
	}
	if reason := skipReason(text); reason != "" {
		return Result{Reason: reason, Skipped: true, SourceBytes: sourceBytes, Text: text}
	}
	var rebuilt []string
	translatedRuns := 0
	for _, part := range segments(text) {
		if part.code || strings.TrimSpace(part.text) == "" {
			rebuilt = append(rebuilt, part.text)
			continue
		}
		answer, err := c.complete(ctx, instruction(targetLanguage, part.text))
		if err != nil {
			return Result{Reason: err.Error(), SourceBytes: sourceBytes, Text: text}
		}
		if strings.TrimSpace(answer) == "" {
			return Result{Reason: "the model answered nothing", SourceBytes: sourceBytes, Text: text}
		}
		translatedRuns++
		rebuilt = append(rebuilt, answer)
	}
	joined := strings.Join(rebuilt, "\n")
	if translatedRuns == 0 {
		return Result{Reason: "no prose to translate", SourceBytes: sourceBytes, Text: text}
	}
	return Result{Applied: true, OutBytes: len([]byte(joined)), Reason: "translated", SourceBytes: sourceBytes, Text: joined}
}

// complete makes one call. The service is asked at temperature 0: a translation that varies between runs is a
// translation a reader cannot trust twice.
func (c *Client) complete(ctx context.Context, prompt string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"max_tokens":  maxAnswerTokens,
		"messages":    []map[string]string{{"content": prompt, "role": "user"}},
		"model":       c.cfg.ModelName,
		"temperature": 0,
	})
	if err != nil {
		return "", fmt.Errorf("building the request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.Endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("building the request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("the service did not answer: %v", err)
	}
	defer resp.Body.Close()
	read, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading the answer: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the service answered HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(read)))
	}
	var payload struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(read, &payload); err != nil {
		return "", fmt.Errorf("the answer is not the JSON this client speaks: %v", err)
	}
	if len(payload.Choices) == 0 {
		return "", nil
	}
	return strings.TrimSpace(payload.Choices[0].Message.Content), nil
}
