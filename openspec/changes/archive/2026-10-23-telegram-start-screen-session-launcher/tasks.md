# Tasks

## 1. Start screen launch buttons

- [x] 1.1 Render start-screen inline keyboard with launch buttons (New session, Projects, Last working session) and verify via bot tests
- [x] 1.2 Handle `new:<dir>` callback to create a session and edit the start-screen message and verify via bot tests
- [x] 1.3 Handle `projects:<root>` callback to open the project selector and verify via bot tests
- [x] 1.4 Handle last-working-session launch and verify via bot tests

## 2. Add project flow

- [x] 2.1 Add "Add project" button to the project list and verify via bot tests
- [x] 2.2 Handle `add:<parent>` callback to browse the filesystem and verify via bot tests
- [x] 2.3 Handle new-folder creation and registration and verify via bot tests

## 3. Configurable project root

- [x] 3.1 Add `TelegramProjectRoot` config (env + persisted) and verify via config tests
- [x] 3.2 Wire root into project browser and add-project flow and verify via bot tests

## 4. Verification

- [x] 4.1 Run full build, vet and test suite and verify all green
