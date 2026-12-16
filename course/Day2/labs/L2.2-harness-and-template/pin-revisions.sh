#!/usr/bin/env bash
# Show that Sessions stay pinned to the revision they were created on after the AgentTemplate is edited.
# Usage:  ./pin-revisions.sh        (needs kubectl, jq and the kagent CLI v1.0.1; both Agents Ready)
#         KAGENT=../../../platform/bootstrap/kagent-cli.sh ./pin-revisions.sh
# The kagent controller has no address outside the cluster. KAGENT names the command that reaches it:
# the Platform's wrapper (it opens a port-forward for each call), or a plain "kagent" when you keep
# your own port-forward and have set --api-url / --gateway-url in its config.
# The script can be run again: it reads the marker now in the template and switches to the other one,
# and it puts the first marker back when it ends, also after an error.
# The Session JSON field is preparedRevision (proto Session.prepared_revision).
set -euo pipefail
NS="${NS:-kagent}"
KAGENT="${KAGENT:-kagent}"
TEMPLATE="${TEMPLATE:-support-persona}"
TIMEOUT="${TIMEOUT:-300}"     # seconds to wait for the new revisions

rev() { kubectl get agent "$1" -n "$NS" -o jsonpath='{.status.latestSuccessfulRevision}'; }
sess_rev() { "$KAGENT" agent session get "$1" -n "$NS" --output-format json | jq -r '.session.preparedRevision'; }
new_session() { "$KAGENT" agent session create --agent "$1" -n "$NS" --output-format json | jq -r '.session.id'; }
prompt_with() { printf 'You are a support assistant. Reply in at most two sentences and end every reply with "[%s]".\n' "$1"; }
set_marker() {
  kubectl patch agenttemplate "$TEMPLATE" -n "$NS" --type merge \
    -p "$(jq -n --arg p "$(prompt_with "$1")" '{spec:{systemPrompt:$p}}')" >/dev/null
}

kubectl wait --for=condition=Ready agent/support-a agent/support-b -n "$NS" --timeout=120s >/dev/null

NOW="$(kubectl get agenttemplate "$TEMPLATE" -n "$NS" -o jsonpath='{.spec.systemPrompt}')"
case "$NOW" in *'[v2]'*) FROM=v2; TO=v1 ;; *) FROM=v1; TO=v2 ;; esac
trap 'set_marker "$FROM" || true; echo "template marker put back to [$FROM]"' EXIT

OLD_A="$(rev support-a)"; OLD_B="$(rev support-b)"
echo "== before the edit (template marker [$FROM])"
echo "support-a latestSuccessfulRevision: $OLD_A"
echo "support-b latestSuccessfulRevision: $OLD_B"
S1="$(new_session support-a)"
[ -n "$S1" ] && [ "$S1" != null ] || { echo "error: no Session id from '$KAGENT agent session create'" >&2; exit 1; }
S1_BEFORE="$(sess_rev "$S1")"
echo "session S1 ($S1) preparedRevision: $S1_BEFORE"

echo "== edit the shared AgentTemplate (prompt marker [$FROM] -> [$TO])"
set_marker "$TO"

echo "== wait for a new revision on BOTH Agents (a golden snapshot each; up to ${TIMEOUT}s)"
deadline=$(( $(date +%s) + TIMEOUT ))
until [ "$(rev support-a)" != "$OLD_A" ] && [ "$(rev support-b)" != "$OLD_B" ]; do
  if [ "$(date +%s)" -ge "$deadline" ]; then
    echo "error: no new revision on both Agents after ${TIMEOUT}s" >&2
    kubectl get agent support-a support-b -n "$NS" \
      -o custom-columns='NAME:.metadata.name,LATEST:.status.latestSuccessfulRevision,DESIRED:.status.desiredRevision' >&2
    exit 1
  fi
  sleep 5
done
echo "support-a latestSuccessfulRevision: $(rev support-a)"
echo "support-b latestSuccessfulRevision: $(rev support-b)"

echo "== S1 is still pinned; a new session S2 gets the new revision"
S1_AFTER="$(sess_rev "$S1")"
S2="$(new_session support-a)"
S2_REV="$(sess_rev "$S2")"
echo "S1 ($S1) preparedRevision: $S1_AFTER"
echo "S2 ($S2) preparedRevision: $S2_REV"
if [ "$S1_AFTER" = "$S1_BEFORE" ] && [ "$S2_REV" != "$S1_AFTER" ]; then
  echo "RESULT: pinned. S1 kept its revision, S2 got the new one."
else
  echo "RESULT: NOT as expected. S1 before=$S1_BEFORE after=$S1_AFTER, S2=$S2_REV" >&2
  exit 1
fi
echo "Now ask both: $KAGENT agent invoke --session <ID> --task 'say hi' -n $NS   (expect [$FROM] on S1, [$TO] on S2)"
echo "Both Sessions keep their revisions after the marker is put back; a third Session would get a third revision."
