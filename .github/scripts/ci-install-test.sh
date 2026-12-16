#!/usr/bin/env bash
# What the workflow platform-install runs in every job: the Day 1 install test on a new kind cluster,
# then, when it failed, the state of the cluster in the job log. The flavour comes from the environment,
# as for a learner: OBSERVABILITY_PROVIDER, ISTIO, INGRESS_TLS (see course/platform/bootstrap/bootstrap.sh).
#
#   .github/scripts/ci-install-test.sh
#
# Evidence that is safe to keep goes to $WORK/public (the ledger, the Application and pod lists, the
# bootstrap log); the workflow uploads only that folder.
set -uo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../.."
export PATH="$HOME/.local/bin:$(go env GOPATH 2>/dev/null)/bin:$PATH"
export CLUSTER="${CLUSTER:-platform-e2e}" KEEP_CLUSTER=1
export WORK="${WORK:-$PWD/.ci-evidence}" SYNC_TIMEOUT_S="${SYNC_TIMEOUT_S:-2400}" AGENT_READY_TIMEOUT_S="${AGENT_READY_TIMEOUT_S:-1200}"
k() { kubectl --context "kind-$CLUSTER" "$@"; }
group() { echo "::group::$1"; shift; "$@" 2>&1; echo "::endgroup::"; }

echo "machine: $(nproc) CPUs, $(free -g | awk '/^Mem:/ {print $2}') GiB memory, $(df -h / | awk 'NR==2 {print $4}') free on /"
echo "docker: $(docker info --format '{{.ServerVersion}}, data in {{.DockerRootDir}}, {{.Driver}}' 2>&1), $(df -h "$(docker info --format '{{.DockerRootDir}}' 2>/dev/null)" 2>/dev/null | awk 'NR==2 {print $4 " free there"}')"
echo "flavour: OBSERVABILITY_PROVIDER=${OBSERVABILITY_PROVIDER:-phoenix} ISTIO=${ISTIO:-false} INGRESS_TLS=${INGRESS_TLS:-false}"

course/Day1/labs/e2e/test-day1-install.sh
rc=$?

mkdir -p "$WORK/public"
for f in results.txt preflight.txt applications.txt pods.txt bootstrap.log; do
  [[ -f "$WORK/$f" ]] && cp "$WORK/$f" "$WORK/public/"
done
if [[ -n "${GITHUB_STEP_SUMMARY:-}" && -f "$WORK/results.txt" ]]; then
  {
    echo "### ${FLAVOUR:-install}: PASS $(grep -c '^PASS' "$WORK/results.txt"), FAIL $(grep -c '^FAIL' "$WORK/results.txt"), SKIP $(grep -c '^SKIP' "$WORK/results.txt")"
    echo; echo '```'; grep -E '^(FAIL|SKIP|WARN|INFO)' "$WORK/results.txt" | cut -c1-400; echo '```'
  } >> "$GITHUB_STEP_SUMMARY"
fi

if (( rc != 0 )); then
  group "bootstrap log (last 40 lines)" tail -n 40 "$WORK/bootstrap.log"
  group "Applications" k get applications -n argocd
  group "pods that are not Running or Completed" bash -c "kubectl --context kind-$CLUSTER get pods -A -o wide | grep -v -E ' (Running|Completed) '"
  group "warning events (last 60)" bash -c "kubectl --context kind-$CLUSTER get events -A --field-selector type=Warning --sort-by=.lastTimestamp | tail -n 60 | cut -c1-400"
  group "node" bash -c "for n in \$(kind get nodes --name $CLUSTER); do docker exec \$n df -h /; docker stats --no-stream --format '{{.Name}} {{.MemUsage}} {{.CPUPerc}}' \$n; done; free -m; df -h /"
fi
exit $rc
