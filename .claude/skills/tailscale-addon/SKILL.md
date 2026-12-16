name: tailscale-addon
description: Install, configure or debug the optional Tailscale Add-on of the Platform under course/platform (the tailscale-operator and tailscale ArgoCD Applications). Use when turning the Add-on on or off, preparing the tailnet (tags, OAuth client, MagicDNS, HTTPS, access policy), exposing another Service, changing the device names or tags, rotating the OAuth client, asking where TLS ends, or when a tailnet address does not appear or does not answer.

# The Tailscale Add-on in the Platform

Source: the files below, ADR-0003 (localhost during the course; other devices through the Tailscale Add-on) and `research/proposals/PROPOSAL-2026-12-10-tailscale-addon.md`. The chart and version are `charts.tailscaleOperator` in `platform-lock.json`. Operator settings this repo does not set are not described here: read the chart's `values.yaml` at the pinned version and the Tailscale operator docs.

Status: `TESTED` once, 2026-12-10, Local deploy on macOS arm64, turned on on an existing Platform: both Applications Synced and Healthy, the kagent API answered `200` over the tailnet address with a Let's Encrypt certificate. No Day depends on the Add-on and the install test does not expect it.

## How it is installed here

| Piece | Where | What it does |
|---|---|---|
| The switch | `tailscale.enabled` in `apps/values.yaml`, default `false` | `bootstrap.sh` sets it to `true` when it finds both `TS_OAUTH_CLIENT_ID` and `TS_OAUTH_CLIENT_SECRET` (shell or `.env`) |
| The OAuth client | Secret `tailscale/operator-oauth` (`client_id`, `client_secret`) | written by `bootstrap.sh`, never in Git; the chart mounts it because its own `oauth` values stay empty |
| `tailscale-operator` (wave 1) | `apps/templates/wave1-8-tailscale.yaml`, upstream chart | the operator, its CRDs and the IngressClass `tailscale`; device name `tailscale.prefix` |
| `tailscale` (wave 8) | `components/tailscale` | one Ingress of class `tailscale` per entry of `tailscale.expose`, in the Service's own namespace |
| The namespace | `components/namespaces/namespaces.yaml` | `tailscale` exists on every Platform, empty while the Add-on is off |

Each `expose` entry `{ name, namespace, service, port }` becomes the tailnet device `<prefix>-<name>` at `https://<prefix>-<name>.<tailnet>.ts.net` (`tailscale.prefix`, default `agent-platform-course`; the operator itself is the device `<prefix>`). The default is one entry: the kagent controller API (`kagent-controller:8083`).

## What the tailnet must have first (by hand, in the admin console)

1. `tagOwners` in the policy file: `"tag:k8s-operator": []` and `"tag:k8s": ["tag:k8s-operator"]`.
2. An OAuth client with the scopes Devices Core and Auth Keys (both write) and the tag `tag:k8s-operator`.
3. MagicDNS and HTTPS certificates turned on. Without HTTPS the Ingress never gets an address.

## How to change the configuration

Every change below is a change to the Platform repo, then `task push` (Gitea) or a Git push; ArgoCD syncs it. Only the OAuth client goes through `bootstrap.sh`.

| To do this | Change | Then |
|---|---|---|
| Turn the Add-on on | both variables in `course/platform/.env` (or the shell) | `task up`; `task tailnet` |
| Turn it off | remove both variables | `task up`; delete the devices in the admin console |
| Expose another Service | add `{ name, namespace, service, port }` to `tailscale.expose` in `apps/values.yaml` | push; a new device `<prefix>-<name>` appears; the first call waits for its certificate |
| Stop exposing a Service | remove its entry | push; the Ingress is pruned and the operator removes the device |
| Rename the devices | `tailscale.prefix` | push; new devices are registered, the old ones stay in the tailnet until you delete them, and the certificates are issued again |
| Use other tags | `tailscale.operatorTag`, `tailscale.proxyTag`, and the same names in `tagOwners` and on the OAuth client | push; a tag the OAuth client does not own makes the operator fail to register |
| Rotate the OAuth client | new values in `.env` | `task up` rewrites `tailscale/operator-oauth`; then `kubectl rollout restart deploy/operator -n tailscale` |
| Change the operator version | `charts.tailscaleOperator` in `platform-lock.json` | needs a dated proposal and Dmytro's approval first |

Rules for an `expose` entry:

- The backend must speak **plain HTTP**. The proxy ends TLS and forwards `http://<ClusterIP>:<port>/`. A backend that needs HTTPS, or raw TCP, needs a different resource (a Service with `tailscale.com/expose`, or a `ProxyClass`), which this component does not render.
- One entry is one proxy pod and one tailnet device. A ProxyGroup (several Ingresses behind shared pods) is not set up here.
- Do not add a browser UI of the Platform (see "What bites").
- The Service must have its own login, or the tailnet policy must be the gate you accept.

### Who can reach an exposed Service (the tailnet side, not in Git)

The cluster has no say here: access is the tailnet policy file in the admin console. The devices carry the tag `tag:k8s` (`tailscale.proxyTag`). To let only your own devices call them, a grant with your user as the source and `tag:k8s` as the destination on `tcp:443` is enough; a policy that still has the default allow-all rule lets every member and every shared-in user reach them. The exact policy syntax was not run or re-read on 2026-12-10: check it in the admin console's policy editor, which validates before it saves.

### Where TLS ends

- The proxy pod ends TLS. Its serve config is `https://<prefix>-<name>.<tailnet>.ts.net (tailnet only)` to `http://<ClusterIP>:<port>/`.
- The proxy gets the Let's Encrypt certificate itself and keeps the certificate, its key and the ACME account key in its state Secret in `tailscale` (`ts-tailscale-<name>-…-0`). cert-manager is not involved. Deleting that Secret means a new device and a new certificate.
- From the proxy pod to the backend pod the traffic is plain HTTP inside the cluster.
- Only port 443 answers. Port 80 does not connect and nothing redirects to HTTPS, although `kubectl get ingress` prints `80, 443`.

Read it on a cluster: `kubectl exec -n tailscale <proxy pod> -c tailscale -- tailscale serve status`.

## What bites

- **The browser UIs do not work over the tailnet.** Every HTTPRoute matches a `*.localhost` name, and Keycloak's issuer and the clients' redirect URLs are `http://<name>.localhost:8080`. Exposing `platform-ingress` gives a 404, and a sign-in would send the other device to its own localhost. Giving the UIs tailnet names is a change to the identity setup and needs its own proposal.
- **The kagent controller has no login** (`config.server.auth.mode: insecure`). Whoever the tailnet policy lets reach the device `agent-platform-course-kagent` can call the agents. Narrow it with the tailnet policy (`tag:k8s` as the destination), not in the cluster.
- **Turning it off is a bootstrap run without the two variables.** The root Application then prunes both Applications. The Secret and the devices in the tailnet stay: delete the devices in the admin console.
- **A device name that is taken gets a suffix** (`agent-platform-course-kagent-1`). Read the real address from the Ingress, never guess it.
- **A second cluster with the same OAuth client** registers a second `agent-platform-course` device. Change `tailscale.prefix` per cluster.
- **The first call can time out** while the proxy gets its certificate (about 20 s in the run of 2026-12-10). Try again.
- **The operator log repeats `ProxyGroup "" does not exist`** for every Ingress without a ProxyGroup. It is not an error.
- `task tailnet` uses the context `kind-platform`; on another cluster run `CLUSTER=<name> task tailnet`.
- The operator image comes from Docker Hub (`tailscale/k8s-operator`, `tailscale/tailscale`), tags from the chart's `appVersion`. The chart default `pullPolicy: Always` is set to `IfNotPresent` here.

## How to verify

Render, no cluster needed:

```bash
cd course/platform
helm template platform apps -f platform-lock.json --set repoURL=http://example/platform.git --set tailscale.enabled=true | grep -A3 'name: tailscale'
helm template t components/tailscale --set-json 'expose=[{"name":"kagent","namespace":"kagent","service":"kagent-controller","port":8083}]'
```

On a cluster with the Add-on on:

```bash
kubectl --context kind-platform get applications tailscale-operator tailscale -n argocd
kubectl --context kind-platform logs deploy/operator -n tailscale --tail=20     # auth errors name the scope or tag that is missing
task tailnet                                                                    # https://<name>.<tailnet>.ts.net -> namespace/service
curl -fsS https://agent-platform-course-kagent.<tailnet>.ts.net/api/agents                            # from another device in the tailnet
```

An Ingress with no address after a few minutes: read the operator log first, then the proxy pod in `tailscale` (`kubectl get pods -n tailscale`). A change is `TESTED` only after a dated record in `research/dry-runs/` (`course-lab-testing`).
