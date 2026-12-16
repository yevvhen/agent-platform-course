#!/usr/bin/env bash
# Runs once, when the dev container is created: installs the course tools at fixed versions.
#   course pins (course/platform/platform-lock.json): Task, kind, kubectl-ate, kagent CLI
#   arkade (https://github.com/alexellis/arkade), checksum checked: kubectl, helm, k9s, yq, stern
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

ARKADE_VERSION=0.12.1
ARKADE_SHA256_amd64=05234af9169844c90ac26d2eb69b1ea07f2fb665570d6ce0a1e44d26a4cc751a
ARKADE_SHA256_arm64=c44250cf82d2bc5db27916c2d26d2ba673fd8f6cd94420a189df7a3e3df75c99
TASK_VERSION=v3.54.0
TOOLS="kubectl@v1.37.0 helm@v4.3.3 k9s@v0.60.0 yq@v4.54.3 stern@v1.35.0"
BIN="$HOME/.local/bin"
mkdir -p "$BIN"
export PATH="$BIN:$(go env GOPATH)/bin:$PATH"

case "$(uname -m)" in
  x86_64|amd64) arch=amd64; asset=arkade ;;
  arm64|aarch64) arch=arm64; asset=arkade-arm64 ;;
  *) echo "error: unsupported architecture $(uname -m)" >&2; exit 1 ;;
esac

echo "--- jq"
command -v jq >/dev/null || { sudo apt-get update -qq && sudo apt-get install -y -qq jq; }

echo "--- arkade $ARKADE_VERSION"
tmp="$(mktemp)"; trap 'rm -f "$tmp"' EXIT
curl -fsSL --retry 3 -o "$tmp" "https://github.com/alexellis/arkade/releases/download/$ARKADE_VERSION/$asset"
want="ARKADE_SHA256_$arch"
echo "${!want}  $tmp" | sha256sum -c --quiet -
install -m 0755 "$tmp" "$BIN/arkade"

for t in $TOOLS; do
  echo "--- ${t%@*} ${t#*@}"
  arkade get "${t%@*}" --version "${t#*@}" --path "$BIN" --quiet
done

echo "--- Task $TASK_VERSION, then the course pins"
go install "github.com/go-task/task/v3/cmd/task@$TASK_VERSION"
(cd course/platform && task install-kind kubectl-ate install-kagent)

echo "--- Docker's disk (the Codespace ACL, see course/platform/bootstrap/docker-host-fix.sh)"
for _ in $(seq 1 30); do docker info >/dev/null 2>&1 && break; sleep 1; done
course/platform/bootstrap/docker-host-fix.sh || true

echo "--- check"
course/Day1/labs/L1.0-tools/check-tools.sh || echo "Some checks failed: see the lines above."
cat <<'EOF'

Next:
  task up        # create the kind cluster and install the Platform (provider key from your Codespaces secrets)
  task status    # until every Application is Synced and Healthy
  task urls password
Open the UIs on your machine at http://<name>.localhost:8080: VS Code desktop forwards port 8080,
or run on your machine: gh codespace ports forward 8080:8080
EOF
