#!/usr/bin/env bash
# Build the BYO image and push it to a registry; print the digest-pinned reference.
# Usage:  KAGENT_SRC=$HOME/src/kagent-v1.0.1 ./build-push.sh
#         REGISTRY=<host:port you push to> PULL_REGISTRY=<name the atelet pulls, e.g. a Service ClusterIP> KAGENT_SRC=... ./build-push.sh
# Needs: docker with buildx and a registry you can push to.
#
# Ran with a push on 2026-12-11 against a throwaway registry in the cluster (REGISTRY=localhost:30500 through a
# port-forward, PULL_REGISTRY=<the registry Service ClusterIP>): about 4 min for linux/arm64.
#
# Two names for one registry (observed 2026-12-07): the Substrate atelet pulls the image itself, from inside its own
# pod, so "localhost" there is the atelet pod, not the node. REGISTRY is the name you PUSH to (reachable from your
# host); PULL_REGISTRY is the name the atelet PULLS from (reachable from the atelet pod). The digest is the same.
# The atelet speaks plain http only to localhost and RFC 1918 addresses (a Service ClusterIP qualifies, a
# *.svc.cluster.local name does not). The IMAGE_REF printed at the end uses PULL_REGISTRY.
set -euo pipefail

: "${KAGENT_SRC:?set KAGENT_SRC to a checkout of kagent tag v1.0.1}"
: "${REGISTRY:?set REGISTRY to the registry you push to (host side); the Platform has none}"
PULL_REGISTRY="${PULL_REGISTRY:-$REGISTRY}"            # where the atelet pulls the same image (cluster side)
IMAGE="${IMAGE:-day2-adk-byo}"
TAG="${TAG:-l2-3}"          # a tag is only a handle for the push; the Harness uses the digest
HERE="$(cd "$(dirname "$0")" && pwd)"

# The checkout must be the tag the controller runs. A mismatch breaks bootstrap at runtime.
git -C "$KAGENT_SRC" describe --tags --exact-match 2>/dev/null | grep -qx 'v1.0.1' \
  || { echo "KAGENT_SRC is not at tag v1.0.1" >&2; exit 1; }

# Layout expected by go.mod's replace directive, only needed for a local 'go build'.
[ -e "$HERE/../_kagent" ] || ln -s "$KAGENT_SRC" "$HERE/../_kagent"

# kind nodes on Apple silicon are arm64; on x86 Linux they are amd64. Match the node architecture.
PLATFORM="${PLATFORM:-linux/$(docker info --format '{{.Architecture}}' | sed 's/x86_64/amd64/;s/aarch64/arm64/')}"

docker buildx build \
  --build-context "kagent=$KAGENT_SRC" \
  --platform "$PLATFORM" \
  --tag "$REGISTRY/$IMAGE:$TAG" \
  --push \
  "$HERE"

# The digest the Harness must carry. 'imagetools inspect' reads it from the registry.
DIGEST="$(docker buildx imagetools inspect "$REGISTRY/$IMAGE:$TAG" --format '{{json .Manifest}}' | sed -n 's/.*"digest": *"\(sha256:[a-f0-9]\{64\}\)".*/\1/p' | head -1)"
[ -n "$DIGEST" ] || { echo "could not read digest" >&2; exit 1; }
echo "IMAGE_REF=$PULL_REGISTRY/$IMAGE@$DIGEST"
