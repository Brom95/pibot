# every-menu-redrawn-in-its-message

Every menu of the bridge is redrawn on the message it was pressed on, one control per row, with its state carried as a mark on the control.

## What one press cost, before and after

The shape was the Master's, not an inference: «меню должны редактировать то сообщение, с которого их вызвали»
(2026-11-14), and the screens he pointed at were the settings screens, which put a fresh message in the chat for
every tap. The numbers below are what the tests of rows 3.2 and 3.3 measure, read from the calls the fake
transport records; the before column was read off the tree this change opened against (`bac22e1`).

| What the reader does | Messages the chat gained, before | After |
| --- | --- | --- |
| Changes one setting (two presses on one screen: opens the submenu, then moves the state) | 2 new messages, 0 rewrites | 0 new messages, 2 rewrites of the one message he is standing on |
| Walks down a screen path (start → settings → statusline → an element, three presses) | 3 new messages, 0 rewrites | 0 new messages, 3 rewrites of that one message |
| Moves a list to another page and opens an item (two presses) | 2 new messages | 0 new messages, both screens on the message he pressed on |
| Asks for a screen by typing a command | 1 new message | 1 new message — unchanged, and row 3.4 pins that it stays so |

One menu message instead of a stack of them: the reader who changes a setting twice is looking at one screen with
its marks moved, not at two screens of which only the last one answers.
