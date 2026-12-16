#!/usr/bin/env bash
# Render harness-and-agent.yaml with the digest-pinned image and apply it.
# Usage:  IMAGE_REF=<registry>/day2-adk-byo@sha256:<64 hex> ./apply.sh       (IMAGE_REF is what build-push.sh printed)
# Optional: AGENT_NAME (default adk-go-byo; names the Harness and the Agent), MODEL_NAME (default: the model of the
#           Platform's ModelConfig default-model-config, read from the cluster), GATEWAY_URL, NS, WAIT (default 300s).
set -euo pipefail
: "${IMAGE_REF:?set IMAGE_REF to the digest-pinned reference printed by build-push.sh}"
case "$IMAGE_REF" in *@sha256:*) ;; *) echo "IMAGE_REF must be pinned by digest, not a tag" >&2; exit 1;; esac
HERE="$(cd "$(dirname "$0")" && pwd)"
NS="${NS:-kagent}"
GATEWAY_URL="${GATEWAY_URL:-http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1}"
AGENT_NAME="${AGENT_NAME:-adk-go-byo}"
# The model the Platform serves depends on the provider key given to bootstrap.sh; ask the cluster, not a constant.
MODEL_NAME="${MODEL_NAME:-$(kubectl get modelconfig default-model-config -n "$NS" -o jsonpath='{.spec.model}')}"
: "${MODEL_NAME:?no model: set MODEL_NAME, or check: kubectl get modelconfig default-model-config -n $NS}"
WAIT="${WAIT:-300s}"
GATEWAY_ORIGIN="$(printf %s "$GATEWAY_URL" | sed -E 's|^(https?://[^/]+).*|\1|')"   # the EgressPolicy grants an origin, not a path

sed -e "s|REPLACE_IMAGE_REF|$IMAGE_REF|" \
    -e "s|REPLACE_GATEWAY_URL|$GATEWAY_URL|" \
    -e "s|REPLACE_GATEWAY_ORIGIN|$GATEWAY_ORIGIN|" \
    -e "s|REPLACE_MODEL_NAME|$MODEL_NAME|" \
    -e "s|adk-go-byo|$AGENT_NAME|g" \
    "$HERE/harness-and-agent.yaml" | kubectl apply -n "$NS" -f -
kubectl wait --for=condition=Ready agent/"$AGENT_NAME" -n "$NS" --timeout="$WAIT"
kubectl get agent "$AGENT_NAME" -n "$NS" \
  -o jsonpath='{.status.latestSuccessfulRevision}{"  "}{.status.workloadImage}{"\n"}'
