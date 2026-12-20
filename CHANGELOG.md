# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). A `v*` tag builds the release and
attaches the Linux and Windows artifacts to it (`.github/workflows/release.yml`).

## [Unreleased]

## [1.7.0] - 2026-12-20

### Added

- **The repository-language guard rejects Cyrillic outside test data.** A guard in
  `internal/repositorylanguage` fails on Cyrillic in a tracked text file outside the named data-under-test
  exceptions. Comments and analyses now carry English renderings that name the source they render, so the
  repository's own prose follows one language without rewriting the reader's quoted words in test data.
- **Telegram tool-call blocks name the codemode cell's language.** The block reads the call's `runtime`
  argument (`js`, `python` or `bash`) and names that language instead of defaulting every call to JavaScript.
  A call with no runtime, or one whose runtime names no language, keeps the existing JavaScript fallback.

## [1.6.0] - 2026-12-18

### Added

- **The Go bridge draws a mermaid fence straight into a PNG.** No ASCII stage between the source
  and the picture: the layout, the shapes and the arrowheads come from the Go renderer and the
  picture from the font the bridge carries.
- **The connectors ride their own lanes.** Ribbons leaving one band part into channels of their
  own so the arrows do not merge, and the columns stand top-down around a central axis: the root
  over the mass and the fans symmetric.
- **The Go bridge paints every family the npm renderer named.** Flowcharts stand on wide stair
  rows with one smooth ribbon per arc and framed subgraphs; sequence diagrams carry participants,
  lifelines, arrow heads and notes; the class, state and er families paint their bodies and links
  in their own kinds; gantt bars ride the axis in proportion and pie slices divide the circle by
  their shares - in both the ascii art and the PNG. A type the renderer does not paint answers an
  error and the fence arrives as text.
- **The mermaid fence rides a photo through the finished path.** The bridge paints the fence
  itself, uploads the picture to a file_id and takes the upload message down; the live measurements
  stand in the test chat, and the reader's word closes the dependencies picture.

## [1.5.1] - 2026-12-14

### Fixed

- **A photo and a document reach the agent.** The download of files from Telegram was asked of the API door
  without the `/file/` segment: `getFile` answered ok and named the file path, but the byte download was
  answered 404, and every photo and document was told lost. The download now travels through
  `/file/bot<token>/<file_path>`, the door the Bot API serves files at. The check
  `TestADownloadTravelsToTheFileEndpoint` in `client_download_test.go` pins that door - red on the old URL,
  green on the fix. Measured over the journal of 2026-12-14: a 55125-byte photo at `photos/file_0.jpg` - the
  old URL answered 404, the new URL answered 200 with the whole body.

[1.5.1]: https://github.com/Brom95/pibot/releases/tag/v1.5.1

## [1.5.0] - 2026-12-09

### Added

- **A link is navigable wherever it leads.** A link is classified by where it resolves: a link to a
  directory is a directory control and its press walks into it, on both the file screen and the
  project-choice screen. Navigation works through links leading outside the project as well, the way
  the picker has always walked anywhere. The ban on sending files outside the project stays: a file a
  link leads outside the project carries no sendable control, the listing and the send keep one rule,
  and a press naming a directory above the project stays refused.

### Changed

- **The directory screens sort their entries in one alphabetical order.** The file listing and the
  project-choice screen answer the entries of a directory in one alphabetical order by name,
  directories and files together, without case counting - the order a reader reads names in - before
  any page is cut. The project-choice screen answers the same directories in the same order.

[1.5.0]: https://github.com/Brom95/pibot/releases/tag/v1.5.0

## [1.4.0] - 2026-12-09

### Added

- **The update button installs the latest release from GitHub.** The management submenu gains an
  Update control beside the two emergency controls: a press checks GitHub for the latest release of
  the repository, compares it with the version the service runs, and when the release is fresher
  downloads the platform artifact, puts its binary where the service runs from, and brings the
  service back up on it through the reboot door. The version is compared as versions and not strings,
  and a binary no build stamped counts as older than any release. Every outcome is spoken to the chat
  - already on the latest, the version installed and the service on its way back, or the failure that
  stopped the check or the install.
- **The reader calls /reload from the chat.** The pibot unit registers a reload command the reader can
  call from the conversation: it waits for the answer in flight, then reloads the agent's loadout -
  extensions, skills, prompts, themes and context files - without ending the process, and the outcome
  travels as one journal line, with the refusal naming its reason when the host offers no reload or
  gives one back.

### Changed

- **The boot report carries the service version, the working directory and the current project.** The
  report the service writes at startup and restart now names the version it was built from, the
  working directory and the project the reader's chat is bound to - and nothing else. The version is
  stamped by the build, the installer from the checkout's git describe and the release workflow from
  its tag, so a binary that was stamped names its version and one that was not says it carries no
  stamp instead of naming the Go toolchain.
- **The start menu points at the project and hides the emergency controls.** The start screen carries
  New session, Projects, Settings and one Management control, and the submenu that control opens
  carries Stop, Reboot now and Back. The screen's text names the project the chat is bound to, or none
  when it is bound to none, and the Last working session button is gone.

[1.4.0]: https://github.com/Brom95/pibot/releases/tag/v1.4.0

## [1.3.0] - 2026-12-08

### Added

- **The reader picks the reasoning level of the conversation's model.** The chat gains `/thinking`:
  typed alone it draws the reasoning levels the current model accepts as buttons, the level the
  conversation is on marked, and a tap puts the conversation on the tapped level, redrawing the
  pressed message with the mark moved; `/thinking <level>` sets a named level directly and confirms
  in words. A level the model does not take is refused with the accepted levels named, and a
  conversation with no live agent, or a harness that holds no reasoning-level capability, is refused
  with its reason named - the same refusal shape the centre already gives its other asks. The choice
  travels to the agent through a new narrow capability (list the levels the conversation's model
  accepts, report the level it is on, set it), answered by the pi adapter over the RPC commands it
  already sends. The command joins the session command set and the bridge command list, the help
  text and the start menu name it, and the README carries the door.
- **The growing thought reaches the draft before it finishes.** A long thinking block no longer
  leaves the chat silent until its end: the agent reports the growth of an open thought, and the
  bridge shows it in the live draft as a raw tail - fast, raw, undecorated - while the decorated
  copy travels in the blocks that go into history. The growth is not a delivery of the block it
  grows into: it never enters the window buffer or the delivery batch, never spawns an ordinal in
  the delivery account, and is replaced by the decorated block when the block arrives. The thought
  detail level decides whether the growth is shown at all - off sends none - and two crossings of
  one thought's growth are put at no less than a second apart. The scope is thoughts only: an answer
  block's growth keeps its held-answer behaviour.

[1.3.0]: https://github.com/Brom95/pibot/releases/tag/v1.3.0

## [1.2.1] - 2026-12-07

### Fixed

- **The refusal of send_file comes back as a tool error.** A refused ask - a path that names no
  file, a session no bridge carries, a harness with no appendEntry - was returned as an ordinary
  tool result, so the refused call read as completed successfully in the transcript and in the
  chat, and the agent got a success signal beside the refusal text. Every refusal now arrives
  carrying the tool's error mark, with the same refusal words and the same facts beside them, and
  the written ask answers without the mark.

[1.2.1]: https://github.com/Brom95/pibot/releases/tag/v1.2.1

## [1.2.0] - 2026-12-07

### Added

- **The agent sends a file to the reader's chat.** The bridge extension gains `send_file`: the agent
  asks with a file's path and an optional caption, and the reader receives the file in his own chat.
  The ask travels as the extension's own entry in the agent's session record, the way the run-ending
  and the session handoff already travel, and the bridge reads it from the agent's event stream and
  routes it to the chat that owns the session. The delivery goes through the document send the bridge
  already owns, under the same guards a press on the /files listing carries: the transport's send
  budget is checked before any upload, the caption is bounded by the 1024 characters Telegram imposes,
  the file must stand inside the project directory the chat works in, and every send and every refusal
  is journalled with the file's name and size. A file the guards refuse is named in the chat with the
  fact that refused it - gone, no project, outside the project, over the budget, caption over the
  ceiling. A session in a terminal mode is told no chat listens and nothing is written for it, and the
  tool's result promises no delivery outcome: the ask being written is what it knows, and the outcome
  belongs to the journal and the chat.

### Fixed

- **The project a chat works in follows the session it opens.** Reattaching raised a session in the
  directory it was handed but wrote no directory into the chat's record, so a reader who opened a
  session of another project through the bridge kept the project he had left in every answer that
  reads it. Reattach now binds the directory the session stands in.
- **The document upload posts the chat as a number and the multipart parts keep one CRLF between
  them.** The multipart writer named a body field only through its string, float and map forms and not
  the integer a chat id arrives as, so an upload from a path left the chat empty and Telegram answered
  the send with chat not found - the reader's own report from pressing a file in /files. Every
  non-final part also ended in a CRLF of its own, and the separator written before the next boundary
  added another; the CRLF that separates parts is now written once, before the boundary.

[1.2.0]: https://github.com/Brom95/pibot/releases/tag/v1.2.0

## [1.1.0] - 2026-12-06

### Added

- **Agent harness selection.** The daemon now runs over a harness the reader chooses. A new runtime
  setting `harness` (environment variable `PIBOT_HARNESS`, `pi` — the default — or `omp`) names the
  agent harness the bridge starts, by its command name on `PATH`. An explicitly configured
  `piCliPath` / `PI_CLI_PATH` still outranks the selection, and a harness value the system does not
  know is not started: the daemon falls back to `pi` and the journal names the substitution. The
  Telegram settings menu offers a harness submenu listing only the harnesses this machine has, and
  the README settings table carries the new field with a note on what differs under `omp`: it keeps
  its state in its own `~/.omp` where pi keeps it in `~/.pi`, the model is configured on omp's side,
  and the agent extension this repository ships stands in the pi agent home. An env-gated live check
  reads the main statuses (`get_state`, `get_session_stats`) through the adapter's own client against
  the named harness CLI, so "the statuses read" is a measurement and not an assumption.

### Fixed

- **The installers name the extension they ship.** The root installer and the extension installer
  described what they install as the workbench and the ask door; what they ship is the bridge
  integration unit (`pibot-integration`), and the workbench stands in its own project with its own
  installer. Both now say so, and the README's install walk and Windows paragraph tell the plain
  install — unpack, settings file, run — instead of listing what is missing.

[1.1.0]: https://github.com/Brom95/pibot/releases/tag/v1.1.0

[1.7.0]: https://github.com/Brom95/pibot/releases/tag/v1.7.0
[1.6.0]: https://github.com/Brom95/pibot/releases/tag/v1.6.0
[1.0.0]: https://github.com/Brom95/pibot/releases/tag/v1.0.0
[unreleased]: https://github.com/Brom95/pibot/compare/v1.7.0...HEAD
