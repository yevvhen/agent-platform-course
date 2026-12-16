# Day 1 labs

Ukrainian: [README.uk.md](README.uk.md). Lecture: [../Lecture.md](../Lecture.md). Before the session: [PREREQUISITES](../PREREQUISITES.md).

Day 1 installs the whole **Platform** with the ArgoCD **Production install** from your **Platform repo**, and runs a first Agent on it. Days 2 to 4 install nothing more.

Pins: kagent `v1.0.1`, Agent Substrate fork `kagent-dev/substrate v1.0.1`, agentgateway `v1.8.1`, kind `v0.33.0` with node `v1.37.0`, ArgoCD `v3.6.4`. Every version is in [`course/platform/platform-lock.json`](../../platform/platform-lock.json).

## Labs

| Lab | What you do | Needs | Files |
|---|---|---|---|
| [L1.0 tools](L1.0-tools/README.md) | check that every tool is installed at its pinned version | [PREREQUISITES](../PREREQUISITES.md) | `check-tools.sh` |
| [L1.1 Production install](L1.1-kind-cluster/README.md) | one command creates the cluster and starts ArgoCD; watch the sync waves, sign in once, change Git and watch the sync | L1.0, one provider key | the Platform repo, [`course/platform/`](../../platform/README.md) |
| [L1.2 Simple install](L1.2-kagent-install/README.md) | `kagent install` on its own cluster: the fallback when the Production install does not finish | L1.0, an Anthropic key | `install.sh`, `verify.sh` |
| [L1.3 agentgateway](L1.3-agentgateway/README.md) | read the gateway objects; call the gateway without a key and with a virtual key | L1.1 | `test.sh` |
| [L1.4 hello agent](L1.4-hello-agent/README.md) | create an Agent, chat with it, find its trace in Langfuse | L1.1 | `hello.yaml`, `chat.sh` |
| [L1.5 suspend and resume](L1.5-suspend-resume/README.md) | watch the Actor behind your Session being suspended and resumed | L1.4 | `observe.sh` |
| [L1.6 ADK Go hello](L1.6-adk-go-hello/README.md) | optional: the same agent as Go code, through the same gateway | L1.1, Go | `main.go`, `go.mod` |

Every command in the labs names the kubectl context `kind-platform`. The lab scripts take another cluster name from `CLUSTER=<name>`.

## The install test

One script checks everything L1.1, L1.3 and L1.4 expect and prints one line per checkpoint (`PASS`, `FAIL`, `SKIP`, `INFO`). It exits non-zero on any `FAIL`.

```bash
cd course/Day1/labs/e2e
CLUSTER=platform REUSE=1 ./test-day1-install.sh     # check the Platform you built in L1.1 (the same as: task test)
./test-day1-install.sh                              # a new cluster "platform-e2e", deleted at the end; needs port 8080 free
```

## If a lab fails

| Lab | Do this |
|---|---|
| L1.0 | Install the missing tool from [PREREQUISITES](../PREREQUISITES.md) and run the check again |
| L1.1 | Use the troubleshooting table of L1.1 for ten minutes. Then do L1.2: the Simple install gives you a working kagent for L1.4 and L1.5. Build the Production install again before Day 3 |
| L1.3 | It only reads and calls the gateway; go on with L1.4 |
| L1.4 | L1.5 needs a Session of any Agent. The Platform installs one Agent itself: from `course/platform`, `task chat AGENT=agent-builder TASK="Hi"` prints a Session id |
| L1.6 | Optional; Day 2 starts from a working L1.4 |

## Cleanup

- `kind delete cluster --name platform` (or `task down`) removes the Platform with its databases, the realm and the Gitea repository.
- `kind delete cluster --name simple` removes the Simple install.
- Unset the provider key in shells you no longer need.
