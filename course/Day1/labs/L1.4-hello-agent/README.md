# L1.4 — Hello `Agent` through the gateway

Ukrainian: [README.uk.md](README.uk.md). Needs: [L1.1](../L1.1-kind-cluster/README.md).

## Goal

Create an `Agent` that runs as a Substrate Actor in a gVisor sandbox, chat with it, and find the conversation as a trace in Langfuse.

## What you touch

- `Agent` `hello`: `spec.template.inline` is the behaviour (model, prompt). `spec.harnessRef: kagent-default` is the runtime, owned by the Platform. The Harness is a separate object, not part of the Agent.
- `ModelConfig` `default-model-config`: installed by the Platform. It calls agentgateway with a virtual key ([L1.3](../L1.3-agentgateway/README.md)).
- The compile pipeline: Agent → template + Harness → revision → ActorTemplate → golden snapshot. `Ready` means the golden snapshot exists, so a new Session starts from it and does not boot a runtime.

## Steps

1. Read [hello.yaml](hello.yaml) and apply it:
   ```bash
   kubectl --context kind-platform apply -f hello.yaml
   kubectl --context kind-platform get agent hello -n kagent -w      # until READY is True
   ```
2. Chat from the terminal:
   ```bash
   ./chat.sh
   ```
   It creates a Session and sends two messages. Keep the `SESSION_ID` it prints: L1.5 needs it.
   One message at a time, from `course/platform`: `task chat TASK="Hi"`, then `task chat SESSION=<id> TASK="..."`.
3. Chat from the UI: `http://kagent.localhost:8080`, open the Agent `hello`, start a chat.
4. Look at what runs your Session:
   ```bash
   kubectl ate get actors -a kagent --context kind-platform
   ```
   The Actor `session-<SESSION_ID>` uses the template `kagent/hello-<revision>`.
5. Open `http://langfuse.localhost:8080`, sign in with the button **Keycloak**, and find the session with your `SESSION_ID`. One chat turn is one trace with spans from three services: `kagent-controller`, `hello` (the agent runtime) and `agentgateway-proxy` (the model call).

## Expected output

```
agent.api.kagent.dev/hello created
agent.api.kagent.dev/hello condition met
SESSION_ID=01a266dd-6c65-702d-b1e7-40d63f459ccc
I'm the Day 1 "hello" agent — a minimal setup for testing that things work. How can I help you today?
Noted — I'll remember the word "pelican." What would you like to do next?
Keep SESSION_ID=01a266dd-6c65-702d-b1e7-40d63f459ccc for L1.5
```

The words of the answers depend on your model. The Agent became `Ready` in under half a minute when the worker image was already on the node; the first Agent on a new cluster takes longer.

## Checkpoint

The Agent answers in the terminal, and Langfuse shows the trace of that Session with a span from `agentgateway-proxy`: the model call went through the gateway.

## Troubleshooting

| Symptom | Fix |
|---|---|
| The Agent never becomes `Ready` | `kubectl --context kind-platform describe agent hello -n kagent` and read the conditions `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`. Do the Harness `kagent-default` and `default-model-config` exist? |
| `error: no kagent CLI` or a version error | [L1.0](../L1.0-tools/README.md): the CLI must be `1.0.1` |
| The turn fails with an error from the provider | The provider key or the model is wrong: run `../L1.3-agentgateway/test.sh` and read its troubleshooting |
| A second chat waits | The WorkerPool has one worker, and one worker runs one Actor at a time. `WORKERS=3 task up` adds workers |
| No trace in Langfuse | Traces arrive in batches; wait ten seconds and reload |

## Cleanup

Keep the Agent for L1.5. Later: `kubectl --context kind-platform delete agent hello -n kagent`.
