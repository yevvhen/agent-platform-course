#!/usr/bin/env bash
# Lab helper: calls the Platform's gateway from your machine, without a key and with a virtual key.
# Usage: ./test.sh          CLUSTER=<name> ./test.sh   (default cluster: platform)
# It opens a port-forward to both listeners for the length of the run and closes it at the end.
set -euo pipefail
CTX="kind-${CLUSTER:-platform}"
LLM=18480; MCP=18481
kubectl --context "$CTX" port-forward -n agentgateway-system svc/agentgateway-proxy "$LLM:80" "$MCP:8080" >/dev/null 2>&1 &
PF=$!; trap 'kill $PF 2>/dev/null' EXIT; sleep 3

MODEL="$(kubectl --context "$CTX" get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}')"
KEY="$(kubectl --context "$CTX" get secret agentgateway-virtual-keys -n kagent -o jsonpath='{.data.default}' | base64 -d)"

echo "1. models, no key:        HTTP $(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:$LLM/v1/models")   (expect 401)"
echo "2. MCP, no key:           HTTP $(curl -s -o /dev/null -w '%{http_code}' -X POST "http://127.0.0.1:$MCP/mcp/kagent-tools")   (expect 401)"
echo "3. models, virtual key:   $(curl -s "http://127.0.0.1:$LLM/v1/models" -H "Authorization: Bearer $KEY" | jq '.data | length') model names"
echo "4. chat, virtual key, model $MODEL:"
curl -sS "http://127.0.0.1:$LLM/v1/chat/completions" -H "Authorization: Bearer $KEY" -H 'content-type: application/json' \
  -d "{\"model\":\"$MODEL\",\"messages\":[{\"role\":\"user\",\"content\":\"Say hello in five words.\"}]}" \
  | jq -r '.choices[0].message.content // .'
