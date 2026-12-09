// Package build carries the facts the build stamps into the binary. It stands on its own so the
// side that words a report can name a version the two build sites (install.sh, the release
// workflow) stamped - a variable only main carried would be unreachable from there.
package build

// Version is the service version, stamped at build time: install.sh stamps it from the checkout's
// git describe, the release workflow from its tag. "dev" is the default of a build that stamped
// nothing, and the boot report says that out loud instead of naming a version nobody set.
var Version = "dev"
