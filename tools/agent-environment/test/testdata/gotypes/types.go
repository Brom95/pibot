// A deliberate defect, kept on purpose: this little module is the proof that the Go language server answers
// before the compiler is asked. It carries its own go.mod, so the repository's `go build ./...` does not
// descend into it, and `gopls check` loads it as the module it is.
//
// Two defects: a string in an int place, and a function this module does not define.

package gotypes

func probe() int {
	var count int = "a string where an int belongs"
	missing := notAThingAnywhere()
	return count + missing
}
