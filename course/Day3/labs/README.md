# Day 3 labs: governed traffic, enterprise security, extensions

to match the accepted ADRs (docs/adr/): ADR-0001 (Day 1 installs the whole Platform; Day 3 installs nothing), ADR-0004 (Keycloak operator, realm through Git), ADR-0008 (GA pin), ADR-0012 (no Istio), ADR-0013 (egress default), ADR-0017 (book Chapter 6 lab), ADR-0019 (focused four-day scope). Pin: kagent `v1.0.1` / fork `kagent-dev/substrate v1.0.1` / agentgateway `v1.8.1` / kind `v0.33.0` with node `v1.37.0`. The pins were amended on 2026-12-07; `AGENTS.md` and the lock file carry them. Ukrainian: [README.uk.md](README.uk.md). Evidence labels: `documented`, `observed` (read in source), `inferred`. Times: Europe/Prague.

No `platform.sh`, `versions.env`, checker scripts or CI exist, and the course adapter for L3.6 is not built; every command below is typed by hand. Nothing here was run on a cluster. What *was* run, locally, on 2026-11-15: `go vet` + `go build` + a curl smoke test of the MCP server (L3.2), and `go build` of the A2A client (L3.5); all YAML and JSON files parse.

## Update 2026-12-04 — what the first recorded run changes for Day 3

- **"Day 3 installs nothing" is not true yet.** The Platform repo ([`course/platform/`](../../platform/README.md)) installs agentgateway but **not Keycloak**. L3.3 and every SSO step have nothing to configure until Keycloak is added to the Platform repo.
- **The gateway objects exist and are accepted**: Gateway `agentgateway-proxy` (Programmed), `AgentgatewayBackend` `openai` with `policies.auth.secretRef` (Accepted), HTTPRoute `openai` for `/v1/chat/completions` and `/v1/responses`, all in `agentgateway-system`. No request was sent through them: no provider key was set in the run.
- **A real default-deny to teach from.** The `substrate` chart puts ten NetworkPolicies on `ate-system`, with `default-deny-ingress` first. The run hit it: a CloudNativePG database in that namespace was unreachable, `ate-api-server` hung with no log line and failed its startup probe, until a NetworkPolicy for the database was added. It is a short, true story for the egress and policy block.
- **The Agent condition `EgressPoliciesApplied`** exists and read "All requested egress grants are admitted" on a test Agent whose only origin is the gateway Service.
- **Not in the Platform repo yet:** the ADR-0013 rules (no wildcard `EgressPolicy`, the NetworkPolicy for `169.254.169.254/32`), and any `RemoteMCPServer`.

## Index

| Lab | Topic | Needs | Skip-ahead |
|---|---|---|---|
| [L3.1](L3.1-llm-routing/README.md) | Multi-provider routing and failover in agentgateway (standalone + Kubernetes) | agentgateway binary or k8s mode, 2 provider keys | Read the configs; Day 4 does not depend on it |
| [L3.2](L3.2-go-mcp-server/README.md) | Go MCP server, image by digest, `RemoteMCPServer`, tool allowlist | Go, Docker, a registry, kagent from Day 1 | Use the verified local run (part 1) only |
| [L3.3](L3.3-keycloak-authz/README.md) | Keycloak (already running): roles and clients through Git, JWT + per-tool CEL authorization, UI SSO read-through | L3.1 (k8s Gateway), L3.2 | Skip part 3 (SSO); part 1 needs only Keycloak + gateway |
| [L3.6](L3.6-credential-brokering/README.md) | **New.** Credential brokering at the egress gateway: Secret, then Actor JWT, 401 → 201 → 403, policy follows the Actor. Workload identity next to L3.3's human identity. OpenBao variant is bonus (proposed L3.7) | the course adapter (**not built**), Substrate from Day 1 | Read the walkthrough table; independent of L3.1-L3.5 |
| [L3.7](L3.7-adk-workflow-governed/README.md) | **New.** An ADK Go workflow on the governed Platform: a tool node through the gateway, a denied call that routes to a failure node, a `BeforeToolCallback` guard, a human approval node before `purge-cache`. Part 1 runs offline (`go test`, re-run 2026-12-07, `observed 2026-12-07, macOS arm64`: 9 of 9 pass; no live mode by design, so no Platform run; [run note]); part 2 is a design | L3.2, L3.3 part 1, L2.4; part 2 also the L2.3 `byo` pattern | Part 1 only; independent of L3.1, L3.4-L3.6
| [L3.4](L3.4-egress-sandbox/README.md) | `EgressPolicy`, `SandboxTemplate`, `kagent sandbox`; Platform egress rules and why; **known gaps** probes (egress loopback, resume timeout) | kagent from Day 1 | Independent of L3.1-L3.3 |
| [L3.5](L3.5-a2a-client/README.md) | A2A client through the gateway (curl + Go) | L3.3 tokens, an Agent from Day 1 | Independent; run the Go client against kagent directly in insecure mode |

Dependency order: L3.2 → L3.3 → L3.5, and L3.2 + L3.3 part 1 → L3.7. L3.1, L3.4 and L3.6 stand alone (L3.6 reads best right after L3.3). A failed lab never blocks Day 4. L3.1-L3.6 keep their IDs; L3.7 is the next free ID (the OpenBao variant proposed earlier as L3.7 would now be L3.8; `L3.6-credential-brokering/README.md` still says L3.7 until its owner edits it).

**Extensions block**: the live slot is the kagent-as-MCP-server demo only (`list_agents`, `invoke_agent`). The rest of Extensions (L3.2 as an extension, L3.4 `SandboxTemplate`, `byo`, the `mcp-desktop-demo` case study) moves to the bonus pack. L3.2 and L3.4 keep their IDs and remain homework: L3.2 is still the first step of the L3.2 → L3.3 → L3.5 chain, and L3.4 carries the egress rules and the two **known gaps** probes. The proposal's "A2A moves to Day 4" was **not** accepted: A2A stays in Day 3 (L3.5). The retimed 180-minute table, with the new section 4d (ADK Workflows on the governed Platform, L3.7), is in `Lecture.md`.

**Tenancy**: taught as a short concept section with one written checkpoint in the Lecture (4c); there is no lab. One namespace per team, `allowedNamespaces`, kagent's owned-resource RBAC. The controller RBAC audit is reading material.

**Istio**: theory only. No lab installs or needs a mesh.

## Prerequisites

- Day 1 state: the full Platform is running in your Learner environment (Local deploy or Codespace) from your Platform repo through ArgoCD: kind `v0.33.0` / node `v1.37.0`, kagent, Agent Substrate, agentgateway, Keycloak with the `course` realm, CNPG, the S3 store, Langfuse. Day 3 installs **nothing**. If a component is missing, fix your Platform repo and sync; do not install by hand.
- Tools: `kubectl`, `helm >= 3.12`, `jq`, `openssl`, `curl`; for L3.2 `docker` (buildx) and `crane` (or `docker buildx imagetools inspect`) and Go `1.27.5`+; for standalone variants the `agentgateway` binary at `v1.7.0` (build from the tag if needed).
- Secrets only through env vars or Kubernetes Secrets. Passwords and client secrets for Keycloak come from the Platform's Keycloak setup and live only in the cluster. Anything labelled `DEV ONLY` or `LAB ONLY` must not be reused.

## Nothing to install: check what Day 1 left running
Day 3 configures the Layers that already run.
```bash
kubectl -n argocd get applications            # every Platform application Synced and Healthy
kubectl -n agentgateway-system get pods       # the course's governed gateway (not atenet-router / atenet-egress)
kubectl get keycloak,keycloakrealmimport -A   # Keycloak Operator resources (ADR-0004)
```
- **agentgateway** `v1.8.1` is installed by ArgoCD. Do not run `helm upgrade -i agentgateway...` and never use the docs' `0.0.0-latest-dev` chart. This gateway is the **course's** governed gateway; do not confuse it with Substrate's own data plane (`atenet-router`, `atenet-egress`).
- **Keycloak** `26.8.2` through the Keycloak Operator; the realm was created by `KeycloakRealmImport` and later changes go through keycloak-config-cli. L3.3 changes a role through Git. `L3.3-keycloak-authz/keycloak/install.sh` is **superseded** by the operator install and is not run. 26.8.2 is a GA security release; the CVE count is in `research/identity/2026-11-11-keycloak-26.8.2-security-release.md`; do not quote "17 high or critical" as official.
- **Each Client app** (pi-bot, kagent-mobile) has its own PKCE client in the same realm: mention only.
- **Egress defaults**: no `*` in any `EgressPolicy`, and a NetworkPolicy blocks `169.254.169.254/32`. L3.4 teaches why.

### Go

Go `1.27.3` (what kagent `v1.0.1` declares in `go/go.mod`). MCP Go SDK `github.com/modelcontextprotocol/go-sdk v1.8.0` (the version kagent links; tag verified with `git ls-remote`). A2A SDK `github.com/a2aproject/a2a-go/v2 v2.7.0` (same). ADK Go: kagent `v1.0.1` links `google.golang.org/adk/v2 v2.6.0` (corrects the facts note, which said `v2.5.0`); latest tag `v2.7.1`; only L3.7 uses ADK Go (`v2.6.0`, offline part 1 observed locally 2026-12-07).

## Cleanup
Remove only what the labs added. Never delete Platform components (Keycloak, agentgateway, kagent): they belong to the Platform repo and ArgoCD would recreate them.
```bash
kubectl -n kagent delete -f L3.2-go-mcp-server/k8s/ --ignore-not-found
kubectl -n kagent delete remotemcpserver course-tools-gw --ignore-not-found
kubectl -n kagent delete agenttemplate,agent tools-demo --ignore-not-found; kubectl -n kagent delete agent tools-demo-pypi --ignore-not-found
kubectl -n kagent delete sandboxtemplate py-tools; kubectl -n kagent delete egresspolicy pypi ticket-api --ignore-not-found
```
L3.3: revert the role change in your Platform repo and sync. L3.6: delete the Actors (deleting an Actor also deletes its egress policy; steps in its README). Remove the `/etc/hosts` line for the Keycloak host if you added one.
