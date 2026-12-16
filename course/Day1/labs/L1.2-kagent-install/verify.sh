#!/usr/bin/env bash
# Lab helper (read-only): shows what the Simple install created.
# Usage: ./verify.sh          CLUSTER=<name> ./verify.sh   (default cluster: simple)
set -u
k() { kubectl --context "kind-${CLUSTER:-simple}" "$@"; }
echo "--- pods ate-system ---";   k get pods -n ate-system
echo "--- pods kagent ---";       k get pods -n kagent
echo "--- WorkerPool ---";        k get workerpools -n kagent
echo "--- Harnesses ---";         k get harnesses -n kagent
echo "--- ModelConfig ---";       k get modelconfigs -n kagent
echo "--- ArgoCD, CloudNativePG, Keycloak, agentgateway, Langfuse (expect none) ---"
k get ns argocd cnpg-system keycloak agentgateway-system langfuse 2>&1 | sed 's/^/  /'
