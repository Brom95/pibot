package manager

import (
	"sync"
	"testing"
)

// TestProjectRegistryReturnsEachProjectOnceAndInOrder is the reader-facing property:
// the same project known two ways appears once, and the order is stable, because a
// menu whose rows move is a menu a reader presses the wrong row of.
func TestProjectRegistryReturnsEachProjectOnceAndInOrder(t *testing.T) {
	r := NewProjectRegistry()
	r.Add("/srv/alpha")
	r.Add("/srv/beta")
	r.Add("/srv/alpha") // known again the other way: sessions and registration
	r.Add("/srv/aardvark")
	got := r.Sorted()
	want := []string{"/srv/aardvark", "/srv/alpha", "/srv/beta"}
	if len(got) != len(want) {
		t.Fatalf("the registry lists %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("the registry lists %v, want %v", got, want)
		}
	}
	if r.Count() != 3 {
		t.Fatalf("the registry counts %d projects while listing %d", r.Count(), len(got))
	}
}

// TestProjectRegistryIgnoresAnEmptyProject keeps a row that names nothing out of the
// list: an empty directory is what an unbound chat looks like, not a project.
func TestProjectRegistryIgnoresAnEmptyProject(t *testing.T) {
	r := NewProjectRegistry()
	r.Add("")
	r.Add("/srv/keep")
	r.Replace(map[string]struct{}{"": {}, "/srv/keep": {}})
	if got := r.Sorted(); len(got) != 1 || got[0] != "/srv/keep" {
		t.Fatalf("the registry lists %v; an empty project was remembered", got)
	}
	if r.Has("") {
		t.Fatal("the registry knows the empty project")
	}
}

// TestProjectRegistryReplaceDropsWhatAnEarlierMergeKnew is why the merge is a replace
// and not only an addition: a project the agent no longer reports and nobody
// registered should not stay listed for a reader to choose.
func TestProjectRegistryReplaceDropsWhatAnEarlierMergeKnew(t *testing.T) {
	r := NewProjectRegistry()
	r.Replace(map[string]struct{}{"/srv/gone": {}})
	r.Replace(map[string]struct{}{"/srv/here": {}})
	if r.Has("/srv/gone") {
		t.Fatal("a project an earlier merge knew survived the merge that replaced it")
	}
	if got := r.Sorted(); len(got) != 1 || got[0] != "/srv/here" {
		t.Fatalf("the registry lists %v after a replace", got)
	}
}

// TestProjectRegistrySortedCannotBeReorderedByACaller keeps the list the registry will
// hand to the next reader intact.
func TestProjectRegistrySortedCannotBeReorderedByACaller(t *testing.T) {
	r := NewProjectRegistry()
	r.Add("/srv/a")
	r.Add("/srv/b")
	view := r.Sorted()
	view[0] = "rewritten"
	if again := r.Sorted(); again[0] != "/srv/a" || again[1] != "/srv/b" {
		t.Fatalf("a caller reordered the registry's list: %v", again)
	}
}

// TestProjectRegistrySurviveConcurrentMergesAndMenuReads is the live shape: the bridge
// reads the list while a run changes which project a chat is bound to. Without the
// lock this is the concurrent map read and write that kills a Go process outright.
func TestProjectRegistrySurviveConcurrentMergesAndMenuReads(t *testing.T) {
	r := NewProjectRegistry()
	var wg sync.WaitGroup
	for i := 0; i < 300; i++ {
		wg.Add(3)
		go func(i int) {
			defer wg.Done()
			r.Add("/srv/project-" + string(rune('a'+i%5)))
		}(i)
		go func(i int) {
			defer wg.Done()
			r.Replace(map[string]struct{}{"/srv/merge-" + string(rune('a'+i%5)): {}})
		}(i)
		go func() {
			defer wg.Done()
			_ = r.Sorted()
			_ = r.Count()
		}()
	}
	wg.Wait()
	for _, dir := range r.Sorted() {
		if dir == "" {
			t.Fatal("the registry lists an empty project")
		}
	}
}

// TestProjectRegistryHasReportsWhatItKnows separates "known" from "listed": Has is the
// answer the centre gives before it acts on a project a reader named.
func TestProjectRegistryHasReportsWhatItKnows(t *testing.T) {
	r := NewProjectRegistry()
	r.Add("/srv/known")
	if !r.Has("/srv/known") {
		t.Fatal("a registered project is not known")
	}
	if r.Has("/srv/never-mentioned") {
		t.Fatal("the registry claims a project it was never told about")
	}
}
