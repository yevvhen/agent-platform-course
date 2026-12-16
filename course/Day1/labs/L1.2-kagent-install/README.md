# L1.2 — The Simple install (`kagent install`): the fallback

Ukrainian: [README.uk.md](README.uk.md). Needs: [L1.0](../L1.0-tools/README.md) and an Anthropic API key.

## Goal

Install kagent and Agent Substrate with one command on a cluster of its own, and say what it gives you and what it leaves out.

## When you use it

The **Simple install** is the fallback for the session: when your Production install ([L1.1](../L1.1-kind-cluster/README.md)) does not finish, it gives you a working kagent in about three minutes, so L1.4 and L1.5 still work. It is not the Platform you keep. Build the Production install again before Day 3.

|  | Production install (L1.1) | Simple install (this lab) |
|---|---|---|
| Installed by | ArgoCD, from your Platform repo | the kagent CLI, with Helm inside |
| PostgreSQL | CloudNativePG Clusters | one bundled pod, `kagent-postgresql`; not for production |
| Model calls | through agentgateway with a virtual key | straight to the provider; the provider key is a Secret in `kagent` |
| Keycloak and SSO, Langfuse, the OTel Collector, Gitea | yes | no |
| Node memory after the install | about 7 GiB | about 1.6 GiB |

## Steps

1. If the cluster `platform` is broken, you can delete it to free its memory. The Simple install also runs beside it:
   ```bash
   kind delete cluster --name platform
   ```
2. Give the key to your shell and run the script:
   ```bash
   export ANTHROPIC_API_KEY=...
   ./install.sh
   ```
   Read [install.sh](install.sh) while it runs. It does four things: checks that the kagent CLI is `1.0.1`, creates the kind cluster `simple` on the pinned node image, sets `proxy_arp` on the node, and runs `kagent install --provider Anthropic`.
3. Verify:
   ```bash
   ./verify.sh
   ```
4. Go on with [L1.4](../L1.4-hello-agent/README.md) and [L1.5](../L1.5-suspend-resume/README.md) on this cluster. The same `hello.yaml` works, because the Harness `kagent-default` and `default-model-config` exist here too. Tell the scripts the cluster name:
   ```bash
   kubectl --context kind-simple apply -f ../L1.4-hello-agent/hello.yaml
   CLUSTER=simple ../L1.4-hello-agent/chat.sh
   CLUSTER=simple ../L1.5-suspend-resume/observe.sh <SESSION_ID>
   ```
   There is no Langfuse on this cluster, so skip the trace step of L1.4. L1.3 and L1.6 need the Platform's gateway and do not work here.

## Expected output

```
--- pods ate-system ---
ate-api-server-...            2/2     Running
ate-controller-...            1/1     Running
atelet-...                    2/2     Running
...
--- pods kagent ---
kagent-controller-...         1/1     Running
kagent-default-...            1/1     Running
kagent-postgresql-...         2/2     Running
kagent-tools-...              1/1     Running
kagent-ui-...                 1/1     Running
--- WorkerPool ---
kagent-default   1   1   1   gvisor-default   True
--- Harnesses ---
claude-default
codex-default
kagent-default
--- ModelConfig ---
default-model-config   Anthropic   claude-haiku-4-5
--- ArgoCD, CloudNativePG, Keycloak, agentgateway, Langfuse (expect none) ---
  Error from server (NotFound): namespaces "argocd" not found
  ...
```

`kagent install` prints nothing while it works; give it three to five minutes.

## Checkpoint

The output of `./verify.sh`: every pod `Running`, one WorkerPool with a ready worker, three Harnesses, `default-model-config`, and none of the five Platform namespaces.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `the kagent CLI 1.0.1 is needed` | [L1.0](../L1.0-tools/README.md): an older CLI is first on your `PATH` |
| `export ANTHROPIC_API_KEY first` | The key is not in this shell |
| `kind create cluster` says the cluster exists | `kind delete cluster --name simple`, then run the script again |
| The install waits for more than ten minutes | In another terminal: `kubectl --context kind-simple get pods -A`, then `kubectl describe` the pod that is not `Running`; usually an image pull or too little memory for Docker |

## Cleanup

`kind delete cluster --name simple`.
