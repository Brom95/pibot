# Proposal

## Why

BACKLOG F5 asks for the language to stop being the agent's problem: run Hy-MT3-1.8B on this machine, translate
the reader's non-English input into English before it reaches pi, and translate the answer back into his
language. The agent keeps working in English; the language difficulty leaves the conversation.

Explore for this change (2026-11-25), what was read and what was measured:

- **The model is already on the machine.** `/home/brom/Models/hy-mt3/Hy-MT3-1.8B-Q4_K_M.gguf`, 1.3 GB
  (`du -sh` reported 1,3G for the directory), the official `tencent/Hy-MT3-1.8B-GGUF` Q4_K_M file. Beside it sits
  `runs/foreign-run-40.json`, the reader's own experiment: a French source text with the Russian text it held.
- **The runner is already on the machine.** `/home/brom/.unsloth/llama.cpp/llama-server` - `--version` answers
  `1.0.0-dev (build 12588, commit 883286076)`, and `BUILD_INFO.txt` says `backend: CUDA`, `runtime line:
  cuda13`, built 2026-11-20. It loads this GGUF without conversion: `llama-server -m <gguf>` printed
  `model loaded` and `listening on http://127.0.0.1:18083`.
- **Latency, measured on this machine (RTX 4070 SUPER, 12 GB).** With the server up on 127.0.0.1:18083, ctx 4096,
  8 threads, temperature 0: a 91-character Russian question answered in English in **0.705 s**
  (`"Hi! I didn't understand how this is ultimately resolved, if it's just a model feature?"`, 21 completion
  tokens); a 100-word Russian paragraph in **2.58 s**; a 45-word English paragraph into Russian in **2.04 s**.
  The CPU-only question in F5 does not arise here: the machine has the GPU and the CUDA build.
- **The prompt the model expects** (Hugging Face card `tencent/Hy-MT3-1.8B`, "Translation Task Instruction
  Examples"): `Translate the following text into `target_lang`. Note that you should only output the translated
  result without any additional explanation:` followed by the source text, with **full language names**. The
  GGUF carries no chat template - `/props` reports `chat_format: "Content-only"` - so the bridge sends the
  instruction itself instead of hoping a template exists.
- **Where the bridge would hook.** `internal/ui/telegram/bot.go`: `sendAgentPrompt` (line 2609) is the single
  door the reader's text goes through to pi - and it is also used for slash commands (line 2603 sends
  `"/"+cmd`), which must never be translated. `sendAnswerBlocks` (line 1065) is the single funnel for answer
  text, with four call sites (1232, 3510, 4415, 4605).
- **Nothing names a language today.** `internal/config/config.go` holds the runtime configuration read from
  `pibot.json` (`ConfigFileName`, default `~/.pi/agent/pibot.json`); a symbol search for `Language` over
  `internal/config` answered "No files matched". So the reader's language has to become a stated setting.
- **How a service is installed here.** The repository's root `install.sh` (382 lines) writes
  `~/.config/systemd/user/pibot.service` (unit directory derived at line 104) and refuses to restart the unit
  from inside the process it would restart. The translator gets a unit of the same shape, its own installer, and
  its own `--check`.

## What Changes

- A translator service stands on the machine: its own systemd user unit running `llama-server` with the
  Hy-MT3 GGUF on loopback, installed by `tools/translator/install.sh`, which also writes the installer record and
  answers `--check` the way the extension installer does.
- The bridge gains a translator client (`internal/translate`) that speaks the model's own instruction format,
  translates prose only - fenced code blocks, inline code spans, slash commands and tool names travel unchanged -
  and fails loudly in the journal while staying out of the way.
- `sendAgentPrompt` hands the agent English prose; `sendAnswerBlocks` hands the reader his language.
- `pibot.json` gains a `translator` section: enabled or not, the endpoint, and the reader's language. With the
  section absent the bridge behaves exactly as it does today.

## Capabilities

### New Capabilities

### Modified Capabilities
- `telegram-bridge`: gains the requirements that the reader's prose reaches the agent in English, that the answer
  reaches the reader in his language, that code and commands survive the round trip untouched, and that a missing
  translator changes nothing except one journal line.

## Impact

- New `tools/translator/` (installer script, its test, the unit file it writes) and a new Go package
  `internal/translate` with its tests.
- `internal/ui/telegram/bot.go`: two hook points, no other change to the rendering path.
- `internal/config/config.go`: the `translator` section, with defaults that keep the bridge as it is today.
- Machine side: one more systemd user unit and one 1.3 GB model file already present; no new Python or Go
  dependency, and the bridge's own build is unchanged.
