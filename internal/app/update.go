package app

import "os"

// osArtifactReplacer is the real door the bridge is handed to put a fresh release in place of the
// artifact a running service executes from. It is here and nowhere else, the way the restart is here
// and nowhere else: a bridge that renamed its own artifact would be able to escape its own service
// unit, so the move is the composition root's. The running process keeps its old file while the
// directory entry moves to the new one, so the replace lands under a process that is still answering.
type osArtifactReplacer struct{}

func (osArtifactReplacer) ReplaceArtifact(fresh, artifact string) error {
	return os.Rename(fresh, artifact)
}
