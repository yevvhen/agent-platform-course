#!/usr/bin/env bash
# Runs at every start of the dev container (a Codespace stops when idle).
#  1. Raise the inotify limits: a kind node with the whole Platform runs out of them at the defaults
#     ("too many open files" in pod logs).
#  2. Repair Docker's disk when it carries the Codespace ACL that stops containers which are not root
#     (course/platform/bootstrap/docker-host-fix.sh; it does nothing when the disk is fine).
#  3. Start the kind node again if a stopped Codespace left it stopped, and set proxy ARP on it again
#     (bootstrap.sh sets it once; a restarted node loses it, and gVisor pod-to-pod traffic needs it).
set -uo pipefail
sudo sysctl -q -w fs.inotify.max_user_watches=524288 fs.inotify.max_user_instances=512 || true

for _ in $(seq 1 30); do docker info >/dev/null 2>&1 && break; sleep 1; done
docker info >/dev/null 2>&1 || { echo "Docker is not running yet; start the cluster later with: docker start \$(docker ps -aq --filter label=io.x-k8s.kind.cluster)"; exit 0; }

"$(dirname "${BASH_SOURCE[0]}")/../course/platform/bootstrap/docker-host-fix.sh" || true

for node in $(docker ps -a --filter label=io.x-k8s.kind.cluster --filter status=exited --format '{{.Names}}'); do
  echo "starting kind node $node"
  docker start "$node" >/dev/null
done
for node in $(docker ps --filter label=io.x-k8s.kind.cluster --format '{{.Names}}'); do
  docker exec "$node" sysctl -q -w net.ipv4.conf.all.proxy_arp=1 || true
done
exit 0
