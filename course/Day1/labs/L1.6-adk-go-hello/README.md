# L1.6 — The same agent in ADK Go (optional)

Ukrainian: [README.uk.md](README.uk.md). Needs: [L1.1](../L1.1-kind-cluster/README.md), Go `1.27.5` or newer. No later Day depends on this lab.

## Goal

Write the hello agent as code with ADK Go (`google.golang.org/adk/v2 v2.9.1`) and run it on your machine against the Platform's gateway: a model, a prompt, one tool, and no provider key in the process.

## Why

`Agent` YAML covers the common case. When you need code (your own tools, workflow graphs, your own runtime) you write it with ADK Go, and on Day 2 you run that code on the Platform as a `byo` Harness. kagent's own runtime is built on the same ADK.

## Steps

1. Read [main.go](main.go): `openaimodel.ClientConfig.BaseURL` points the OpenAI client at the gateway, and `functiontool.New` turns a Go function into a tool.
2. Make the gateway reachable from your machine and take a virtual key ([L1.3](../L1.3-agentgateway/README.md)):
   ```bash
   kubectl --context kind-platform port-forward -n agentgateway-system svc/agentgateway-proxy 8081:80 &
   export OPENAI_BASE_URL=http://127.0.0.1:8081/v1
   export OPENAI_API_KEY="$(kubectl --context kind-platform get secret agentgateway-virtual-keys -n kagent -o jsonpath='{.data.default}' | base64 -d)"
   export OPENAI_MODEL="$(kubectl --context kind-platform get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}')"
   ```
   `OPENAI_API_KEY` is only the name the OpenAI client reads. The value is the gateway's virtual key, not a provider key.
3. Run it and ask about a cluster:
   ```bash
   go run . console
   ```
   Type `Tell me about the cluster named kagent`. Leave with Ctrl-D.
4. Stop the port-forward: `kill %1`.
5. Compare with L1.4: what did the `Agent` object give you that this program does not have? (A Session with history, a snapshot, a sandbox, a trace linked to the Session.)

## Expected output

```
User -> Tell me about the cluster named kagent
Agent -> The cluster **kagent** has 1 control-plane node, is a kind cluster, and uses gVisor workers.
```

The facts in the answer come from the tool `describe_cluster`, not from the model.

## Checkpoint

The console answers with the text of `describe_cluster`, and you exported no provider key.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `set OPENAI_BASE_URL ...` or `set OPENAI_MODEL ...` | Export the variables of step 2 in the same terminal |
| HTTP 401 | `OPENAI_API_KEY` is empty or is not a virtual key of this cluster; repeat step 2 |
| `connection refused` | The port-forward of step 2 is not running |
| `go: go.mod requires go >= 1.27.5` | Install Go `1.27.5` or newer ([L1.0](../L1.0-tools/README.md)) |
