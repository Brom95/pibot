package contract

// A run can reach its end without any answer words for two different reasons, and only the
// agent side that watched the run can tell them apart. The kinds live here because three
// layers act on the difference: the agent adapter reports which one it measured, the centre
// chooses what to send from the kind alone, and the interface owns the words it shows the
// reader. One name per ending, in one place, is what keeps each layer from deciding the
// same thing on its own (openspec/changes/carry-agent-questions-to-the-interface, task 1.2;
// the Master oriented this project on pi on 2026-11-05, and the adapter reports these kinds
// about the facade entity the kernel defines for extension UI).
//
// A kind carries no sentence: the words a reader reads belong to the interface that owns
// them, and the centre reads only the kind.
const (
	// RunEndingWithoutAnswerWords is the case of a run that produced no answer text and
	// reached its end with no question of its own still open.
	RunEndingWithoutAnswerWords = "without_answer_words"

	// RunEndingCallNotExecuted is the case of a run that wrote the request for a reader
	// answer as text, so the kernel never executed it and no answer was ever awaited. The
	// kind names what the adapter measured; it does not repeat a kernel method name, which
	// stays inside the adapter package that meets the kernel.
	RunEndingCallNotExecuted = "call_not_executed"
)
