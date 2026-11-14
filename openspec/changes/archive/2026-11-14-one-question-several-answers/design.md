# Design

## 1. The marks live in the ask tool, not in the bridge

The reader's complaint is that one question arrived as several. Two components could hold the selection:
the tool that owns the shape of the question, or the bridge that owns the chat.

**Chosen:** the tool. It already owns the question's shape, its typed row, its wording, its timeout and its
refusal path (`tools/agent-extensions/user-ask-core.js`), and it knows when the question is over. It re-asks
the same question with the marks moved; the bridge only ever sees ordinary single-choice questions.
**Rejected:** the bridge holding the selection and answering only when a "done" control is tapped. That needs
a signal in the question saying *this select is multi-select*, and pi's dialog record carries only a method
name, a title and options (`internal/agent/pi/dialog.go` reads `method`, `title`, `options`, `placeholder`).
Inventing that signal means every future `select` from any extension is single-select only by the accident of
not carrying the marker, and the shape of a question stops belonging to the thing that asked it.
**Accepted cost:** one dialog round trip per tap. It is the price of keeping the protocol honest, and it is
invisible to the reader once the bridge redraws (decision 2).

## 2. The redraw is matched by shape, because nothing else survives

pi gives every dialog request its own `id`. There is no handle that outlives one `select` call, so the bridge
cannot be told "this is the same question again".

**Chosen:** match by shape. The bridge rewrites the message of a question when the new question carries the
same prompt text and the same set of option labels, ignoring a mark the asking side put in front of a label
(`"☐ "` and `"✓ "` at the label start, stripped before comparison). The bridge already remembers the message
id of each question in that chat (`questionMessages` in `internal/bot/dialogs.go`).
**Rejected:** hiding an id in the prompt text (the reader reads the marker); changing pi's protocol (it is not
ours to change, and the change would have to survive a pi update); redrawing whatever message held the last
closed question regardless of shape (a genuinely new question would steal an old message and the answer notice
inside it would vanish).
**Never:** losing a question to a failed match. If the message id is unknown or the shapes differ, the question
gets a message of its own. A duplicate message is a worse day than a stolen one.

## 3. "The one just answered" means the same run, not the same minute

A redraw has to stop being possible at some point, or an unrelated question of the same wording — asked twice
in the same chat for honest reasons — would overwrite the first answer's notice.

**Chosen:** the redraw is possible while the asking side's own run is the one that is alive, which the bridge
already knows (a run holds the question it ended with; the question record belongs to that run). A new run
never redraws the previous run's message.
**Rejected:** a wall-clock window. An hourglass would decide the reader's layout, and a reader who takes three
minutes to tap would get a second message for the same question.

## 4. The done control is an ordinary control, the marks are prefixes

**Chosen:** the tool appends one option, the done control, after the real options; the daemon adds its refusal
control as it does for any question; the typed row stays last. A mark is a prefix on the label, so the label
the reader taps is still the option's own words. When the answer is given, the tool strips the marks and
returns the chosen labels in the order it gave them.
**Rejected:** a second keyboard row for the done control (a rendering choice the bridge should keep to itself),
and an identifier hidden in the label's text.

## 5. "Done with nothing chosen" is not an answer

**Chosen:** the question stays open and the chat says nothing is chosen yet. The reader still has the options,
the typed row, and the refusal the daemon gives him, so there is no dead end.
**Rejected:** answering with an empty list (the agent would read "the reader chose nothing", which the reader
never said) and reading it as a refusal (he did not refuse; he tapped early).

## 6. What Telegram gives us today, and what it costs

The Bot API is at 10.4 (9 November 2026). Its tap primitive is unchanged: `InlineKeyboardButton` carries
`callback_data` (1-64 bytes) and, new, `disabled`; `KeyboardButton` carries no multi-select or picker field;
rich messages (10.3) add blocks, tables and buttons, not inputs. So nothing here is borrowed from a new
Telegram version, and no client-version floor is added. `disabled` is left unused by this change: greying out
the controls after the answer is a rendering nicety the bridge can adopt later on its own evidence.

## 7. What this change deliberately does not

It does not add a multi-select to pi's dialogs, does not make the bridge able to decide a question by itself,
and does not touch how a single-choice question is asked or answered. It does not open a second way to ask a
question: the ask tool stays the only door, and the bridge stays the only thing that puts a question in front
of the reader.
