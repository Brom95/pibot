/**
 * What a measure tool does when the reader on the other end of its output stops reading.
 *
 * Found on 2026-11-12 while reading a census with `| head -12`: the census died with `Error: write EPIPE` and a
 * stack, after printing everything the pipe had room for. An ordinary shell habit turned the tool into a crash
 * report, and a crash report is not an answer - the number was on the screen above the stack and nobody reading
 * the tail would see it. The same habit would hit every one of these CLIs, so it is fixed once, here.
 *
 * The rule is the shell's own: a program whose output is closed early has finished its job. Anything else (a
 * full disk, a closed stdout that was never a pipe) is a real error and still throws.
 */
export function pinStdout(stream = process.stdout) {
	stream.on("error", (err) => {
		if (err && (err.code === "EPIPE" || err.code === "ERR_STREAM_DESTROYED")) process.exit(0);
		throw err;
	});
	// A write to a pipe nobody reads must not hang the process on exit either.
	stream.on("close", () => {});
	return stream;
}
