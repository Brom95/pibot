package telegram

import (
	"crypto/sha256"
	"encoding/hex"
)

// postedSha stamps the body one API call posted. Two calls that posted the same thing carry the same stamp,
// which is what lets a reader of the journal tell one message sent twice from two messages sent once - the
// question the transport record could not answer while it named only the size of the answer it got back
// (row 6.19 of openspec/changes/the-bridge-says-everything-in-english-and-says-less-on-a-restart). The stamp
// is cut to 12 hex digits: long enough not to collide by accident in one journal, short enough to compare by
// eye.
func postedSha(posted []byte) string {
	sum := sha256.Sum256(posted)
	return hex.EncodeToString(sum[:])[:12]
}
