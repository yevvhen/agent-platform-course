#!/usr/bin/env bash
# Create a second WorkerPool, day2-pool, by copying the spec of the pool the Platform's kagent chart made.
# Why a copy: workerImage and the worker ServiceAccount are install-specific; copying avoids guessing them.
# Needs: kubectl, jq. Placement labels kagent.dev/worker-pool-{name,namespace} must name THIS pool
# (helm/kagent/templates/substrate-workerpool.yaml). The second pool schedules with no extra setup (observed 2026-12-11).
set -euo pipefail
NS="${NS:-kagent}"
SRC="${SRC:-kagent-default}"
DST="${DST:-day2-pool}"

kubectl get workerpools.ate.dev "$SRC" -n "$NS" -o json | jq --arg dst "$DST" --arg ns "$NS" '
  {apiVersion, kind,
   metadata: {name: $dst, namespace: $ns,
              labels: ((.metadata.labels // {}) + {"kagent.dev/worker-pool-name": $dst, "kagent.dev/worker-pool-namespace": $ns})},
   spec: (.spec | .replicas = 1)}' | kubectl apply -f -

kubectl get workerpools.ate.dev -n "$NS"
