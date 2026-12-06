# Design

## 1. The model is a service the bridge calls, not a library the bridge loads

The bridge is restarted by its own unit, drains an answer before stopping, and holds no heavy state. Loading a
1.3 GB model inside it would mean every bridge restart pays the load and every model crash takes the chat with
it. So the model runs as its own systemd user unit - `llama-server -m <gguf> --host 127.0.0.1 --port 18083` -
and the bridge is an HTTP client of it. The unit is a separate thing a reader can stop, restart and read the
journal of, the same way `pibot.service` is.

## 2. The instruction is the model's own, spelled out by the bridge

The GGUF carries no chat template (`/props` answers `chat_format: "Content-only"`), so the bridge composes the
publisher's instruction itself: `Translate the following text into <Language>. Note that you should only output
the translated result without any additional explanation:` followed by the source text, with full language names
(the form the Hy-MT3 card uses). The reply is used verbatim after trimming. Temperature 0: a translation that
varies between runs is a translation a reader cannot trust twice.

## 3. The unit of translation is a prose run, not a message

A message is cut into fenced code blocks and the prose between them. Prose runs are translated, in order; code
blocks are placed back byte-for-byte. Inline code spans stay where they are because they sit inside a prose run
and are not touched as units of their own - the segment boundaries, not a token scan, decide what is safe. A
slash command never reaches the translator at all: the bridge dispatches commands before `sendAgentPrompt`, and
the command path (bot.go:2603) is left alone.

## 4. A translator that cannot be reached is a fact in the journal, not a stopped chat

Every failure - connection refused, non-200, an empty completion, a timeout - sends the original text and writes
one journal line naming the direction, the reason and the byte count. There is no retry loop and no queue: the
reader's message is already waiting, and a second attempt doubles the wait for a model that is probably down for
the same reason twice. The default is off: no `translator` section in `pibot.json`, no call, behaviour exactly
as today.

## 5. The cost is a measured number, and it bounds where translation may sit

Measured on this machine (llama.cpp b12588 CUDA build, Hy-MT3-1.8B Q4_K_M, 8 threads): 0.705 s for a
91-character question, 2.04 s for a 45-word English paragraph into Russian, 2.58 s for a 100-word Russian
paragraph into English. Two calls per turn is therefore affordable; translation inside streamed tool output is
not, and the change does not do it - only the reader's message and the final answer text are translated.

## 6. The service is installed like every other surface of this machine

`tools/translator/install.sh` writes the unit file, keeps a `.pibot-installed` record of
`installedPath<TAB>sha256<TAB>sourcePath`, answers `--check` with the same/differs/absent counts the extension
installer answers with, and refuses to touch a live bridge unit - the rule the root installer already keeps
(a run that means a restart says so with `--allow-restart`).
