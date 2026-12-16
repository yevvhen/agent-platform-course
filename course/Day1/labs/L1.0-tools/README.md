# L1.0 — Tools

Ukrainian: [README.uk.md](README.uk.md). What to install and how: [PREREQUISITES](../../PREREQUISITES.md).

## Goal

Docker runs, and every tool the Platform and the labs need is at its pinned version. One read-only script checks it.

## Steps

1. Install the tools listed in [PREREQUISITES](../../PREREQUISITES.md).
2. Run the check. It installs nothing:
   ```bash
   ./check-tools.sh          # the same from the repository root or course/platform: task tools
   ```

## Expected output

```
--- needed by the Production install ---
docker      ok   Docker version 29.10.1, build c48360f51c
kind        ok   kind v0.33.0 go1.27.1 darwin/arm64
kubectl     ok   Client Version: v1.37.4
git         ok   git version 2.56.1
jq          ok   jq-1.8.2
curl        ok   curl 8.7.1 ...
--- needed for the labs ---
go          ok   go version go1.27.5 darwin/arm64
kubectl-ate ok   /Users/<you>/.local/bin/kubectl-ate
kagent      ok   {"build_date":"2026-11-12","git_commit":"558e3d7","kagent_version":"1.0.1"}
--- optional ---
task        ok   3.55.0
helm        ok   v4.3.3+gcd79a89
target: kind v0.33.0 | kubectl v1.37.x | go >= 1.27.5 | kubectl-ate v1.0.1 | kagent v1.0.1 | task v3.54.0
port     8080 on 127.0.0.1 is free
```

- `kagent` must print `1.0.1`. An older CLI cannot talk to this Platform; the script then prints `WRONG VERSION` and exits non-zero.
- `go` must be `1.27.5` or newer: the agents of this course are written in Go with ADK.
- `task` and `helm` are optional. No lab needs `helm`: ArgoCD renders the charts.
- Port `8080` must be free before L1.1. After L1.1 the script says the port is in use, and that is correct.

## Checkpoint

The output of `./check-tools.sh` has no `MISSING`, no `WRONG VERSION` and no `TOO OLD` line, and its exit code is `0`.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `kagent  WRONG VERSION` | An older kagent CLI is first on your `PATH`. Run `course/platform/bootstrap/install-kagent-cli.sh` (it installs to `~/.local/bin`) and put `~/.local/bin` before the folder of the old one, or remove the old one |
| `kubectl-ate  MISSING` | `course/platform/bootstrap/install-kubectl-ate.sh`, then check that `~/.local/bin` is on your `PATH` |
| `docker   daemon is NOT running` | Start Docker Desktop, or `systemctl start docker` |
| `port 8080 ... is in use` before L1.1 | `lsof -iTCP:8080 -sTCP:LISTEN` shows the process; stop it |
