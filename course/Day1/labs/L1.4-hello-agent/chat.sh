#!/usr/bin/env bash
# Lab helper: waits for the Agent hello, creates a Session and sends two messages.
# The kagent CLI runs through the Platform's wrapper, which opens a port-forward to the kagent controller.
# Usage: ./chat.sh                 CLUSTER=<name> ./chat.sh   (default cluster: platform)
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
export CLUSTER="${CLUSTER:-platform}"
KAGENT="${KAGENT:-$HERE/../../../platform/bootstrap/kagent-cli.sh}"

kubectl --context "kind-$CLUSTER" wait --for=condition=Ready agent/hello -n kagent --timeout=600s   # Ready = the golden snapshot exists
SID="$("$KAGENT" agent session create --agent hello -o json | jq -r '.session.id // empty')"
[ -n "$SID" ] || { echo "no Session was created for the Agent hello" >&2; exit 1; }
echo "SESSION_ID=$SID"
"$KAGENT" agent invoke --session "$SID" --task "Hi! What are you?" --stream
"$KAGENT" agent invoke --session "$SID" --task "Remember the word 'pelican'." --stream
echo "Keep SESSION_ID=$SID for L1.5"
