#!/usr/bin/env bash
# Read-only: print the chain Agent -> Harness -> WorkerPool -> SandboxConfig and the Agent's revision status.
# Usage:  AGENT=assistant NS=kagent ./trace-agent.sh
# Every command here only reads.
set -euo pipefail
AGENT="${AGENT:-assistant}"
NS="${NS:-kagent}"
say() { printf '\n== %s\n' "$*"; }

say "1. Agent: conditions and revisions (status is owned by the controller)"
kubectl get agent "$AGENT" -n "$NS"
kubectl get agent "$AGENT" -n "$NS" -o jsonpath='{range .status.conditions[*]}{.type}={.status} ({.reason}){"\n"}{end}'
kubectl get agent "$AGENT" -n "$NS" -o jsonpath='desiredRevision={.status.desiredRevision}{"\n"}latestSuccessfulRevision={.status.latestSuccessfulRevision}{"\n"}workloadImage={.status.workloadImage}{"\n"}warnings={.status.warnings}{"\n"}'

HARNESS="$(kubectl get agent "$AGENT" -n "$NS" -o jsonpath='{.spec.harnessRef.name}')"
say "2. Harness $HARNESS (runtime variant, workload override, WorkerPool ref, snapshot location)"
kubectl get harness "$HARNESS" -n "$NS" -o yaml | sed -n '/^spec:/,$p'

POOL="$(kubectl get harness "$HARNESS" -n "$NS" -o jsonpath='{.spec.substrate.workerPoolRef.name}')"
say "3. WorkerPool $POOL (ate.dev/v1): sandbox class and resolved SandboxConfig"
kubectl get workerpools.ate.dev "$POOL" -n "$NS"
kubectl get workerpools.ate.dev "$POOL" -n "$NS" -o jsonpath='{range .status.sandboxClasses[*]}class={.name} configRef={.configRef.name}{"\n"}{end}'

say "4. SandboxConfig objects (cluster-scoped)"
kubectl get sandboxconfigs.ate.dev

say "5. Substrate control plane pods (ate-system)"
kubectl get pods -n ate-system
