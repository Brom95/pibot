# the-bridge-says-everything-in-english-and-says-less-on-a-restart

The reader asked to move the whole project to English, to fix escaping in some system messages and their double delivery, and to strip the restart message of its extra and outdated advice. Measured: 540 Cyrillic lines across 126 .go files (69 of them string values in the wording table), 28 Cyrillic lines in install.sh, 6 in agent-env.sh, 1 in agent-message-streaming/spec.md; and two render sites pass MarkdownV2-escaped text into rich blocks, where the Bot API says a RichText String is plain text.
