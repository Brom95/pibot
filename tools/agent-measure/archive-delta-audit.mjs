// Row 1.4 of archive-refuses-while-a-named-capability-has-no-delta: the reading the guard uses, pointed at the
// archive. After a sync the delta stays in the archive directory (measured 2026-11-19: both archives from that
// day that updated specs keep their specs/ directory), so an archived change whose proposal names a capability
// and whose archive holds no specs/ directory is one that was archived in silence.
//
// Not a test: a count, printed for the next reading to compare against.
// Run: node tools/agent-measure/archive-delta-audit.mjs [--archive-dir PATH]
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { capabilityPromises } from "../agent-extensions/openspec-core.js";

function main(argv) {
	let dir = join(import.meta.dirname, "..", "..", "openspec", "changes", "archive");
	for (let i = 0; i < argv.length; i += 1) if (argv[i] === "--archive-dir") { dir = argv[i + 1]; i += 1; }
	if (!existsSync(dir)) { console.log("no archive directory at " + dir); process.exit(1); }
	const entries = readdirSync(dir).filter((n) => statSync(join(dir, n)).isDirectory());
	const silent = [];
	const promised = [];
	for (const name of entries) {
		const where = join(dir, name);
		const proposalPath = join(where, "proposal.md");
		if (!existsSync(proposalPath)) continue;
		const names = capabilityPromises(readFileSync(proposalPath, "utf8"));
		if (!names.length) continue;
		promised.push(name);
		if (!existsSync(join(where, "specs"))) silent.push(name);
	}
	console.log("archived directories read: " + entries.length + "; proposals naming at least one capability: " + promised.length);
	console.log("naming a capability and holding no specs/ delta in the archive: " + silent.length);
	for (const name of silent) console.log("  " + name);
}

main(process.argv.slice(2));