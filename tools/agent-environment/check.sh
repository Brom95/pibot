#!/usr/bin/env bash
# Is this machine the machine this repository expects? Reads both, writes nothing.
#
# The whole answer lives in tools/agent-environment/agent-env.sh, which is also what `install.sh` runs when it
# brings the environment up; this file is the door a person or a later run knocks on when they only want to
# know. It exits non-zero on a declared part that `differs` or is `unowned`, so a check can be a step of a
# longer run instead of a favour.
#
#   tools/agent-environment/check.sh [--agent-dir DIR]

set -euo pipefail

exec "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/agent-env.sh" check "$@"
