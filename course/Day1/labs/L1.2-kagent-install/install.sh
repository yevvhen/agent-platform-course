#!/usr/bin/env bash
# Lab helper: the Simple install on its own kind cluster. "kagent install" puts kagent, Agent Substrate and
# a bundled PostgreSQL on it, and nothing else of the Platform.
# Usage: ANTHROPIC_API_KEY=... ./install.sh          CLUSTER=<name> ./install.sh   (default cluster: simple)
# The key is read from your shell and is never written to a file by this script.
set -euo pipefail
: "${ANTHROPIC_API_KEY:?export ANTHROPIC_API_KEY first}"
HERE="$(cd "$(dirname "$0")" && pwd)"
LOCK="$HERE/../../../platform/platform-lock.json"
CLUSTER="${CLUSTER:-simple}"
want="$(jq -er .kagentCli.version "$LOCK")"; want="${want#v}"

kagent version --client 2>/dev/null | grep -q "\"kagent_version\":\"$want\"" ||
  { echo "the kagent CLI $want is needed: course/platform/bootstrap/install-kagent-cli.sh" >&2; exit 1; }

kind create cluster --name "$CLUSTER" --image "$(jq -er .kind.nodeImage "$LOCK")" --wait 180s
# gVisor pod-to-pod traffic needs proxy ARP, and kind does not set it.
for node in $(kind get nodes --name "$CLUSTER"); do docker exec "$node" sysctl -w net.ipv4.conf.all.proxy_arp=1; done

kubectl config use-context "kind-$CLUSTER"   # kagent install acts on the current context
kagent install --provider Anthropic --timeout 20m
