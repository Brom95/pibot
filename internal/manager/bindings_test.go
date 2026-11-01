package manager

import (
	"sync"
	"testing"
)

// TestEnsureStartsARecordAndGetSaysNothing covers the two answers a caller can ask for,
// and the difference between them: a chat nobody touched gets the documented record only
// when something means to change it, and a question about a chat nobody touched is answered
// as "no record" rather than as a record that was invented for the question.
func TestEnsureStartsARecordAndGetSaysNothing(t *testing.T) {
	b := NewBindings()
	if got := b.Get(7); got != nil {
		t.Fatalf("Get invented a record for an untouched chat: %+v", got)
	}
	if got := b.Count(); got != 0 {
		t.Fatalf("Count = %d for a registry nobody has written to", got)
	}

	st := b.Ensure(7)
	if !st.IsEnabled() {
		t.Fatal("a record created here does not start from the documented shape")
	}
	if got := b.Get(7); got != st {
		t.Fatal("Get did not return the record Ensure created")
	}
	if got := b.Count(); got != 1 {
		t.Fatalf("Count = %d after one Ensure, want 1", got)
	}
	if again := b.Ensure(7); again != st {
		t.Fatal("a second Ensure made a second record for the same chat")
	}
}

// TestAnUnboundChatAndAClearedBindingAreDifferentAnswers is the policy this registry owns.
// Unbinding a chat removes the record; clearing its directory keeps the reader's settings.
// A harness that answers these inline answers them differently in every place.
func TestAnUnboundChatAndAClearedBindingAreDifferentAnswers(t *testing.T) {
	b := NewBindings()
	st := b.Ensure(11)
	st.BindDir("/srv/a")
	st.SetVisible(ElementContext, false)

	st.BindDir("")
	if got := b.Get(11); got == nil {
		t.Fatal("clearing a binding threw the reader's settings away with it")
	}
	if got := b.Get(11).Visible(ElementContext); got {
		t.Fatal("the setting stored on a cleared binding was not kept")
	}
	if got := len(b.BoundDirs()); got != 0 {
		t.Fatalf("a chat bound to nothing contributed %d projects", got)
	}

	b.Unbind(11)
	if got := b.Get(11); got != nil {
		t.Fatal("Unbind left a record behind")
	}
}

// TestReplaceIsWhatALoadMeans pins that a document replaces the registry rather than being
// merged into it: a chat that is no longer in the file is no longer bound.
func TestReplaceIsWhatALoadMeans(t *testing.T) {
	b := NewBindings()
	b.Ensure(1).BindDir("/srv/one")
	b.Ensure(2).BindDir("/srv/two")

	b.Replace(map[int64]*ChatState{3: NewChatState()})
	if got := b.Count(); got != 1 {
		t.Fatalf("Count after a replace = %d, want the one chat the new document named", got)
	}
	if got := b.Get(1); got != nil {
		t.Fatal("a chat the new document does not name stayed bound")
	}
	b.Replace(nil)
	if got := b.Count(); got != 0 {
		t.Fatalf("a nil replace left %d records; an empty document means nothing is bound", got)
	}
	if got := b.Ensure(4); got == nil {
		t.Fatal("a registry emptied by a replace could not be written to again")
	}
}

// TestDerivedSetsComeFromTheRecordsAndSkipWhatIsEmpty keeps the two derived answers honest:
// they are computed from the records each time, so they cannot disagree with them, and a
// chat bound to nothing contributes no project and protects no session.
func TestDerivedSetsComeFromTheRecordsAndSkipWhatIsEmpty(t *testing.T) {
	b := NewBindings()
	b.Ensure(1).BindDir("/srv/a")
	b.Ensure(2).BindDir("/srv/a") // two chats, one project
	b.Ensure(3)                   // a chat with a record and no binding
	b.Ensure(4).BindSession("/srv/s1.jsonl")
	b.Ensure(5).BindSession("")

	dirs := b.BoundDirs()
	if len(dirs) != 1 {
		t.Fatalf("BoundDirs = %v, want one directory shared by two chats", dirs)
	}
	if _, ok := dirs["/srv/a"]; !ok {
		t.Fatalf("BoundDirs = %v, want /srv/a", dirs)
	}
	sessions := b.BoundSessions()
	if _, ok := sessions["/srv/s1.jsonl"]; len(sessions) != 1 || !ok {
		t.Fatalf("BoundSessions = %v, want exactly the one session file named", sessions)
	}
	if _, ok := sessions[""]; ok {
		t.Fatal("a chat on no session protected an empty path")
	}

	// Both chats that shared the directory move, so the directory is nobody's any more.
	b.Get(1).BindDir("/srv/b")
	b.Get(2).BindDir("/srv/b")
	if _, ok := b.BoundDirs()["/srv/a"]; ok {
		t.Fatal("BoundDirs kept a directory no chat is bound to any more")
	}
	if got := len(b.BoundDirs()); got != 1 {
		t.Fatalf("BoundDirs = %v after both chats moved, want the one directory they now share", b.BoundDirs())
	}
}

// TestHandedOutMapsCannotWriteIntoTheRegistry is the reason a caller is given a copy: a
// status line, a menu and the state writer all walk these records while a run is binding a
// chat, and a walk over a map someone else is writing to is a crash, not a stale read.
func TestHandedOutMapsCannotWriteIntoTheRegistry(t *testing.T) {
	b := NewBindings()
	b.Ensure(1).BindDir("/srv/a")

	snapshot := b.All()
	delete(snapshot, 1)
	snapshot[99] = NewChatState()

	if got := b.Count(); got != 1 {
		t.Fatalf("Count = %d after a caller edited the copy it was handed", got)
	}
	if got := b.Get(99); got != nil {
		t.Fatal("a caller added a chat to the registry through the map it was handed")
	}
	if got := b.Get(1); got == nil {
		t.Fatal("a caller deleted a bound chat through the map it was handed")
	}
	if got := len(b.All()); got != 1 {
		t.Fatalf("All returned %d records, want the one record still bound", got)
	}
}

// TestRecordsSurviveConcurrentWritersFromDifferentHands is the class of bug this registry
// exists to stop. A run capturing its session, a menu press hiding an element, a status
// line being composed and the state document being written all touch these records at the
// same moment. Before, the map was in a harness and the lock was something each caller had
// to remember; one walk that forgot it was a fatal Go error in the running daemon.
func TestRecordsSurviveConcurrentWritersFromDifferentHands(t *testing.T) {
	b := NewBindings()
	const chats = 12
	for i := 1; i <= chats; i++ {
		b.Ensure(int64(i))
	}

	var wg sync.WaitGroup
	stop := make(chan struct{})

	// A run binding its project and capturing its session.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			id := int64(i%chats + 1)
			b.Ensure(id).BindDir("/srv/project")
			b.Ensure(id).BindSession("/srv/s.jsonl")
		}
	}()

	// A reader changing settings through the menu path.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			id := int64(i%chats + 1)
			b.Ensure(id).SetVisible(ElementTokens, i%2 == 0)
			b.Ensure(id).SetPosition(ElementState, PositionHeader)
			b.Ensure(id).SetEnabled(i%3 != 0)
		}
	}()

	// Two walks: the state writer's and the derived sets'.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			for _, st := range b.All() {
				_ = st.BoundSession()
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			_ = b.BoundDirs()
			_ = b.BoundSessions()
			_ = b.Count()
		}
	}()

	// A reader answering a status line from a record it found with Get.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			for id := 1; id <= chats; id++ {
				if st := b.Get(int64(id)); st != nil {
					_ = st.IsEnabled()
					_ = st.Visible(ElementProject)
					_ = st.Position(ElementSession)
					_ = st.BoundDir()
				}
			}
		}
	}()

	go func() {
		for i := 0; i < 200; i++ {
			b.Unbind(int64(i%chats + 1))
			b.Ensure(int64(i%chats + 1))
		}
		close(stop)
	}()

	wg.Wait()
	if got := b.Count(); got != chats {
		t.Fatalf("Count = %d at the end of the concurrent drive, want every chat present again: %d", got, chats)
	}
}

// TestARegistryNobodyInitialisedStillWorks is why a holder keeps this type as a value and not
// as a pointer it must remember to fill in: a registry that was never constructed means
// "nothing bound", which is a real and safe answer, not a nil dereference on the first read.
func TestARegistryNobodyInitialisedStillWorks(t *testing.T) {
	var b Bindings
	if got := b.Get(1); got != nil {
		t.Fatalf("an uninitialised registry answered %+v for a chat nobody bound", got)
	}
	if got := b.Count(); got != 0 {
		t.Fatalf("Count = %d on an uninitialised registry", got)
	}
	if got := len(b.All()); got != 0 {
		t.Fatalf("All returned %d records from an uninitialised registry", got)
	}
	if got := len(b.BoundDirs()); got != 0 {
		t.Fatalf("BoundDirs = %v from an uninitialised registry", b.BoundDirs())
	}
	if got := len(b.BoundSessions()); got != 0 {
		t.Fatalf("BoundSessions = %v from an uninitialised registry", b.BoundSessions())
	}
	b.Unbind(1)
	st := b.Ensure(1)
	st.BindDir("/srv/a")
	if got := b.Get(1).BoundDir(); got != "/srv/a" {
		t.Fatalf("BoundDir = %q after binding through an uninitialised registry", got)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.chats == nil {
		t.Fatal("the first write left the map nil, so the next read would have nothing to find")
	}
}
