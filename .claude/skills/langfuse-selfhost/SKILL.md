name: langfuse-selfhost
description: Install, configure, upgrade or debug the Platform's self-hosted Langfuse. Use for env vars, ClickHouse/Postgres/Valkey/S3 wiring, headless init, SSO, OTLP ingestion from the OTel Collector, Argo CD and Secret problems, and migration errors such as "Dirty database version".

# Self-hosted Langfuse in the Platform

Source of the rules: `references/configuration.md` (Langfuse docs and chart `values.yaml`, read 2026-12-07). Decisions: ADR-0005 (CloudNativePG), ADR-0006 (Langfuse receives all traces), ADR-0010 (one S3 store), ADR-0011 (shared collector). `AGENTS.md` wins on pins: never change the chart version, never write `latest`, without a dated proposal and Dmytro's approval.

## How it is installed here

Files: `course/platform/apps/templates/wave1-7-observability.yaml`, `components/observability/`, `components/sso/templates/secrets-job.yaml`, `components/postgres/values.yaml`, `platform-lock.json`.

| Item | Value |
|---|---|
| Chart | `langfuse` 2.3.2 from `https://langfuse.github.io/langfuse-k8s`, appVersion 4.88.0, release `langfuse`, namespace `langfuse` |
| Waves and Applications | 1 `clickhouse-operator` (chart `clickhouse-operator-helm` 0.0.8, namespace `clickhouse-operator-system`, prune off; its webhook certificate needs `cert-manager`, wave 0) -> 2 `langfuse-pg` (in the `postgres` Application) -> 6 `observability` (the component: bucket Job, NetworkPolicy, ReferenceGrant) -> 7 `langfuse` and `otel-collector` (the collector has its own skill, `otel-collector`) |
| Database | CloudNativePG Cluster `langfuse-pg`, service `langfuse-pg-rw.langfuse.svc:5432`, database and user `langfuse`, `args: sslmode=require` (CNPG takes TLS only). Secret `langfuse-pg-app`, key `password` |
| ClickHouse | operator-managed `ClickHouseCluster` and `KeeperCluster` rendered by the chart, 1 replica each, `crdCheck: false` (Argo uses `helm template`). Secret `langfuse-ch`, key `password` |
| Valkey/Redis | chart sub-chart, 1Gi. Secret `langfuse-redis`, key `default` |
| S3 | RustFS of Substrate: `http://rustfs.ate-system.svc.cluster.local:9000`, bucket `langfuse`, `forcePathStyle: true`. Hook Job `langfuse-s3` copies RustFS credentials into Secret `langfuse-s3` (keys `access-key`, `secret-key`) and creates the bucket. NetworkPolicy `rustfs-from-langfuse` in `ate-system` |
| Pinned keys | Secret `langfuse-keys`: `salt`, `encryption-key`, `nextauth-secret`. Written by the `sso-secrets` Job (`components/sso`), never regenerated once present |
| Init | Secret `langfuse-init`: `public-key` (`pk-lf-...`), `secret-key` (`sk-lf-...`), `user-password`. Org and project id `platform`, user `learner@platform.localhost` |
| Browser URL | `NEXTAUTH_URL` = `http://langfuse.localhost:<access.hostPort>` (chart `langfuse.nextauth.url`) |
| Telemetry | `langfuse.features.telemetryEnabled: false` |
| SSO | Keycloak, by Langfuse's own provider (no oauth2-proxy): client `langfuse` of the realm, Secret `langfuse/langfuse-sso` (`client-secret`, from the `sso-secrets` Job), env `AUTH_KEYCLOAK_*` in `wave1-7-observability.yaml`. The init user and its password still work |
| Collector path | apps -> OTel Collector `otel-opentelemetry-collector.observability.svc` (4317 gRPC, 4318 HTTP) -> `otlphttp/langfuse` to `http://langfuse-web.langfuse.svc.cluster.local:3000/api/public/otel`, header `authorization` from Secret `otlp-langfuse` (key `authorization`, in `observability`), plus `x-langfuse-ingestion-version: "4"`. Agentgateway traces reach the collector through a `ReferenceGrant` in `observability` |

## Rules that bite

1. **Pin `SALT`, `ENCRYPTION_KEY`, `NEXTAUTH_SECRET` to a Secret.** Left empty, the chart generates them into `<release>-app` and Argo's `helm template` makes new ones on every sync; a new salt or key makes stored data unreadable. Chart keys: `langfuse.salt`, `langfuse.encryptionKey`, `langfuse.nextauth.secret` with `secretKeyRef`. [config](https://langfuse.com/self-hosting/configuration), [helm](https://langfuse.com/self-hosting/deployment/kubernetes-helm)
2. **`ENCRYPTION_KEY` is exactly 64 hex characters** (`openssl rand -hex 32`). Anything else fails at start.
3. **`NEXTAUTH_URL` is the URL the browser uses**, on web and worker. A cluster-internal URL breaks login redirects. [config](https://langfuse.com/self-hosting/configuration)
4. **Postgres:** `DATABASE_URL`, or `DATABASE_HOST`/`DATABASE_USERNAME`/`DATABASE_PASSWORD`/`DATABASE_NAME`/`DATABASE_ARGS` (the chart builds these; `postgresql.args: sslmode=require`). `DIRECT_URL` is for migrations behind a pooler. v4 needs PostgreSQL 15 or newer. [postgres](https://langfuse.com/self-hosting/deployment/infrastructure/postgres)
5. **ClickHouse needs three settings to agree:** `CLICKHOUSE_URL` (HTTP 8123), `CLICKHOUSE_MIGRATION_URL` (native `clickhouse://host:9000`), and `CLICKHOUSE_CLUSTER_ENABLED` (default `true`: DDL `ON CLUSTER`, cluster name fixed `default`). The user needs DDL grants, not only SELECT/INSERT. TLS migration needs `CLICKHOUSE_MIGRATION_SSL=true`. [clickhouse](https://langfuse.com/self-hosting/deployment/infrastructure/clickhouse)
6. **ClickHouse password in a URL:** the docs say nothing on encoding; keep the generated password free of `/ @ : %` or URL-encode it.
7. **Valkey/Redis must run `maxmemory-policy noeviction`** (Redis 7+, Valkey 8+), or queue jobs are evicted. Auth: `REDIS_AUTH`; TLS: `REDIS_TLS_ENABLED`. [cache](https://langfuse.com/self-hosting/deployment/infrastructure/cache)
8. **S3 has three separate variable sets:** event upload (required), media upload, batch export, each `LANGFUSE_S3_<X>_BUCKET/_REGION/_ENDPOINT/_ACCESS_KEY_ID/_SECRET_ACCESS_KEY/_FORCE_PATH_STYLE`. Path style is required for RustFS-like stores (documented for MinIO and SeaweedFS). Media endpoint must be reachable by browsers; set `LANGFUSE_S3_MEDIA_UPLOAD_INTERNAL_ENDPOINT` if pods cannot reach it. Batch export needs `LANGFUSE_S3_BATCH_EXPORT_ENABLED=true`. The bucket must exist first (the `langfuse-s3` hook Job does it). Whether the chart's `s3.*` values fill all three sets for RustFS: check on the live pod (`kubectl exec ... env | grep LANGFUSE_S3`, names only). [blobstorage](https://langfuse.com/self-hosting/deployment/infrastructure/blobstorage)
9. **Headless init:** `LANGFUSE_INIT_ORG_ID`, `_PROJECT_ID`, `_PROJECT_PUBLIC_KEY`, `_PROJECT_SECRET_KEY`, `_USER_EMAIL`, `_USER_PASSWORD` are required for each resource; a project or user needs the org. Created only if missing, so changing them later does not rewrite an existing row. [init](https://langfuse.com/self-hosting/administration/headless-initialization)
10. **Telemetry off:** `TELEMETRY_ENABLED=false` (chart `langfuse.features.telemetryEnabled: false`). [telemetry](https://langfuse.com/self-hosting/security/telemetry)
11. **OTLP is HTTP only** (protobuf or JSON), never gRPC. Auth is Basic of `public:secret` project keys. Send `x-langfuse-ingestion-version: 4` or data shows up minutes late. Path `/api/public/otel` (traces: `/api/public/otel/v1/traces`). [otel](https://langfuse.com/docs/opentelemetry/get-started)
12. **SSO with Keycloak (on here since 2026-12-11).** Four variables on the web container:

    | Variable | Value here | Why |
    |---|---|---|
    | `AUTH_KEYCLOAK_CLIENT_ID` | `langfuse` | the realm client (`components/keycloak/templates/realm.yaml`) |
    | `AUTH_KEYCLOAK_CLIENT_SECRET` | Secret `langfuse-sso`, key `client-secret` | the same value as `LANGFUSE_CLIENT_SECRET` in `keycloak/platform-realm-secrets` |
    | `AUTH_KEYCLOAK_ISSUER` | `http://keycloak-service.keycloak.svc:8080/realms/<realm>` | Langfuse reads the issuer's discovery document from inside its pod, and a pod cannot resolve `keycloak.localhost`. Langfuse has no separate login-URL setting for Keycloak. Keycloak (`hostname.backchannelDynamic`) answers at the Service with the public issuer and the public login URL, and with Service URLs for token and keys |
    | `AUTH_KEYCLOAK_ALLOW_ACCOUNT_LINKING` | `true` | the Keycloak learner and the init user have the same email, so the first Keycloak sign-in lands in the init user, who already owns the organisation. Only safe because the realm sets `emailVerified` and has no self-registration |

    The redirect URI in the realm client is `<NEXTAUTH_URL>/api/auth/callback/keycloak`. Options not set here: `AUTH_KEYCLOAK_SCOPE` (default `openid email profile`), `AUTH_KEYCLOAK_ID_TOKEN`, `AUTH_DISABLE_USERNAME_PASSWORD=true` (SSO only), `AUTH_DOMAINS_WITH_SSO_ENFORCEMENT`. `AUTH_DISABLE_SIGNUP` (chart `features.signUpDisabled`) also stops a Keycloak user who has no Langfuse account yet: a second realm user cannot sign in until an account with that email exists. [sso](https://langfuse.com/self-hosting/security/authentication-and-sso)
14. **Langfuse's own MCP server** is `/api/public/mcp` on the web Service (stateless streamable HTTP; `Authorization: Bearer <project secret key>`; read and write tools, 106 here). It answers 403 to a Host it does not know, so `LANGFUSE_MCP_ALLOWED_HOSTS` names the Service host (`wave1-7-observability.yaml`). Agents reach it through agentgateway as the RemoteMCPServer `langfuse` (`agentgateway-platform`, MCP); the key is the Secret `agentgateway-system/langfuse-mcp-key`. Give an Agent a `tools` list: the write tools include deletes. [mcp](https://langfuse.com/docs/api-and-data-platform/features/mcp-server)
15. **LLM connection to agentgateway, as code** (2026-12-12). Langfuse has no declarative object for Project settings -> LLM connections; its public API upserts one by provider name (`PUT /api/public/llm-connections`: `provider`, `adapter`, `secretKey`, optional `baseURL`, `customModels`, `withDefaultModels`, `extraHeaders`, `config`; `DELETE /api/public/llm-connections/{id}`). Here the Application `agents` holds a ConfigMap with the request and a PostSync Job `langfuse-llm-connection` in `langfuse` that sends it: provider `agentgateway`, adapter `openai`, base URL the gateway's `/v1`, `customModels` the default model and each extra provider's model, `withDefaultModels: false`. The key is Langfuse's own virtual key (client `langfuse`; Secret `langfuse/langfuse-llm-connection`, from the `sso-secrets` Job). Langfuse refuses an address inside the cluster with "Invalid base URL: Blocked IP address detected" unless `LANGFUSE_LLM_CONNECTION_WHITELISTED_HOST` names the host (set on web and worker in `wave1-7-observability.yaml`; `_WHITELISTED_IPS`, `_WHITELISTED_IP_SEGMENTS` and `_ALLOWED_HOSTS` also exist). `observed` 2026-12-12: the Job created the connection with four models; the gateway answered a call made with that key. [llm connections](https://langfuse.com/docs/administration/llm-connection)
13. **The realm is imported once.** On a cluster installed before 2026-12-11 the client `langfuse` does not exist, and the button "Keycloak" ends in Keycloak's "Client not found". Add the client by hand in the Keycloak admin console with the secret from `langfuse-sso`, or reinstall (`keycloak-sso`).
13. **The chart's own Secret is `langfuse-app`, the repo's is `langfuse-keys`.** Do not reference `langfuse-app`; it is rendered empty.
14. **Do not set `replicas` or run a second web pod during first start** (see the dirty-migration failure below).

## Known failures and fixes

### `error: Dirty database version 59. Fix and force version.` (observed 2026-12-07)

- **Symptom:** `langfuse-web` crash-loops; its log ends with the dirty-version line (ClickHouse migration number may differ).
- **Cause:** during one rollout two `langfuse-web` ReplicaSets existed and both pods started at the same time. Each web pod runs the ClickHouse migrations at start, so two ran them concurrently and one was interrupted mid-migration; the migration tool marks the version dirty and refuses to continue. The docs do not describe any lock between concurrent migrators.
- **Fix used (only acceptable when ClickHouse holds no data, as on a fresh learner cluster):**
  1. Scale `langfuse-web` to 0 (`kubectl --context kind-platform -n langfuse scale deploy/langfuse-web --replicas=0`; Argo will fight this, so suspend auto-sync of the `langfuse` Application or scale back afterwards).
  2. In the ClickHouse `default` database, drop every table with `DROP TABLE ... SYNC`, including the migrations bookkeeping table, so the next start migrates from version 0. List first with `SHOW TABLES FROM default`.
  3. Start exactly one web pod; wait for `/api/public/ready` before scaling the worker or anything else.
  If ClickHouse has data you need, do not drop: the other route is the tool's "force version" step after checking by hand which of the migration's statements applied (not run here).
- **Prevention, what the docs and chart offer:**
  - `documented`: `LANGFUSE_AUTO_CLICKHOUSE_MIGRATION_DISABLED=true` stops startup migrations (chart: `clickhouse.migration.autoMigrate: false`), and `LANGFUSE_AUTO_POSTGRES_MIGRATION_DISABLED` / `postgresql.migration.autoMigrate` for Postgres. You then must run migrations yourself once (the docs show `sh ./clickhouse/scripts/up.sh` from the repo's `packages/shared`). This is heavier than the course wants.
  - `documented`: the chart exposes `langfuse.deployment.strategy` and `langfuse.web.deployment.strategy` (default `{}`).
  - `inferred`: set `langfuse.web.deployment.strategy: { type: Recreate }` so the old web pod is gone before the new one starts, and the first install starts one web pod. Not tested.
  - `inferred`: do not roll web while the ClickHouse migrations of the previous start are still running; check `kubectl logs` for "migrations" completion before a values change.

### `couldn't find key salt in Secret langfuse/langfuse-app`

- **Cause:** the values point at `langfuse-app`, but that Secret is rendered by the chart itself and is empty (or has other keys). The repo's pinned Secret is `langfuse-keys` (keys `salt`, `encryption-key`, `nextauth-secret`), made by the `sso-secrets` Job.
- **Fix:** use `secretKeyRef: { name: langfuse-keys, key: ... }` as in the Application; check the Job ran (`kubectl -n langfuse get secret langfuse-keys`). Never copy values into Git.

### Argo shows `langfuse` OutOfSync forever, or login/API keys break after a sync

- **Cause:** salt, encryption key or other generated values left empty are regenerated on each `helm template`. **Fix:** pin every one with `secretKeyRef` (see rule 1).

### `clickhouse ... CRD` / `ClickHouseCluster` missing at sync

- **Cause:** operator CRDs not installed yet (wave 1) or `crdCheck` left true under Argo. **Fix:** keep wave 1 healthy first; `clickhouse.crdCheck: false`. The chart also needs Kubernetes 1.28+ and cert-manager for the operator's webhooks (helm page).

### ClickHouse `driver: bad connection` at start

- **Cause (documented):** TLS mismatch on the migration connection. **Fix:** `CLICKHOUSE_MIGRATION_SSL` must match the server; in-cluster plain TCP uses `false`.

### Postgres `no pg_hba.conf entry ... no encryption`

- **Cause:** missing `sslmode`. **Fix:** `postgresql.args: sslmode=require`.

### Traces reach the collector but not Langfuse

- Check, in order: collector exporter log (`kubectl -n observability logs deploy/otel-opentelemetry-collector`) for 401 (wrong keys or `otlp-langfuse` out of date after the keys changed) or 404 (wrong path; the exporter appends `/v1/traces` to the `/api/public/otel` base), the header `x-langfuse-ingestion-version`, and that the exporter is `otlphttp`, not `otlp` (gRPC).
- The `filter/taskstore` processor drops `TaskStoreService/` spans on purpose.

## How to verify

All read-only; none prints a key.

```sh
C="--context kind-platform"
kubectl $C -n langfuse get pods                                  # web, worker, valkey, clickhouse, keeper, langfuse-pg-* Running
kubectl $C -n langfuse get secret langfuse-keys langfuse-init langfuse-ch langfuse-redis langfuse-s3 langfuse-pg-app
kubectl $C -n langfuse logs deploy/langfuse-web --tail=50 | grep -i -E "migrat|dirty|error|ready"
kubectl $C -n argocd get applications.argoproj.io langfuse otel-collector observability clickhouse-operator

# health, from inside the cluster
kubectl $C -n langfuse run lf-probe --rm -i --restart=Never --image=curlimages/curl:8.11.1 --command -- \
  sh -c 'curl -s -o /dev/null -w "health %{http_code}\n" http://langfuse-web:3000/api/public/health;
         curl -s -o /dev/null -w "ready %{http_code}\n"  http://langfuse-web:3000/api/public/ready'
```

OTLP with the project keys, read from the Secret into the Pod's environment, never echoed. An empty protobuf body is rejected with a 4xx that is not 401, which shows the auth passed (a 401 means the keys are wrong):

```sh
kubectl $C -n langfuse run lf-otlp --rm -i --restart=Never --image=curlimages/curl:8.11.1 \
  --overrides='{"spec":{"containers":[{"name":"lf-otlp","image":"curlimages/curl:8.11.1","stdin":true,"command":["sh","-c","curl -s -o /dev/null -w \"otlp %{http_code}\\n\" -u \"$PK:$SK\" -H \"Content-Type: application/json\" -H \"x-langfuse-ingestion-version: 4\" -d \"{\\\"resourceSpans\\\":[]}\" http://langfuse-web:3000/api/public/otel/v1/traces"],"env":[{"name":"PK","valueFrom":{"secretKeyRef":{"name":"langfuse-init","key":"public-key"}}},{"name":"SK","valueFrom":{"secretKeyRef":{"name":"langfuse-init","key":"secret-key"}}}]}]}}' -- sh
```

Expect `200` (empty batch accepted) or a 4xx other than 401/403. Then in the UI (`http://langfuse.localhost:<hostPort>`, user `learner@platform.localhost`, password from `langfuse-init` key `user-password`): organization Platform -> project `platform` -> Tracing. A trace from an agent run appears within seconds when the ingestion header is set. For the collector side: `kubectl $C -n observability logs deploy/otel-opentelemetry-collector | grep -i -E "error|langfuse"`.

Record a run in `research/dry-runs/` before calling any of this `TESTED`.
