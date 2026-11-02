package manager

import (
	"sync"

	"github.com/brom/pibot/internal/contract"
)

// DeliveryRefs is the registry of the last message the interface delivered to each
// conversation, kept so a process that starts again can name the message its
// predecessor wrote instead of guessing or writing it a second time.
//
// The value is a contract.DeliveryRef on purpose: it is an opaque reference to a
// delivered message, and this registry is the only place in the tree that maps a
// conversation to one. Who reads a platform response and pulls an identity out of it
// stays in the interface, because that is a platform question.
//
// A DeliveryRefs is usable exactly as declared. Its zero value is an empty registry.
type DeliveryRefs struct {
	mu   sync.Mutex
	refs map[contract.ConversationID]contract.DeliveryRef
}

// Record stores the identity of the last delivered message for a conversation,
// reporting whether anything changed. An empty reference is not a delivery, so it is
// refused rather than remembered as one.
func (d *DeliveryRefs) Record(chat contract.ConversationID, ref contract.DeliveryRef) bool {
	if chat == "" || ref == "" {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.refs == nil {
		d.refs = make(map[contract.ConversationID]contract.DeliveryRef, 1)
	}
	if d.refs[chat] == ref {
		return false
	}
	d.refs[chat] = ref
	return true
}

// Last reports the identity of the last message delivered to a conversation, or the
// empty reference for a conversation nothing was delivered to.
func (d *DeliveryRefs) Last(chat contract.ConversationID) contract.DeliveryRef {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.refs[chat]
}

// Records returns the mapping as a copy. The copy cannot write into the registry.
func (d *DeliveryRefs) Records() map[contract.ConversationID]contract.DeliveryRef {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make(map[contract.ConversationID]contract.DeliveryRef, len(d.refs))
	for chat, ref := range d.refs {
		out[chat] = ref
	}
	return out
}

// Load fills the registry from a document a previous process left, without discarding
// what is already here.
func (d *DeliveryRefs) Load(refs map[contract.ConversationID]contract.DeliveryRef) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for chat, ref := range refs {
		if chat == "" || ref == "" {
			continue
		}
		if d.refs == nil {
			d.refs = make(map[contract.ConversationID]contract.DeliveryRef, len(refs))
		}
		d.refs[chat] = ref
	}
}

// Count reports how many conversations have a delivery remembered.
func (d *DeliveryRefs) Count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.refs)
}

// DeliveryWindows is the other half of the centre's delivery ledger: which conversations have an
// answer being written right now.
//
// It exists so the resume director can read a fact instead of asking a question. "Is this chat
// mid-delivery?" was a question a bridge answered from its own buffer state (research.md §9 names
// it as the last centre decision still living in the bridge); a window the delivering layer opens
// and closes is the same fact stated where the decision is made.
//
// A window is stated, not counted: the delivering layer says whether an answer for this
// conversation is in the water, and stating the same answer again changes nothing. That shape is
// deliberate - a window is a fact about a conversation rather than a stack of send calls, and a layer
// that reports it whenever its own state changes cannot leak an open window the way a begin/end pair
// can when one half of the pair is never reached.
//
// A DeliveryWindows is usable exactly as declared, and it is held in memory only: a process that died
// has no answer in progress, which is the same answer a fresh start gets today.
type DeliveryWindows struct {
	mu   sync.Mutex
	open map[contract.ConversationID]bool
}

// Set states the window for one conversation: an answer is being written for it, or it is not.
func (w *DeliveryWindows) Set(chat contract.ConversationID, inProgress bool) {
	if chat == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if !inProgress {
		delete(w.open, chat)
		return
	}
	if w.open == nil {
		w.open = make(map[contract.ConversationID]bool, 1)
	}
	w.open[chat] = true
}

// InProgress reports whether an answer for this conversation is being written right now.
func (w *DeliveryWindows) InProgress(chat contract.ConversationID) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.open[chat]
}

// InProgressCount reports how many conversations have an answer being written right now. It is the
// number a drain counts before it stops a process.
func (w *DeliveryWindows) InProgressCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.open)
}

// InProgressChats reports which conversations have an answer in the water, as a set a caller may
// keep. The copy cannot write into the windows: a drain iterates the fact, it does not change it.
//
// A drain needs the conversations rather than the count because giving up on an answer is something
// done to one conversation at a time, and the line that says so has to be sent to the right one.
func (w *DeliveryWindows) InProgressChats() map[contract.ConversationID]bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make(map[contract.ConversationID]bool, len(w.open))
	for chat, open := range w.open {
		if open {
			out[chat] = true
		}
	}
	return out
}
