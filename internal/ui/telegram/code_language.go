package telegram

import (
	"path"
	"strings"
)

// The language of a block of code, named by what the call or the answer says and by nothing else.
//
// The Bot API's InputRichBlockPreformatted carries an optional "language" string, and the HTML style of a rich
// message spells it <pre><code class="language-python">. A block whose language is unknown carries no language
// at all: the transport's text is shown as it was written either way, and a guessed language is a wrong label
// the reader has no way to discount.

// toolCodeLanguage maps the tool a call was made through to the language of the text that call carries.
var toolCodeLanguage = map[string]string{
	"bash":     "bash",
	"shell":    "bash",
	"sh":       "bash",
	"zsh":      "bash",
	"terminal": "bash",
	"codemode": "javascript",
	"js":       "javascript",
	"run_js":   "javascript",
	"node":     "javascript",
	"python":   "python",
	"py":       "python",
}

// languageAliases is the one spelling a language is carried with. The reader's agent writes the short form and
// the answer's fence the long one; both reach the transport as the name a client is likely to know.
var languageAliases = map[string]string{
	"sh":        "bash",
	"shell":     "bash",
	"zsh":       "bash",
	"console":   "bash",
	"terminal":  "bash",
	"js":        "javascript",
	"jsx":       "javascript",
	"node":      "javascript",
	"nodejs":    "javascript",
	"ts":        "typescript",
	"tsx":       "typescript",
	"py":        "python",
	"python3":   "python",
	"golang":    "go",
	"rs":        "rust",
	"yml":       "yaml",
	"md":        "markdown",
	"c++":       "cpp",
	"cxx":       "cpp",
	"hpp":       "cpp",
	"cs":        "csharp",
	"ps1":       "powershell",
	"ps":        "powershell",
	"bat":       "batch",
	"cmd":       "batch",
	"jsonc":     "json",
	"json5":     "json",
	"plaintext": "",
	"plain":     "",
	"text":      "",
	"txt":       "",
}

// languageByExtension maps a file name's extension to the language of the text in such a file. A name with no
// known extension carries no language: "c.unknownext" is not a language a client can be asked about.
var languageByExtension = map[string]string{
	"go":         "go",
	"js":         "javascript",
	"mjs":        "javascript",
	"cjs":        "javascript",
	"jsx":        "javascript",
	"ts":         "typescript",
	"tsx":        "typescript",
	"py":         "python",
	"sh":         "bash",
	"bash":       "bash",
	"zsh":        "bash",
	"md":         "markdown",
	"markdown":   "markdown",
	"json":       "json",
	"yaml":       "yaml",
	"yml":        "yaml",
	"toml":       "toml",
	"ini":        "ini",
	"conf":       "ini",
	"html":       "html",
	"htm":        "html",
	"css":        "css",
	"scss":       "scss",
	"java":       "java",
	"kt":         "kotlin",
	"kts":        "kotlin",
	"swift":      "swift",
	"scala":      "scala",
	"rs":         "rust",
	"c":          "c",
	"h":          "c",
	"cpp":        "cpp",
	"cc":         "cpp",
	"hpp":        "cpp",
	"cs":         "csharp",
	"rb":         "ruby",
	"php":        "php",
	"lua":        "lua",
	"sql":        "sql",
	"xml":        "xml",
	"tex":        "latex",
	"diff":       "diff",
	"patch":      "diff",
	"dockerfile": "dockerfile",
	"makefile":   "makefile",
}

// fileArgumentNames are the argument names a call carries a file's name in. The names come from the tools the
// agent side offers, and the argument is named by the call itself, never chosen here.
var fileArgumentNames = map[string]bool{"path": true, "file": true, "filepath": true, "file_path": true, "filename": true, "name": true}

// textReturningTools are the calls whose result is the text of a file rather than what a tool did: the result
// of a read of a Go file is Go text, and the result of a shell command is nothing highlightable.
var textReturningTools = map[string]bool{"read": true}

// NormaliseLanguage answers the one spelling of a language tag the agent wrote: "" when the tag says nothing
// ("text", "plaintext", an empty fence), the canonical name when the tag is an alias of one, and the tag itself
// in lower case when it is a word that could name a language. A tag that cannot name one - "todo", "```" noise,
// a sentence - carries no language.
func NormaliseLanguage(tag string) string {
	t := strings.ToLower(strings.TrimSpace(tag))
	if t == "" {
		return ""
	}
	if canonical, ok := languageAliases[t]; ok {
		return canonical
	}
	if _, ok := languageByExtension[t]; ok {
		return t
	}
	if !looksLikeLanguageTag(t) {
		return ""
	}
	return t
}

// looksLikeLanguageTag is the shape the transport's language field is documented to hold: one short word of
// letters, digits and the separators language names use. A fence tag the agent wrote for a title, not a
// language, is the common case this refuses.
func looksLikeLanguageTag(s string) bool {
	if s == "" || len(s) > 24 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '+' || c == '#' || c == '.' || c == '_' || c == '-':
			if i == 0 {
				return false
			}
		default:
			return false
		}
	}
	return (s[0] >= 'a' && s[0] <= 'z')
}

// LanguageOfFileName names the language of the text a file holds, by the name the call carried. A name the
// extension maps nothing for carries none.
func LanguageOfFileName(name string) string {
	n := strings.TrimSpace(name)
	if n == "" {
		return ""
	}
	base := path.Base(slashPath(n))
	if i := strings.LastIndexByte(base, '.'); i > 0 {
		ext := strings.ToLower(base[i+1:])
		if lang, ok := languageByExtension[ext]; ok {
			return lang
		}
	}
	// A file named for what it is rather than suffixed for it: Makefile, Dockerfile.
	if lang, ok := languageByExtension[strings.ToLower(base)]; ok {
		return lang
	}
	return ""
}

// slashPath takes the path apart only by its separators; a Windows-style path in an agent's argument is read by
// the same rule as a POSIX one.
func slashPath(p string) string {
	return strings.ReplaceAll(p, "\\", "/")
}

// CodeLanguage names the language of the code a tool call carries: what the tool runs - for a codemode call the
// runtime the call itself carries - or the language of the file the call named when the call carries a file's
// text. "" is the answer the call does not say, and the block then carries no language.
func CodeLanguage(toolName, callText string) string {
	name := strings.ToLower(strings.TrimSpace(toolName))
	if lang, ok := toolCodeLanguage[name]; ok {
		// A codemode call carries its own runtime - js, python, bash - so the language of its code is the
		// runtime's, refining the JavaScript the codemode tool alone would name. A call that carries no
		// runtime, or one whose runtime names no language, keeps the answer the tool's table entry gives.
		if name == "codemode" {
			if rt := runtimeOfCall(callText); rt != "" {
				if named := NormaliseLanguage(rt); named != "" {
					return named
				}
			}
		}
		return lang
	}
	return LanguageOfFileName(FileNameOfCall(callText))
}

// ResultCodeLanguage names the language of the text a tool returned, which is the language of the file when the
// call was one that returns a file's text and nothing at all otherwise.
func ResultCodeLanguage(toolName, callText string) string {
	if !textReturningTools[strings.ToLower(strings.TrimSpace(toolName))] {
		return ""
	}
	return LanguageOfFileName(FileNameOfCall(callText))
}

// FileNameOfCall reads the name of the file a call carried out of the text the call is shown with: the argument
// lines the adapter speaks, each naming the argument it carries. "" when the call named no file.
func FileNameOfCall(callText string) string {
	for _, line := range strings.Split(callText, "\n") {
		eq := strings.Index(line, " = ")
		if eq <= 0 {
			continue
		}
		if !isFileArgumentName(line[:eq]) {
			continue
		}
		value := strings.TrimSpace(line[eq+3:])
		value = strings.Trim(value, "\"'")
		if value == "" {
			continue
		}
		return value
	}
	return ""
}

// runtimeOfCall reads the runtime a codemode call carried out of the text the call is shown with, on the same
// reading FileNameOfCall uses: the argument lines the adapter speaks, each naming the argument it carries. ""
// when the call carried no runtime.
func runtimeOfCall(callText string) string {
	for _, line := range strings.Split(callText, "\n") {
		eq := strings.Index(line, " = ")
		if eq <= 0 {
			continue
		}
		if !isRuntimeArgumentName(line[:eq]) {
			continue
		}
		return strings.TrimSpace(line[eq+3:])
	}
	return ""
}

// isRuntimeArgumentName asks whether the line names the argument "runtime" - the one a codemode call's runtime
// travels in.
func isRuntimeArgumentName(name string) bool {
	return strings.ToLower(strings.TrimSpace(name)) == "runtime"
}

// isFileArgumentName reads the last part of an argument's name - "path", "edits[1].path" - and asks whether the
// call used one of the names a file's name travels in.
func isFileArgumentName(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if i := strings.LastIndexByte(n, '.'); i >= 0 {
		n = n[i+1:]
	}
	if i := strings.IndexByte(n, '['); i >= 0 {
		n = n[:i]
	}
	return fileArgumentNames[n]
}
