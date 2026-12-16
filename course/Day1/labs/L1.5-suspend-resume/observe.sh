#!/usr/bin/env bash
# Lab helper (read-only): every 3 s prints the time and the Substrate Actor behind one Session.
# The Actor of a Session is named session-<SESSION_ID>. Stop with Ctrl-C.
# Usage: ./observe.sh SESSION_ID        CLUSTER=<name> ./observe.sh SESSION_ID   (default cluster: platform)
set -u
SID="${1:?usage: observe.sh SESSION_ID}"
CTX="kind-${CLUSTER:-platform}"
while true; do
  printf '%s  ' "$(date +%H:%M:%S)"
  kubectl ate get actors -a kagent --context "$CTX" 2>/dev/null | awk -v a="session-$SID" '$2 == a {print $4, "worker:", $5}' | grep . || echo "no Actor yet"
  sleep 3
done
