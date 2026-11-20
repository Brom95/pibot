// An experiment extension, not an installed one: tools/agent-measure/tool-choice-probe.mjs loads it with pi -e to try the
// wording lever without touching the machine's installed extension. It only hands the run a message - it blocks
// nothing and rewrites nothing, per the reader's rule of 2026-11-19.
const INSTRUCTION = "When the task is about code you have not read, look at its structure before its text: symbol_search and ast_grep_search read the source by what it is, read_symbol and module_report answer what one symbol or a module holds, effective_config says what a setting resolves to. A grep over the tree is the last resort, not the first move.";
const NAMES = "Tools this process already holds for that work, callable from inside a script as tools.<name>({ ... }): symbol_search, ast_grep_search, ast_grep_outline, read_symbol, read_enclosing, module_report, project_report, effective_config, lsp_navigation.";

export default function activate(pi) {
	pi.on("before_agent_start", () => ({
		message: { customType: "wording-variant", content: INSTRUCTION + "\n\n" + NAMES, display: false },
	}));
}