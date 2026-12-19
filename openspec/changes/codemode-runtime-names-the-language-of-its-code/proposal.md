# The runtime a codemode call carries names the language of its code

> Asked for on the reader's word of 2026-12-19: "Pibot по-умолчанию ставит им синтаксис JavaScript,
> поддержим наше же собственное расширение и добавим поддержку отображения наших кастомный codemode",
> under the standing caution "Нужно не сломать стандартный механизм".

## Why

The bridge renders the code a `codemode` call carries as JavaScript always: `toolCodeLanguage` maps
`codemode` to `javascript` and nothing refines it. Our own codemode carries a `runtime` argument
(`js`, `python`, `bash`), so a python cell's code is labelled JavaScript and a bash cell's code is
labelled JavaScript - a wrong label the reader has no way to discount, and the one thing this interface
owns is naming a language the call itself names.

## What Changes

- `CodeLanguage` reads the `runtime` argument a `codemode` call carries and names that runtime's
  language, refining the JavaScript the `codemode` tool alone would name.
- A call that carries no runtime, or a runtime that names no language, keeps the answer the tool's table
  entry gives it. The standard mechanism - the tool map and the file's extension - is untouched for every
  call that does not carry a runtime.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `telegram-bridge`: the requirement "Render tool actions with a summary" - the language a call's code is
  shown in gains the runtime the call carries as a source beside the tool the call was made through and the
  name of the file the call carried.

## Impact

- `internal/ui/telegram/code_language.go`: `CodeLanguage` gains the runtime reading, and a new
  unexported `runtimeOfCall` helper reads the argument from the call's named lines on the same reading
  `FileNameOfCall` already uses.
- `internal/ui/telegram/tool_code_language_test.go`: cases for a python, bash and js runtime, the
  no-runtime default that must stay JavaScript, and a runtime that names no language.
- No API, dependency or transport change: the block's language field is filled as before, with a language
  the call itself names rather than a guessed one.
