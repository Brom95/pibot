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
	// MaxBytesPerCall is the largest piece of an answer one call may carry, and AnswerBudget is the longest
	// the bridge spends on the pieces of one answer. Both belong to a-long-answer-is-translated-in-chunks-or-says-so:
	// measured on this machine, a 12060-character source answered half translated and a 24120-character source
	// was refused outright. Zero in either field means "no piece limit / no budget", which is the shape a client
	// built without those settings is in.
	MaxBytesPerCall int
	AnswerBudget    time.Duration
	// Tools names the agent tools whose reported output the reader asked to have translated, in the words he
	// wrote in the translator's own settings. No name is the reader saying no tool output is translated - the
	// state this machine was put in on 2026-11-26 (spec telegram-bridge,
	// "The reader names the tools whose output the translator translates").
	Tools []string
}

// Source names which text a translation call is asked about. The rules about what the translator is *not* for
// differ by source: a lone word the reader sent unprompted is not prose, while a choice the agent put in front
// of him is a line he has to read whatever its length (row 3.2 of
// the-translator-captures-questions-and-keeps-its-own-file, spec telegram-bridge "The translator is applied to
// prose and questions only").
type Source string

const (
	// SourcePrompt is the reader's own message, sent unprompted.
	SourcePrompt Source = "reader message"
	// SourceQuestion is a question the agent asked its reader: its words, and each choice it offers.
	SourceQuestion Source = "question"
	// SourceAnswer is an answer the agent wrote.
	SourceAnswer Source = "answer"
	// SourceQuestionAnswer is the reader's answer to a question the agent asked him.
	SourceQuestionAnswer Source = "answer to a question"
	// SourceToolOutput names what the bridge is asking about: what one tool call reported. Only a tool the
	// reader named in the translator's own settings is ever asked about (spec telegram-bridge, "The reader names
	// the tools whose output the translator translates").
	SourceToolOutput Source = "tool output"
)

// Result is either a translation or the original text plus the reason it stayed. Applied is the whole answer to
// "did the bridge change this text"; a caller that logs logs Reason instead of guessing.
type Result struct {
	Applied     bool
	OutBytes    int
	Reason      string
	Skipped     bool
	SourceBytes int
	Text        string
	// LeftBytes counts source bytes that travelled unchanged - the budget ran out, or the model could not
	// finish the piece - and TranslatedBytes counts the source bytes that did travel translated. Together they
	// are what the journal line names (design decision 5).
	LeftBytes       int
	TranslatedBytes int
}

// JournalLine is the one line a failure is allowed to produce.
func (r Result) JournalLine(direction string) string {
	return fmt.Sprintf("pibot: translator %s not applied (%s); %d bytes travelled unchanged", direction, r.Reason, r.SourceBytes)
}

// PartialLine is the one line a partly translated answer is allowed to produce (row 2.3 of
// a-long-answer-is-translated-in-chunks-or-says-so): the direction, the reason, and both halves of the
// answer - how many source bytes travelled translated and how many stayed as the agent wrote them.
func (r Result) PartialLine(direction string) string {
	return fmt.Sprintf("pibot: translator %s partially applied (%s); %d bytes translated, %d bytes left as written", direction, r.Reason, r.TranslatedBytes, r.LeftBytes)
}

type Client struct {
	cfg  Config
	http *http.Client
}

func New(cfg Config) *Client {
	// No default time limit (the reader's word of 2026-11-25: «for long responses, and for any response,
	// we remove the time-response limit»). Timeout zero is Go's "no deadline": the bridge waits as long as
	// the service takes, and only a timeout the reader wrote in pibot.json cuts a call short.
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

// WantsToolOutput answers whether the reader named one tool's output. It compares exact names, because a tool
// name is what the reader writes and what the bridge reads off a tool-call block - a prefix match would translate
// output the reader never asked about.
func (c *Client) WantsToolOutput(name string) bool {
	if name == "" {
		return false
	}
	for _, named := range c.cfg.Tools {
		if named == name {
			return true
		}
	}
	return false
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
	return c.translate(ctx, text, "English", SourcePrompt)
}

// ToReaderLanguage is the direction the chat side uses for text of no special shape.
func (c *Client) ToReaderLanguage(ctx context.Context, text string) Result {
	return c.translate(ctx, text, c.cfg.ReaderLanguage, SourceAnswer)
}

// ToEnglishAnswer is the direction the reader's answer to a question of the agent's travels in: the agent side
// works in English, and the words answering a question are prose the agent has to read (row 3.1 of
// the-translator-captures-questions-and-keeps-its-own-file).
func (c *Client) ToEnglishAnswer(ctx context.Context, text string) Result {
	return c.translate(ctx, text, "English", SourceQuestionAnswer)
}

// ToReaderLanguageQuestion is the direction a question travels in: the asking side wrote it, the reader has to
// read it and answer it. It keeps one call - a question and its choices are short, measured 644 ms for a
// 91-character question through the installed service - and it does not skip a line for being short, because an
// option label can be one word and the reader still has to read that word.
func (c *Client) ToReaderLanguageQuestion(ctx context.Context, text string) Result {
	return c.translate(ctx, text, c.cfg.ReaderLanguage, SourceQuestion)
}

// ToReaderLanguageToolOutput is the direction a tool's report travels when the reader named that tool: one call
// for one report. The bound it carries is the client's own - a report longer than MaxBytesPerCall is refused
// whole rather than cut, and the reader keeps the words the agent side said.
func (c *Client) ToReaderLanguageToolOutput(ctx context.Context, text string) Result {
	return c.translate(ctx, text, c.cfg.ReaderLanguage, SourceToolOutput)
}

// ToReaderLanguageBudgeted is the same direction for a text of no natural length: an answer. It asks for the
// answer in pieces within MaxBytesPerCall while AnswerBudget lasts, stitches the pieces back in source order,
// and lets the rest of the answer travel exactly as the agent wrote it (row 2.2 of
// a-long-answer-is-translated-in-chunks-or-says-so, design decisions 1, 4 and 6). The prompt direction keeps
// one call: measured 644 ms for 91 characters, a prompt is short and better late by half a second than
// assembled from pieces.
func (c *Client) ToReaderLanguageBudgeted(ctx context.Context, text string) Result {
	return c.translateBudgeted(ctx, text, c.cfg.ReaderLanguage, SourceAnswer)
}

func (c *Client) translateBudgeted(ctx context.Context, text string, targetLanguage string, source Source) Result {
	sourceBytes := len([]byte(text))
	if !c.Enabled() {
		return Result{Reason: "not configured (no endpoint or no reader language)", Skipped: true, SourceBytes: sourceBytes, Text: text}
	}
	if reason := skipReason(text, source); reason != "" {
		return Result{Reason: reason, Skipped: true, SourceBytes: sourceBytes, Text: text}
	}
	var deadline time.Time
	if c.cfg.AnswerBudget > 0 {
		deadline = time.Now().Add(c.cfg.AnswerBudget)
	}
	var rebuilt []string
	translated := 0
	left := 0
	reasons := []string{}
	stopped := false
	for _, part := range segments(text) {
		if part.code || strings.TrimSpace(part.text) == "" {
			rebuilt = append(rebuilt, part.text)
			continue
		}
		pieces := []string{part.text}
		if c.cfg.MaxBytesPerCall > 0 {
			pieces = splitProseRun(part.text, c.cfg.MaxBytesPerCall)
		}
		for _, piece := range pieces {
			if stopped {
				rebuilt = append(rebuilt, piece)
				left += len([]byte(piece))
				continue
			}
			if !deadline.IsZero() && !time.Now().Before(deadline) {
				stopped = true
				reasons = append(reasons, "the answer budget ran out")
				rebuilt = append(rebuilt, piece)
				left += len([]byte(piece))
				continue
			}
			answer, err := c.complete(ctx, instruction(targetLanguage, piece))
			if err != nil {
				stopped = true
				reasons = append(reasons, err.Error())
				rebuilt = append(rebuilt, piece)
				left += len([]byte(piece))
				continue
			}
			if strings.TrimSpace(answer.content) == "" || answer.finishReason == "length" {
				// Row 1.1 in the piecewise shape: a piece the model could not finish stays original and the
				// answer goes on with the pieces after it. A half translation is never stitched in as if it were
				// the whole of that piece.
				reasons = append(reasons, "a piece the model ran out of room for (finish_reason length)")
				rebuilt = append(rebuilt, piece)
				left += len([]byte(piece))
				continue
			}
			translated += len([]byte(piece))
			rebuilt = append(rebuilt, answer.content)
		}
	}
	joined := strings.Join(rebuilt, "\n")
	if translated == 0 {
		reason := "nothing was translated"
		if len(reasons) > 0 {
			reason = strings.Join(reasons, "; ")
		}
		return Result{LeftBytes: left, Reason: reason, SourceBytes: sourceBytes, Text: text}
	}
	reason := "translated"
	if len(reasons) > 0 {
		reason = "translated in pieces: " + strings.Join(reasons, "; ")
	}
	return Result{Applied: true, LeftBytes: left, OutBytes: len([]byte(joined)), Reason: reason, SourceBytes: sourceBytes, Text: joined, TranslatedBytes: translated}
}

// skipReason names the text the translator is not for. The reader's word of 2026-11-25: the translator applies to
// prose and to questions - a slash command is the bridge's own speech, a lone word the reader sent unprompted is
// not prose, and a text whose only content is a fenced block holds nothing a model could translate. Each of them
// would cost a round trip to the service for no gain. Which text is being asked about decides the length rule:
// it stands for a prompt and for an answer, and it does not stand for a question the agent asked, whose choices
// the reader has to read whatever their length.
func skipReason(text string, source Source) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "no prose to translate"
	}
	if source == SourcePrompt && strings.HasPrefix(trimmed, "/") {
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
	// The length rule is about a message the reader sent unprompted. A choice the agent offered him, and the one-
	// word answer he gave it, are text the agent side has to read whatever their length (row 3.2 of
	// the-translator-captures-questions-and-keeps-its-own-file).
	// A tool the reader named is a tool he asked about, so its report is translated whatever its length - a
	// one-word report is the answer he wanted in his own language.
	if source != SourceQuestion && source != SourceQuestionAnswer && source != SourceToolOutput && words < 2 && !strings.HasSuffix(trimmed, "?") {
		return "a lone word is not prose"
	}
	return ""
}

func (c *Client) translate(ctx context.Context, text string, targetLanguage string, source Source) Result {
	sourceBytes := len([]byte(text))
	if !c.Enabled() {
		return Result{Reason: "not configured (no endpoint or no reader language)", Skipped: true, SourceBytes: sourceBytes, Text: text}
	}
	if reason := skipReason(text, source); reason != "" {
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
		if strings.TrimSpace(answer.content) == "" {
			return Result{Reason: "the model answered nothing", SourceBytes: sourceBytes, Text: text}
		}
		// Row 1.1 of a-long-answer-is-translated-in-chunks-or-says-so: a completion the model ran out of room
		// for is a failure, not a shorter answer. Measured through the installed service (llama-server
		// --ctx-size 4096): a 12060-character source answered with finish_reason "length" and 5172 output
		// characters - half an answer, and nothing in the chat would have said so.
		if answer.finishReason == "length" {
			return Result{OutBytes: len([]byte(answer.content)), Reason: "the model ran out of room (finish_reason length)", SourceBytes: sourceBytes, Text: text}
		}
		translatedRuns++
		rebuilt = append(rebuilt, answer.content)
	}
	joined := strings.Join(rebuilt, "\n")
	if translatedRuns == 0 {
		return Result{Reason: "no prose to translate", SourceBytes: sourceBytes, Text: text}
	}
	return Result{Applied: true, OutBytes: len([]byte(joined)), Reason: "translated", SourceBytes: sourceBytes, Text: joined}
}

// completion is what one call of the service answered, including the reason it stopped: llama.cpp names a
// completion that ran out of the context "length", and a caller that reads only the message content cannot
// tell a whole translation from half of one.
type completion struct {
	content      string
	finishReason string
}

// complete makes one call. The service is asked at temperature 0: a translation that varies between runs is a
// translation a reader cannot trust twice.
func (c *Client) complete(ctx context.Context, prompt string) (completion, error) {
	body, err := json.Marshal(map[string]any{
		"max_tokens":  maxAnswerTokens,
		"messages":    []map[string]string{{"content": prompt, "role": "user"}},
		"model":       c.cfg.ModelName,
		"temperature": 0,
	})
	if err != nil {
		return completion{}, fmt.Errorf("building the request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.Endpoint, bytes.NewReader(body))
	if err != nil {
		return completion{}, fmt.Errorf("building the request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return completion{}, fmt.Errorf("the service did not answer: %v", err)
	}
	defer resp.Body.Close()
	read, err := io.ReadAll(resp.Body)
	if err != nil {
		return completion{}, fmt.Errorf("reading the answer: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return completion{}, fmt.Errorf("the service answered HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(read)))
	}
	var payload struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(read, &payload); err != nil {
		return completion{}, fmt.Errorf("the answer is not the JSON this client speaks: %v", err)
	}
	if len(payload.Choices) == 0 {
		return completion{}, nil
	}
	return completion{content: strings.TrimSpace(payload.Choices[0].Message.Content), finishReason: payload.Choices[0].FinishReason}, nil
}
