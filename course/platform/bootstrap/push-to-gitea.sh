#!/usr/bin/env bash
# Pushes a snapshot of this working tree to the Gitea inside the cluster, as platform/platform, branch main.
# bootstrap.sh calls it; run it again after you change a file and ArgoCD syncs the change.
# The snapshot is one new commit each time (force push): Gitea here is a mirror of your working tree,
# not the place where history lives.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CLUSTER="${CLUSTER:-platform}"
CTX="kind-$CLUSTER"
k() { kubectl --context "$CTX" "$@"; }

user="$(k get secret gitea-admin -n gitea -o jsonpath='{.data.username}' | base64 -d)"
pass="$(k get secret gitea-admin -n gitea -o jsonpath='{.data.password}' | base64 -d)"
pod="$(k get pod -n gitea -l app=gitea --field-selector=status.phase=Running -o jsonpath='{.items[0].metadata.name}')"

work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
# Agent files committed in Gitea since the last push (by agent-builder, or by you in Gitea's UI) are
# copied into this working tree first: the push below replaces the repo with the working tree.
# Only components/agents/custom/ is taken, and only files added or changed after the last snapshot.
k exec -n gitea "$pod" -- env GIT_USER="$user" GIT_PASS="$pass" sh -c '
  rm -rf /tmp/current && git clone -q "http://$GIT_USER:$GIT_PASS@localhost:3000/$GIT_USER/platform.git" /tmp/current 2>/dev/null || exit 0
  cd /tmp/current && root="$(git rev-list --max-parents=0 HEAD | tail -n1)"
  files="$(git diff --name-only --diff-filter=AM "$root" HEAD -- components/agents/custom/)"
  [ -n "$files" ] && tar -cf - $files; cd / && rm -rf /tmp/current' > "$work/kept.tar" 2>/dev/null || true
if [ -s "$work/kept.tar" ]; then
  tar -C "$ROOT" -xf "$work/kept.tar" && echo "kept from Gitea: $(tar -tf "$work/kept.tar" | tr '\n' ' ')"
fi
mkdir "$work/src" && tar -C "$ROOT" --exclude .git --exclude bin --exclude .env -cf - . | tar -C "$work/src" -xf -
git -C "$work/src" init -q -b main
git -C "$work/src" add -A
git -C "$work/src" -c user.name=platform -c user.email=platform@localhost commit -q -m "platform snapshot"
git clone -q --bare "$work/src" "$work/snapshot.git"

k exec -n gitea "$pod" -- rm -rf /tmp/snapshot.git
tar -C "$work" -cf - snapshot.git | k exec -i -n gitea "$pod" -- tar -C /tmp -xf -
# The push runs inside the pod, against localhost: no port-forward and no credential on the host.
k exec -n gitea "$pod" -- env GIT_USER="$user" GIT_PASS="$pass" sh -c '
  git config --global --add safe.directory "*"
  git -C /tmp/snapshot.git push -q --force "http://$GIT_USER:$GIT_PASS@localhost:3000/$GIT_USER/platform.git" main
  rm -rf /tmp/snapshot.git'
echo "pushed the working tree to http://gitea.gitea.svc.cluster.local:3000/$user/platform.git (main)"
