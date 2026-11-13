/**
 * Where each tool a session can be given comes from, as one object the census and any future report read.
 *
 * The question this answers is the one the whole change exists to answer, and until now the repository could not
 * answer it: not "how much bash" but "how much of what the agent was given did the agent actually use". A count of
 * shell calls by row of the routing table says what the shell was asked; it says nothing about whether the tools
 * this repository installs were used at all, or whether they were loaded into every session's context and then
 * walked past - which is the failure the census was built to catch and was not yet shaped to catch.
 *
 * Three origins, and the third is the honest remainder:
 *
 *   pi's own      the harness ships them, and this repository changes nothing about them.
 *   pibot's own   the extensions this repository holds: repo_read and repo_edit, the openspec tools, the question
 *                 a session asks its reader. Their absence is this repository's fault, and a number here can be
 *                 laid on a commit.
 *   what the
 *   installer
 *   brings        what `install.sh` puts in place from outside this repository's tree - pi-lens, the ripwire MCP
 *                 server, the compaction recall, the web tools. Not ours to write, ours to install and to keep
 *                 working, which is what the environment layer's checks are for.
 *   unclaimed     a name none of the three lists. It is printed as itself by the census, because a list that
 *                 quietly absorbs unknown names into a bucket is a list that stops being true the day an
 *                 extension is added: the count a report quotes should move, and the reason should be visible.
 *
 * The names were read off a live session of this machine on 2026-11-12, and `tool-surface.test.mjs` holds the
 * three lists against the tool names the census actually meets, so an extension added without saying where it came
 * from shows up as `unclaimed` in a report rather than as a number that means something else.
 */

export const PI_OWN = new Set([
	"bash",
	"read",
	"write",
	"edit",
	"bash_output",
	"kill_shell",
	"glob",
	"grep",
	"find",
	"ls",
	"multi_edit",
	"todowrite",
	"todo_write",
	"task",
	"agent",
	"codemode",
	"tool_search",
	"questionnaire",
	"session_search",
	"summarize",
	"compact",
]);

/** The tools of the extensions held in this repository's `tools/agent-extensions/`. */
export const PIBOT_OWN = new Set([
	"repo_read",
	"repo_edit",
	"openspec_query",
	"openspec_row_close",
	"openspec_change",
	"openspec_project",
	"openspec_tool_state",
	"openspec_tool_update",
	"ask_user_question",
	// Read out of the extension sources by `tool-surface.test.mjs` on 2026-11-12, the first morning the tally ran
	// over a live window: these two were being answered by a bucket called `unclaimed`, which is the exact way a
	// share silently starts meaning something else.
	"ripwire_state",
	"ripwire_update",
	// The owner of the table's history row, installed 2026-11-13 with change
	// universal-triggers-and-rows-with-owners. Named here the same morning it went live, because a tool that is
	// not in these lists is counted as `unclaimed` and the share the report quotes becomes a share of something
	// else without saying when.
	"git_history",
	// The guard answers some calls in place of the shell: the transcript keeps the call the caller asked for, and
	// the stamp on the answer says whose tool produced the bytes. Without this name those answers sat in
	// `unclaimed`, which is the way a share quietly starts meaning something else - see creditGuardAnswers in
	// bash-census.mjs.
	"route-guard",
]);

/** Tools of what `install.sh` installs: pi-lens, ripwire's MCP server, the packages a session is built on. */
export const INSTALLER = new Set([
	// pi-lens
	"symbol_search",
	"module_report",
	"project_report",
	"read_symbol",
	"read_enclosing",
	"lens_diagnostics",
	"lens_diagnostic_mark",
	"effective_config",
	"pi_lens_activate_tools",
	"ast_grep_search",
	"ast_grep_replace",
	"ast_grep_outline",
	"lsp_navigation",
	"tool_search_lens",
	// the packages the environment layer declares
	"vcc_recall",
	"web_search",
	"web_fetch",
]);

/** ripwire reaches a session as an MCP server, so its tools share a prefix rather than a name each. */
export const PREFIXES = [["mcp__ripwire__", "what the installer brings"]];

export const ORIGIN = new Map([
	...[...PI_OWN].map((n) => [n, "pi's own"]),
	...[...PIBOT_OWN].map((n) => [n, "pibot's own"]),
	...[...INSTALLER].map((n) => [n, "what the installer brings"]),
]);

export const ORIGINS = ["pi's own", "pibot's own", "what the installer brings", "unclaimed"];

/** Which of the four an offered name belongs to. Unknown names are named, not absorbed. */
export function classifyTool(name) {
	const key = String(name || "");
	if (ORIGIN.has(key)) return ORIGIN.get(key);
	for (const [prefix, origin] of PREFIXES) if (key.startsWith(prefix)) return origin;
	return "unclaimed";
}

export default { PI_OWN, PIBOT_OWN, INSTALLER, PREFIXES, ORIGIN, ORIGINS, classifyTool };
