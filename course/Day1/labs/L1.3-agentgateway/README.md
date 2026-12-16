# L1.3 — agentgateway: one door for every model and MCP server

Ukrainian: [README.uk.md](README.uk.md). Needs: [L1.1](../L1.1-kind-cluster/README.md).

## Goal

See where the provider key lives, what an agent holds instead, and that the gateway refuses a call without a key it issued.

## What the Platform installed

One Gateway, `agentgateway-proxy` in `agentgateway-system`, stands between the agents and everything they call. It has two listeners:

| Listener | Address inside the cluster | Serves |
|---|---|---|
| `llm` | `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1` | the models: `/v1/chat/completions`, `/v1/responses`, `/v1/messages`, `/v1/models` |
| `mcp` | `http://agentgateway-proxy.agentgateway-system.svc.cluster.local:8080/mcp/<name>` | the MCP servers: `kagent-tools`, `kagent-api`, `langfuse` |

Two kinds of key:

| Key | Where | Who holds it |
|---|---|---|
| the provider key | Secret `llm-secret` in `agentgateway-system` | only the gateway. It adds the key to the call it forwards |
| a **virtual key** | Secret `agentgateway-virtual-keys` in `kagent` (the gateway's side: `virtual-keys` in `agentgateway-system`) | kagent. It opens the gateway and nothing else |

Both Secrets of virtual keys are made inside the cluster by the `sso-secrets` Job. Nothing here is in Git.

## Steps

1. Read the objects:
   ```bash
   kubectl --context kind-platform get gateway,agentgatewaymodel,agentgatewaybackend,agentgatewaypolicy -n agentgateway-system
   ```
   - `AgentgatewayModel` `default` matches `*`: every model name no other model claims goes to the provider you chose at bootstrap.
   - `AgentgatewayBackend` `mcp-*`: one per MCP server.
   - `AgentgatewayPolicy` `virtual-keys`: no call without a key. `tracing`: one span per call to the OTel Collector.
2. Read how kagent uses the gateway:
   ```bash
   kubectl --context kind-platform get modelconfig default-model-config -n kagent -o yaml | sed -n '/^spec:/,/^status:/p'
   kubectl --context kind-platform get remotemcpservers -n kagent
   ```
   The ModelConfig has the gateway as `baseUrl` and names a virtual key (`apiKeySecret: agentgateway-virtual-keys`). It has no provider key.
3. Call the gateway yourself:
   ```bash
   ./test.sh
   ```
   The script opens a port-forward to both listeners, calls them without a key, then calls the model listener with the virtual key `default`.
4. Open `http://agentgateway.localhost:8080/ui/` and find the listeners and the models you just called.

## Expected output

```
1. models, no key:        HTTP 401   (expect 401)
2. MCP, no key:           HTTP 401   (expect 401)
3. models, virtual key:   <N> model names
4. chat, virtual key, model <your model>:
Hello, how are you today?
```

`<N>` and the model depend on your provider.

## Checkpoint

The output of `./test.sh`: two `401` lines without a key, and an answer from the model with the virtual key. You never used the provider key.

## Troubleshooting

| Symptom | Fix |
|---|---|
| Line 4 prints a JSON error and no sentence | The gateway let you in and passed on what the provider answered. Read the message: a wrong or missing provider key, or a model the provider does not serve. Run `bootstrap.sh` again with the right key, or without `LLM_MODEL` |
| The lines print `000` or `curl: (7) Failed to connect` | The port-forward did not start. Ports `18480` and `18481` must be free on your machine, and `kubectl --context kind-platform get gateway agentgateway-proxy -n agentgateway-system` must show `PROGRAMMED True` |
