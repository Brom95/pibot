package manager

import (
	"sort"
	"sync"
)

// ProjectRegistry is the centre's list of the projects a reader can work in.
//
// It is a merged set for a reason: a project is known two different ways — the agent
// has sessions in that directory, or the reader registered it and has no session in it
// yet — and a list built from only one of them loses projects. A project that has
// sessions but was never registered is still a project the reader can go back to, and
// a registered project with no sessions yet is the one they are about to use.
//
// The set is deduplicated by construction and returned sorted, because the list is
// shown to a reader: two spellings of the same project appearing as two menu entries,
// or the same menu changing order between two openings, are the failures this type is
// for. Ordering is not cosmetic here — a menu whose rows move is a menu a reader
// presses the wrong row of.
//
// A whole-set Replace, rather than only additions, is deliberate: the merge is
// recomputed from what the agent reports now, and a project with no sessions left and
// no registration should not stay in the list because an earlier merge put it there.
//
// It is safe for concurrent use: the bridge reads the list while a run changes which
// project a chat is bound to.
type ProjectRegistry struct {
	mu   sync.Mutex
	dirs map[string]struct{}
}

// NewProjectRegistry returns a registry that knows no projects yet.
func NewProjectRegistry() *ProjectRegistry {
	return &ProjectRegistry{dirs: map[string]struct{}{}}
}

// Replace sets the whole merged set, dropping whatever an earlier merge produced. An
// empty map is a real answer: no project is known, and saying so is better than
// keeping a stale list a reader could act on.
func (r *ProjectRegistry) Replace(dirs map[string]struct{}) {
	next := make(map[string]struct{}, len(dirs))
	for dir := range dirs {
		if dir == "" {
			continue
		}
		next[dir] = struct{}{}
	}
	r.mu.Lock()
	r.dirs = next
	r.mu.Unlock()
}

// Add records one project as known. An empty directory is not a project and is not
// remembered: an empty string in a menu is a row that names nothing and goes nowhere.
func (r *ProjectRegistry) Add(dir string) {
	if dir == "" {
		return
	}
	r.mu.Lock()
	if r.dirs == nil {
		r.dirs = map[string]struct{}{}
	}
	r.dirs[dir] = struct{}{}
	r.mu.Unlock()
}

// Has reports whether the project is known.
func (r *ProjectRegistry) Has(dir string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.dirs[dir]
	return ok
}

// Sorted returns the known projects, deduplicated and in lexicographic order. The
// result is a new slice: a caller that sorts or trims what it got must not be able to
// reorder what the registry will hand to the next reader.
func (r *ProjectRegistry) Sorted() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.dirs))
	for dir := range r.dirs {
		out = append(out, dir)
	}
	sort.Strings(out)
	return out
}

// Count is how many projects are known.
func (r *ProjectRegistry) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.dirs)
}
