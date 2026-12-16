#!/usr/bin/env bash
# Repairs two things a GitHub Codespace (Docker inside the dev container) does to a kind cluster.
# On a machine that has neither problem it changes nothing and prints nothing.
#
# 1. A default ACL without the execute bit on Docker's disk.
#    In a Codespace /var/lib/docker is a volume of the host's Docker, and it inherits a default ACL
#    "other::rw-" (read and write, no execute). kind keeps a node's /var in a Docker volume, so every
#    image layer the node unpacks gets a root directory that only root can enter:
#
#      drwxr-xr--+ .../io.containerd.snapshotter.v1.overlayfs/snapshots/89/fs
#
#    Containers that run as root still start, so the cluster looks half healthy (etcd, the API server,
#    kube-proxy Running), while every image that runs as another user fails at start:
#
#      exec: "/usr/bin/tini": stat /usr/bin/tini: permission denied
#      exec: "/coredns": stat /coredns: permission denied
#
#    With ArgoCD this shows as CrashLoopBackOff in the namespace argocd and a missing Secret
#    argocd-redis (the init container that writes it cannot start).
#    The fix removes the default ACLs, and gives the layers that exist already their execute bit back.
#
# 2. No way out of the kind network (Codespace only).
#    Docker sets the FORWARD policy to DROP and allows its own bridges. In a Codespace the legacy
#    iptables tables can hold such a DROP from another Docker, with no rule for the "kind" network:
#    image pulls then time out ("dial tcp: lookup ghcr.io ... i/o timeout"). The fix sets the legacy
#    FORWARD policy to ACCEPT. It is done only when CODESPACES=true.
#
# It needs root for both (sudo without a password, as in the dev container); without it, it says what
# to run. bootstrap.sh calls it before it creates the cluster and checks the nodes after.
#
#   ./bootstrap/docker-host-fix.sh                  # look, and repair what is wrong
#   ./bootstrap/docker-host-fix.sh verify [CLUSTER] # exit 1 when a node has image layers only root can enter
set -uo pipefail

SNAPSHOTS=/var/lib/containerd/io.containerd.snapshotter.v1.overlayfs/snapshots
ME="bootstrap/docker-host-fix.sh"
say() { echo "docker-host-fix: $*"; }
can_root() { [[ "$(id -u)" == 0 ]] || sudo -n true 2>/dev/null; }
as_root() { if [[ "$(id -u)" == 0 ]]; then "$@"; else sudo -n "$@"; fi; }

# strips_execute DIR: true when a new directory in DIR comes out without the execute bit for others,
# which is what a default ACL "other::rw-" does. It asks the file system itself, so it needs no ACL tools.
strips_execute() {
  local probe="$1/.docker-host-fix-probe-$$" mode
  as_root mkdir "$probe" 2>/dev/null || return 1
  mode="$(as_root stat -c %a "$probe" 2>/dev/null)"
  as_root rmdir "$probe" 2>/dev/null
  [[ -n "$mode" ]] && (( (8#$mode & 1) == 0 ))
}

fix_acl() {
  local root dir bad=""
  root="$(docker info --format '{{.DockerRootDir}}' 2>/dev/null)"
  [[ -n "$root" ]] || return 0                       # Docker is not running
  as_root test -d "$root/volumes" 2>/dev/null || return 0   # the daemon is not on this machine (Docker Desktop)
  for dir in "$root" "$root/volumes" /var/lib/containerd; do
    as_root test -d "$dir" 2>/dev/null && strips_execute "$dir" && bad+=" $dir"
  done
  [[ -n "$bad" ]] || return 0

  say "a default ACL takes the execute bit from new directories in:$bad"
  if ! command -v setfacl >/dev/null 2>&1 && command -v apt-get >/dev/null 2>&1; then
    say "installing the package acl (setfacl)"
    as_root apt-get update -qq >/dev/null 2>&1
    as_root env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq acl >/dev/null 2>&1
  fi
  command -v setfacl >/dev/null 2>&1 || { say "setfacl not found: install the package acl, then run $ME again" >&2; return 1; }

  say "removing the default ACLs (about a minute when Docker already holds many images)"
  for dir in $bad; do as_root setfacl -R -k "$dir" 2>/dev/null; done
  # Layers that the nodes unpacked before: their root directories get the bits back. Nothing else is
  # touched: the files inside a layer have the modes of their image, and a database volume keeps its own.
  as_root sh -c '
    n=0
    for d in "$1"/volumes/*/_data/lib/containerd/io.containerd.snapshotter.v1.overlayfs/snapshots/*/fs; do
      [ -d "$d" ] || continue
      chmod go+rx "$d" && n=$((n + 1))
    done
    echo "docker-host-fix: $n image layer(s) of existing kind nodes repaired"' sh "$root"
  for dir in $bad; do
    strips_execute "$dir" && { say "the default ACL is still on $dir" >&2; return 1; }
  done
  say "done: new image layers unpack with the right modes"
}

fix_egress() {
  [[ "${CODESPACES:-}" == true ]] || return 0
  command -v iptables-legacy >/dev/null 2>&1 || return 0
  as_root iptables-legacy -S FORWARD 2>/dev/null | grep -q '^-P FORWARD DROP' || return 0
  as_root iptables-legacy -P FORWARD ACCEPT && say "legacy iptables FORWARD policy was DROP (no way out of the kind network): set to ACCEPT"
}

apply() {
  [[ "$(uname -s)" == Linux ]] || return 0
  command -v docker >/dev/null 2>&1 || return 0
  can_root || return 0     # verify (below) still finds the problem and names this script
  fix_acl; local rc=$?
  fix_egress
  return $rc
}

# verify CLUSTER: no sudo needed, it looks inside the nodes.
verify() {
  local cluster="$1" node bad failed=0
  for node in $(docker ps --filter "label=io.x-k8s.kind.cluster=$cluster" --format '{{.Names}}' 2>/dev/null); do
    bad="$(docker exec "$node" sh -c "find $SNAPSHOTS -mindepth 2 -maxdepth 2 -name fs ! -perm -o+x 2>/dev/null | wc -l" 2>/dev/null | tr -d '[:space:]')"
    if [[ "${bad:-0}" != 0 ]]; then
      say "node $node: $bad image layer(s) that only root can enter; containers that run as another user fail with 'permission denied'" >&2
      failed=1
    fi
  done
  (( failed == 0 )) && return 0
  cat >&2 <<MSG
docker-host-fix: Docker's disk has a default ACL without the execute bit (usual in a GitHub Codespace).
  Repair it; the failing pods then start at their next restart:
    sudo course/platform/$ME
  If some still fail, delete the cluster (kind delete cluster --name $cluster) and install again.
MSG
  return 1
}

case "${1:-apply}" in
  verify) verify "${2:-${CLUSTER:-platform}}" ;;
  apply)  apply ;;
  *) echo "usage: $ME [verify [CLUSTER]]" >&2; exit 2 ;;
esac
