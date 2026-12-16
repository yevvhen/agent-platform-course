#!/usr/bin/env bash
# The same install as bootstrap.sh, with a terminal UI in front: a form for the choices, the bootstrap
# output while it runs, then the ArgoCD Applications until every one is Synced and Healthy.
#
#   ./bootstrap/bootstrap-tui.sh              # the form, then the install
#   ./bootstrap/bootstrap-tui.sh --watch      # only watch a cluster that is already installing
#   CLUSTER=demo ./bootstrap/bootstrap-tui.sh # another cluster name (also: --cluster demo)
#
# It reads the same variables as bootstrap.sh (shell first, then .env or ENV_FILE) and runs bootstrap.sh
# itself, so the two can never install different things. In a script, a pipe or CI use bootstrap.sh.
# Needs Go (the version in tui/go.mod); the first start downloads the TUI's modules and compiles it.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
command -v go >/dev/null || { echo "error: go not found; install Go (lab L1.0) or use ./bootstrap/bootstrap.sh" >&2; exit 1; }

BIN_DIR="${XDG_CACHE_HOME:-$HOME/.cache}/agent-platform-course"
mkdir -p "$BIN_DIR"
# go build is quick when nothing changed, so build every time: the binary always matches the source.
(cd "$ROOT/tui" && go build -mod=readonly -o "$BIN_DIR/platform-tui" .) ||
  { echo "error: the TUI did not build; use ./bootstrap/bootstrap.sh" >&2; exit 1; }
PLATFORM_ROOT="$ROOT" exec "$BIN_DIR/platform-tui" "$@"
