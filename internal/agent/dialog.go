package agent

import (
	"context"
	"time"
)

// DialogKind names the shape of an answer a question expects: one choice out of a list, yes or no, or
// whatever text the reader types. The kind is decided by whoever asks; the form the reader is asked in
// belongs to the interface a reader speaks to.
type DialogKind string

const (
	DialogChoice DialogKind = "choice"
	DialogYesNo  DialogKind = "yes-no"
	DialogText   DialogKind = "text"
	// DialogUnsupported names a dialog the asking side wants answered in its own interface. It is carried
	// so a reader can be told a question exists that this chat cannot answer, and so that nothing is ever
	// sent in answer to it.
	DialogUnsupported DialogKind = "unsupported"
)

// Dialog is a question a worker wants answered before it continues. It carries no sentence beyond the
// prompt the asking side wrote, and no name of the transport it arrived on or the process that asked
// it: a question is a fact about a run, the same kind of fact a drain already waits over.
//
// ID identifies the one open question an answer belongs to. Recommended is one of Options, or empty
// when the asking side named none. Timeout is how long the asking side waits on its own: zero means it
// waits until its worker stops meaning the question at all.
type Dialog struct {
	ID          string
	Kind        DialogKind
	Prompt      string
	Options     []string
	Recommended string
	Placeholder string
	Timeout     time.Duration
}

// DialogAnswer is what came back from the reader: a value, or a refusal. A refusal is not an empty
// answer - the asking side defines what a refusal means, and inventing a value for it takes that choice
// away from them.
type DialogAnswer struct {
	Value   string
	Refused bool
	// Reason names why a question was turned away without an answer. A refusal that does not say why
	// leaves whoever asked to guess which of several different things happened, and a daemon that knows the
	// reason has no business hiding it.
	Reason string
}

// DialogHost is the port a worker uses to put a question in front of the reader this daemon speaks to.
// Implementing it means holding the question open until an answer arrives for its ID, and refusing an
// answer for a question that is no longer open: a value invented by the answering layer is the failure
// this port exists to make impossible.
type DialogHost interface {
	AskDialog(ctx context.Context, dialog Dialog) DialogAnswer
	// DeclineUnsupported is called for a dialog this transport cannot carry, so the reader is told that the
	// question exists and cannot be answered from them. Answering such a question would mean inventing what
	// the reader chose; keeping silent would leave the reader with a run that stopped and no word why.
	DeclineUnsupported(ctx context.Context, dialog Dialog)
	// ReleaseDialog tells the centre that the asking side has stopped meaning this question - its run was
	// cut, or this transport cannot carry it - so the reader must not be asked it any more. Letting the
	// question stand is not neutrality: a control left on a message with no run behind it goes on taking the
	// reader's next message as an answer to a question nobody waits on.
	ReleaseDialog(dialogID string)
}
