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
