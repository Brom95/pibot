package manager

import "sync"

// Bindings is the centre's registry of which chat is bound to what: the project directory
// a reader is working in, the session file that conversation is on, and the record that
// carries both. It replaces the map each harness used to keep for itself.
//
// Two things are why this belongs to the centre rather than to the harness that first used
// them. The first is the rule an unbound chat means: a chat with no record has no binding,
// and a chat whose record holds an empty directory is a chat that was unbound on purpose
// and keeps its settings. Those two answers are policy, and a harness that answers them
// inline answers them slightly differently in every place. The second is that the same map
// is read by a run binding its directory, by a menu listing projects, by a status line
// being composed, and by the writer of the state document — which is exactly the shape of a
// bug already found and fixed here (a walk over these records without the lock every writer
// held). Keeping the map here, with its own lock, is what stops that class rather than
// reminding every caller to remember it.
//
// Locking order is one-directional and is part of this type's contract: a caller may hold
// its own lock while calling here, and must never be reached from here. Nothing in this
// package calls back into a caller, so that cannot happen by construction.
type Bindings struct {
	mu    sync.Mutex
	chats map[int64]*ChatState
}

// The zero Bindings is a usable empty registry: entries are created on first write, and
// reading, deleting or walking a registry that has never been written is ordinary Go on a nil
// map. A holder of this type therefore does not need a constructor, and a holder that forgets
// one is not a crash waiting to happen. NewBindings exists for the reader who wants the
// intent stated out loud.

// NewBindings returns an empty registry: a daemon that has bound nothing yet.
func NewBindings() *Bindings {
	return &Bindings{chats: map[int64]*ChatState{}}
}

// Get answers what this chat is bound to, and says nothing when the chat has no record at
// all. It returns nil for an unbound chat rather than inventing a record, because the two
// questions are different: "this chat has no settings" and "this chat has settings and no
// binding" lead to different answers in a menu and in a status line.
func (b *Bindings) Get(chatID int64) *ChatState {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.chats[chatID]
}

// Ensure returns the chat's record, creating it as NewChatState says a new chat starts.
// A caller that means to change something calls this; a caller that only wants to know
// calls Get.
func (b *Bindings) Ensure(chatID int64) *ChatState {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.chats == nil {
		b.chats = map[int64]*ChatState{}
	}
	st := b.chats[chatID]
	if st == nil {
		st = NewChatState()
		b.chats[chatID] = st
	}
	return st
}

// Unbind drops a chat's record entirely: the settings go with it. Clearing a binding while
// keeping the settings is BindDir(""), which the record itself answers.
func (b *Bindings) Unbind(chatID int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.chats, chatID)
}

// Count is how many chats have a record.
func (b *Bindings) Count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.chats)
}

// Replace sets the whole registry, dropping whatever was there. It is what a load from the
// state document is: the document is the truth about what is bound, not one entry to add.
// A nil map is accepted and means nothing is bound.
func (b *Bindings) Replace(chats map[int64]*ChatState) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.chats = chats
	if b.chats == nil {
		b.chats = map[int64]*ChatState{}
	}
}

// All hands out a copy of the map, holding the same records. The copy is the point: a
// caller that walks these records while something else binds a chat must not be walking a
// map someone else is writing to, and a caller that writes into the returned map cannot
// change what is bound.
//
// The records themselves are shared. They are safe to read and change through their own
// methods from any goroutine; what is not safe is adding or removing entries in the map,
// and that is what the copy is for.
func (b *Bindings) All() map[int64]*ChatState {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make(map[int64]*ChatState, len(b.chats))
	for id, st := range b.chats {
		out[id] = st
	}
	return out
}

// BoundDirs is the set of project directories some chat is bound to. A chat bound to
// nothing contributes nothing, so an unbound chat does not appear as a project.
func (b *Bindings) BoundDirs() map[string]struct{} {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]struct{}{}
	for _, st := range b.chats {
		if st == nil {
			continue
		}
		if dir := st.BoundDir(); dir != "" {
			out[dir] = struct{}{}
		}
	}
	return out
}

// BoundSessions is the set of session files some chat is on. It is the input every "do not
// delete this session" answer is made of, and it is derived from the records rather than
// kept beside them: a second list of live sessions is a second source that can disagree
// with the first.
func (b *Bindings) BoundSessions() map[string]struct{} {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]struct{}{}
	for _, st := range b.chats {
		if st == nil {
			continue
		}
		if path := st.BoundSession(); path != "" {
			out[path] = struct{}{}
		}
	}
	return out
}
