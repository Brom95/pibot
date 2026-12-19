# Tasks

## 1. The code of a codemode call carries the language its runtime names

Goal: a codemode call's code block is highlighted in the language the call's own runtime argument runs, while every call that does not carry a runtime keeps exactly the language it is given today.

- [x] 1.1 A codemode call that carries a runtime argument renders the code it carries in that runtime's language - a python cell highlighted as python and a bash cell as bash. Verify: TestACodemodeRuntimeNamesTheLanguageOfItsCode in internal/ui/telegram/tool_code_language_test.go is red at the commit before the change, a runtime=python call's code block carrying "javascript" where the call itself names python, and `go test ./internal/ui/telegram/` is green once CodeLanguage reads the runtime argument.
  Measured 2026-12-19: Red first: TestACodemodeRuntimeNamesTheLanguageOfItsCode failed before the change - "a codemode call whose runtime is 'python' carries language 'javascript', want 'python'"; green after CodeLanguage reads the runtime - the test passes (python->python, bash->bash, js->javascript), `go test ./internal/ui/telegram/` answers ok, `go build ./...` BUILD_OK and `go vet` clean.
- [x] 1.2 A codemode call that carries no runtime still renders as JavaScript, and a runtime that can name no language falls back to the same JavaScript. Verify: the codemode case already in TestACallCarriesTheLanguageOfItsCode, plus a new case whose runtime is "compute()", pass at the commit before the change and after it - they guard the standard mechanism and the fallback the reader said must not break.
  Measured 2026-12-19: The codemode case with no runtime and the new runtime=compute() case passed at the commit before the change and after it - no runtime keeps javascript, compute() names no language and falls back to javascript; TestACallCarriesTheLanguageOfItsCode passes across the change.
