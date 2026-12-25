# abc CLI — Command Reference

This document describes every command available in the `abc` CLI.

## Table of Contents

- [Global flags](#global-flags)
- [Elevation tiers](#elevation-tiers)
- [Debug logging](#debug-logging)
- [auth](#auth)
  - [auth login](#auth-login)
  - [auth logout](#auth-logout)
  - [auth whoami](#auth-whoami)
  - [auth token](#auth-token)
  - [auth refresh](#auth-refresh)
- [auth context](#auth-context)
- [config](#config)
  - [config init](#config-init)
  - [config set](#config-set-key-value)
  - [config get](#config-get-key)
  - [config list](#config-list)
  - [config unset](#config-unset-key)
- [secrets](#secrets)
  - [secrets init](#secrets-init)
  - [secrets set](#secrets-set-key-value)
  - [secrets get](#secrets-get-key)
  - [secrets list](#secrets-list)
  - [secrets delete](#secrets-delete-key)
  - [secrets ref](#secrets-ref-key)
  - [secrets backend setup](#secrets-backend-setup)
- [submit (removed)](#submit-removed)
- [pipeline run](#pipeline-run)
- [pipeline lifecycle](#pipeline-lifecycle)
  - [pipeline delete](#pipeline-delete-name)
  - [pipeline params](#pipeline-params-name)
- [module run](#module-run)
- [job run](#job-run)
  - [Software stack: runtime and from-file](#software-stack-runtime-and-from-file)
  - [Task workspace temp](#task-workspace-temp)
  - [Preamble directives](#preamble-directives)
  - [Package manager directives](#package-manager-directives)
  - [Directive precedence](#directive-precedence)
- [job list](#job-list)
- [job show](#job-show)
- [job stop](#job-stop)
- [job logs](#job-logs)
- [job status](#job-status)
- [job dispatch](#job-dispatch)
- [job translate](#job-translate)
- [job trace](#job-trace)
- [data upload](#data-upload)
- [data encrypt](#data-encrypt)
- [data decrypt](#data-decrypt)
- [data compress](#data-compress)
- [data decompress](#data-decompress)
- [data download](#data-download)
- [app](#app)
  - [abc-app.yaml](#abc-appyaml)
  - [app init](#abc-app-init)
  - [app validate](#abc-app-validate)
  - [app deploy](#abc-app-deploy)
  - [app lifecycle](#lifecycle)
- [infra compute add](#infra-compute-add)
- [infra compute list](#infra-compute-list)
- [infra compute show](#infra-compute-show)
- [infra compute probe](#infra-compute-probe)
- [infra compute node debug](#infra-compute-node-debug)
- [infra storage size](#infra-storage-size)
- [admin services nomad cli](#admin-services-nomad-cli)
- [admin services cli setup](#admin-services-cli-setup)
- [admin services tailscale cli](#admin-services-tailscale-cli)
- [admin services nebula cli](#admin-services-nebula-cli)
- [admin services rustfs cli](#admin-services-rustfs-cli)
- [admin services vault cli](#admin-services-vault-cli)
- [cluster](#cluster)
  - [cluster capabilities sync](#cluster-capabilities-sync)
  - [cluster capabilities show](#cluster-capabilities-show)
- [report](#report)
- [accounting](#accounting)
  - [accounting list](#accounting-list)
  - [accounting show](#accounting-show)
  - [accounting set](#accounting-set)
- [report compliance](#report-compliance)
- [admin services](#admin-services)

---

## Global flags

These flags are available on every `abc` command.

| Flag             | Env var               | Description                                      | Default                      |
|------------------|-----------------------|--------------------------------------------------|------------------------------|
| `--address`      | `ABC_API_ADDRESS`        | abc-cluster API endpoint                         | `https://api.abc-cluster.io` |
| `--access-token` | `ABC_API_TOKEN`       | abc-cluster access token                         | *(unset)*                    |
| `--workspace`    | `ABC_WORKSPACE`       | Workspace ID                                     | *(user's default workspace)* |
| `--region`       | `ABC_REGION`          | Sovereignty region                               | *(unset)*                    |
| `--namespace`    | `ABC_NAMESPACE`       | Logical namespace within workspace               | *(unset)*                    |
| `--cluster`      | `ABC_CLUSTER`         | Target a specific named cluster in the fleet     | *(unset)*                    |
| `--output`       | `ABC_CLI_OUTPUT_FORMAT` | Output format: `table` / `json` / `yaml`       | `table`                      |
| `--quiet` / `-q` | `ABC_CLI_QUIET`       | Suppress informational output to stderr          | `false`                      |
| `--debug[=N]`    | `ABC_CLI_DEBUG`       | Write structured JSON debug log (see [Debug logging](#debug-logging)) | `0` (off) |
| `--sudo`         | `ABC_CLI_SUDO`        | Elevate to cluster-admin scope (required for admin/node write ops) | `false` |
| `--cloud`        | `ABC_CLI_CLOUD_MODE`  | Elevate to infrastructure scope (required for cluster/accounting write ops) | `false` |
| `--exp`          | `ABC_CLI_EXP_MODE`    | Enable experimental CLI features                 | `false`                      |
| `--user <email>` | `ABC_API_AS_USER`     | Act on behalf of this user email — admin only    | *(unset)*                    |
| *(env only)*     | `ABC_CLI_CONTEXT`     | One-shot override of active context              | *(unset)*                    |
| *(env only)*     | `ABC_CLI_CONFIG_FILE` | Override config-file location                    | `~/.abc/config.yaml`         |
| *(env only)*     | `ABC_CLI_DISABLE_UPDATE_CHECK` | Disable automatic GitHub release update notifications (`1`, `true`, `yes`, `on`) | *(unset)* |
| *(env only)*     | `ABC_CLI_AUTOMATION`  | `=1` signals non-interactive automation context (suppresses prompts) | *(unset)*       |

The CLI knows about ~76 env vars across `ABC_API_*`, `ABC_CLI_*`,
`ABC_<RESOURCE>`, component overrides, debug/test, vendor fallback, and
subprocess-injection buckets. The complete generated reference lives in
[`docs/reference/env-vars.md`](docs/reference/env-vars.md); use
`abc admin env list` to inspect the live state in your current shell.

---

## Elevation tiers

`abc` uses three opt-in elevation flags that mirror Linux sudo semantics:

| Flag      | Scope               | Required for                                   |
|-----------|---------------------|------------------------------------------------|
| *(none)*  | User operations     | pipeline, job, data, module, project, report                    |
| `--sudo`  | Cluster-admin       | `admin services nomad cli -- namespace apply/delete`, `infra compute add/terminate`   |
| `--cloud` | Infrastructure      | `cluster provision/decommission`, `accounting set`            |
| `--user`  | Impersonation       | Act as another user (admin-only; forwarded as `X-ABC-As-User`)|
| `--exp`   | Experimental        | Community task drivers, unreleased features                   |

---

## Debug logging

`--debug[=N]` writes a structured JSON-Lines log file containing every significant event
(SSH dials, preflight checks, commands run, uploads, downloads, Nomad API calls, errors).
Pass it to an AI model or `jq` for diagnosis.

| Level | Flag | What is logged |
|-------|------|----------------|
| `0` | *(omitted)* | Nothing — noop handler, zero overhead |
| `1` | `--debug` or `--debug=1` | All operation events: SSH dial, host key, auth method, preflight checks, uploads, downloads, service ops, errors with full chain. Good for AI diagnosis. |
| `2` | `--debug=2` | L1 + exact remote commands (redacted), SSH session lifecycle, Nomad HTTP request/response |
| `3` | `--debug=3` | L2 + SSH protocol detail, raw preflight stdout/stderr, full HCL content |

**Log file location:**

| Platform | Path |
|----------|------|
| macOS    | `~/Library/Logs/abc-cluster-cli/debug-<timestamp>.log` |
| Linux    | `~/.local/share/abc-cluster-cli/logs/debug-<timestamp>.log` |
| Fallback | `~/.abc/logs/debug-<timestamp>.log` |

File permissions: `0600`. Sensitive data (passwords, tokens, private keys) is **always redacted** — the log is safe to share.

```bash
# Default debug level (recommended for issue reports)
abc --debug infra compute add --remote 10.0.0.5

# Verbose — includes remote commands
abc --debug=2 infra compute add --remote 10.0.0.5

# Via environment variable
ABC_CLI_DEBUG=1 abc infra compute add --remote 10.0.0.5
```

On failure, the CLI prints:
```
[abc debug] operation failed — attach the log above when reporting issues
```

---

## `auth`

Manage authentication and session credentials. Credentials are stored in `~/.abc/config.yaml`
(or `ABC_CLI_CONFIG_FILE` environment variable).

### `auth login`

Interactive login — prompts for connection details, then saves them to a named context.
All fields except the API endpoint and access token are optional.

```bash
$ abc auth login
API endpoint [https://api.abc-cluster.io]: https://api.org-a.example
Access token: ••••••••••••••••••••••••••••••••
Workspace ID (optional): ws-org-a-01
Organization ID (optional): org-a
Cluster ID/name (optional): dev-cluster
Region (optional): za-cpt
Validating credentials...

✓ Authenticated to https://api.org-a.example
✓ Context saved as: org-a-za-cpt
✓ Workspace: ws-org-a-01
✓ Organization: org-a
✓ Cluster: dev-cluster
✓ Region: za-cpt
```

Context name is auto-derived from the endpoint hostname and region (e.g., `org-a-za-cpt`).
Fields you leave blank are simply omitted from the saved context.

### `auth logout`

Clear the active session context.

```bash
$ abc auth logout
✓ Logged out
```

**Flags:**

| Flag | Description |
|------|-------------|
| `--all` | Remove all saved contexts |

### `auth whoami`

Show the current authenticated identity and active context details.
Fields with empty values are omitted.

```bash
$ abc auth whoami
Context      org-a-za-cpt
Endpoint     https://api.org-a.example
Cluster      dev-cluster
Organization org-a
Workspace    ws-org-a-01
Region       za-cpt
Token        eyJ...•••••••••••• (first 8 chars)
```

### `auth token`

Print the active context's access token to stdout (pipe-safe).

```bash
$ abc auth token
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...

$ export ABC_API_TOKEN=$(abc auth token)
```

### `auth refresh`

Refresh the access token. **Stub** — OAuth flow not yet implemented.

```bash
$ abc auth refresh
[abc] Token refresh not yet implemented
```

---

## `config`

Manage local CLI configuration. All settings are stored in `~/.abc/config.yaml`
(or `ABC_CLI_CONFIG_FILE`). The config file includes a `version` field for forward/backward compatibility.

**Config file structure (`~/.abc/config.yaml`):**
```yaml
version: "1"                 # Schema version; used for future migrations
active_context: org-a-za-cpt
contexts:
  org-a-za-cpt:
    endpoint: https://api.org-a.example
    upload_endpoint: https://api.org-a.example/files/  # optional; defaults from endpoint + /files/
    upload_token: s.abc123...                # optional; tus auth override
    access_token: eyJ...
    cluster: dev-cluster          # optional; set by abc auth login or abc infra compute add
    organization_id: org-a        # optional; set by abc auth login
    workspace_id: ws-org-a-01    # optional; set by abc auth login
    region: za-cpt               # optional; ABC / datacenter label (auth); not Nomad's RPC region
    admin:                        # optional; Nomad defaults for job/pipeline commands
      services:
        nomad:
          nomad_addr: http://10.70.185.46:4646  # set by abc infra compute add
          nomad_token: s.123...                  # set by abc infra compute add
          nomad_region: global                  # optional; Nomad multi-region ID only if not default
        terraform:                              # optional; used by abc admin services cli terraform
          deploy_dir: deployments/abc-nodes/tf
          workspace: prod
          vars: {}
        pulumi:                                 # optional; used by abc admin services cli pulumi
          # The userspace Pulumi project lives in its own repo:
          #   github.com/abc-cluster/abc-deployments
          # Clone it, then point deploy_dir at the userspace/ subdirectory.
          deploy_dir: /path/to/abc-deployments/userspace
          stack: prod
          access_token: ""                      # leave empty for local/self-managed state
          config_passphrase: ""
defaults:
  output: table
  region: za-cpt
secrets:                          # encrypted credentials, managed via abc secrets
  GITHUB_TOKEN: "ENC[AES256_GCM,...]"
```

The `admin.services.nomad` block is automatically populated when you provision or
add a node via `abc infra compute add`. Once set, `abc job`, `abc pipeline`, and `abc module`
will use it as defaults without requiring the `--nomad-addr` / `--nomad-token` flags.

`contexts.<name>.region` (and `defaults.region`) are **not** sent as Nomad’s `region` query parameter.
Nomad uses `admin.services.nomad.nomad_region` when you need an explicit scheduler region (for example
federated clusters). Leave `nomad_region` unset for typical single-region clusters so Nomad defaults apply.

### `config init`

Creates `~/.abc/config.yaml` if needed and ensures a placeholder context named **`default`**
(public API endpoint `https://api.abc-cluster.io`, derived `upload_endpoint` when possible).
Sets **`active_context`** to **`default`** on first-time setups (no prior contexts). If you
already have other contexts but none named `default`, that context is added; if **`active_context`**
was empty and you had multiple contexts, it stays empty until you run **`abc context use`**.

Fill in tokens with **`abc auth login`** or **`abc context add`**.

```bash
$ abc config init
✓ Config ready at /Users/name/.abc/config.yaml
✓ Active context: default (edit with: abc auth login  or  abc context add ...)
```

### `config set KEY VALUE`

Set a configuration key to a value.

```bash
$ abc config set defaults.output json
✓ Set defaults.output = json

$ abc config set defaults.region za-cpt
✓ Set defaults.region = za-cpt

$ abc config set contexts.myorg.endpoint https://api.myorg.example
✓ Set contexts.myorg.endpoint = https://api.myorg.example
```

**Supported keys:**

| Key | Description | Example |
|-----|-------------|---------|
| `active_context` | Active context name | `org-a-za-cpt` |
| `defaults.output` | Default output format | `json`, `yaml`, `table` |
| `defaults.region` | Default region for all commands | `za-cpt` |
| `contexts.<name>.endpoint` | API endpoint URL | `https://api.example.com` |
| `contexts.<name>.upload_endpoint` | Tus upload endpoint URL | `https://uploads.example.com/files/` |
| `contexts.<name>.upload_token` | Tus upload token | `s.abc123...` |
| `contexts.<name>.access_token` | Access token | `eyJ...` |
| `contexts.<name>.cluster` | Cluster ID/name | `dev-cluster` |
| `contexts.<name>.organization_id` | Organization ID | `org-a` |
| `contexts.<name>.workspace_id` | Default workspace | `ws-org-a-01` |
| `contexts.<name>.region` | ABC / workspace region label (not Nomad RPC region) | `za-cpt` |
| `contexts.<name>.admin.services.nomad.nomad_addr` | Node Nomad API URL (set by infra) | `http://10.70.185.46:4646` |
| `contexts.<name>.admin.services.nomad.nomad_token` | Nomad ACL token (set by infra) | `s.123...` |
| `contexts.<name>.admin.services.nomad.nomad_region` | Nomad scheduler region if required | `global` |
| `contexts.<name>.admin.services.tusd.http` | tusd tus upload base URL (set by capabilities sync) | `http://10.0.0.1:8080` |
| `contexts.<name>.admin.services.minio.endpoint` | MinIO S3 API base URL | `http://10.0.0.1:9000` |
| `contexts.<name>.admin.services.rustfs.endpoint` | RustFS S3 API base URL | `http://10.0.0.1:9100` |
| `contexts.<name>.admin.services.vault.http` | Vault API base URL | `http://10.0.0.1:8200` |
| `contexts.<name>.admin.services.grafana.http` | Grafana HTTP URL | `http://10.0.0.1:3000` |
| `contexts.<name>.admin.services.prometheus.http` | Prometheus HTTP URL | `http://10.0.0.1:9090` |
| `contexts.<name>.admin.services.traefik.http` | Traefik dashboard URL | `http://10.0.0.1:8888` |
| `contexts.<name>.admin.services.terraform.deploy_dir` | Working directory for `terraform` CLI | `/path/to/tf/project` |
| `contexts.<name>.admin.services.terraform.workspace` | Terraform workspace name | `prod` |
| `contexts.<name>.admin.services.terraform.vars` | Extra `TF_VAR_*` overrides (map) | `{region: za-cpt}` |
| `contexts.<name>.admin.services.pulumi.deploy_dir` | Working directory for `pulumi` CLI | `/path/to/pulumi/project` |
| `contexts.<name>.admin.services.pulumi.stack` | Pulumi stack name | `prod` |
| `contexts.<name>.admin.services.pulumi.access_token` | Pulumi SaaS access token (if used) | `pul-...` |
| `contexts.<name>.admin.services.pulumi.config_passphrase` | Passphrase for local Pulumi state encryption | `hunter2` |

### `config get KEY`

Print the value of a configuration key (pipe-safe, no colored output).

```bash
$ abc config get defaults.output
json

$ abc config get active_context
org-a-za-cpt
```

### `config list`

Display all configuration keys and values in table format.
Access tokens are masked for security.

```bash
$ abc config list
KEY                                    VALUE
active_context                         org-a-za-cpt
defaults.output                        json
defaults.region                        za-cpt
contexts.org-a-za-cpt.endpoint        https://api.org-a.example
contexts.org-a-za-cpt.access_token    eyJ...•••• (masked)
```

### `config unset KEY`

Clear a configuration key, reverting to environment variables or built-in defaults.

```bash
$ abc config unset defaults.output
✓ Unset defaults.output

$ abc config unset contexts.myorg.region
✓ Unset contexts.myorg.region
```

---

## `auth context`

Manage saved authentication contexts. Contexts are stored in `~/.abc/config.yaml` under `contexts.<name>`.

Example config file:
```yaml
version: "1"
active_context: dev
contexts:
  dev:
    endpoint: "https://dev.abc-cluster.cloud"
    upload_endpoint: "https://dev.abc-cluster.cloud/files/"
    upload_token: "s.dev-upload-token"
    access_token: "eyJ..."
    cluster: "dev-cluster"
    organization_id: "org-dev"
    workspace_id: "ws-dev"
    region: "za-cpt"
  staging:
    endpoint: "https://staging.abc-cluster.cloud"
    upload_endpoint: "https://staging.abc-cluster.cloud/files/"
    access_token: "eyJ..."
    cluster: "staging-cluster"
    organization_id: "org-staging"
    workspace_id: "ws-staging"
    region: "eu-cpt"
defaults:
  output: "table"
  region: "za-cpt"
```

### `auth context list`

List all saved contexts and the active context.

```bash
$ abc auth context list
```

### `auth context show [name]`

Show details for the active context or a named context.

```bash
$ abc auth context show
$ abc auth context show org-a-za-cpt
```

### `auth context use <name>`

Switch the active context.

```bash
$ abc auth context use org-a-za-cpt
```

### `auth context add <name>`

Add a new named context and make it active. If `--upload-endpoint` is omitted, `upload_endpoint` is set to `<endpoint>/files/` (normalized, no `//` in the path).

```bash
$ abc auth context add dev \
  --endpoint https://dev.abc-cluster.cloud \
  --access-token "TOKEN" \
  --organization-id org-dev \
  --workspace-id ws-dev \
  --region za-cpt
```

Optional tus overrides:

```bash
$ abc auth context add dev \
  --endpoint https://dev.abc-cluster.cloud \
  --upload-endpoint https://uploads.dev.example/files/ \
  --upload-token "UPLOAD_TOKEN" \
  --access-token "TOKEN"
```

### `auth context delete <name>`

Delete a saved context from the config file.

```bash
$ abc auth context delete org-a-za-cpt
```

---

## `secrets`

Manage secrets across three backends: **local** (AES-256-GCM in `~/.abc/config.yaml`), **nomad** (Nomad Variables, encrypted at rest), and **vault** (HashiCorp Vault KV v2).

**Backend selection:** use `--backend local|nomad|vault` (default: `local`). On abc-nodes contexts the backend is usually `nomad` or `vault` depending on what is running; use `abc cluster capabilities sync` to detect which is available.

**Persistent flags** (all `secrets` subcommands):

| Flag | Default | Description |
|------|---------|-------------|
| `--backend` | `local` | Secret backend: `local`, `nomad`, or `vault` |
| `--namespace` | the context's group / `default` | Nomad namespace (nomad and vault backends). Jobs look for secrets in their group's namespace |
| `--nomad-addr` | context / env | Nomad API address override |
| `--nomad-token` | context / env | Nomad ACL token override |
| `--region` | context / env | Nomad RPC region override |
| `--vault-addr` | config / `VAULT_ADDR` / `127.0.0.1:8200` | Vault API address override |
| `--vault-token` | `VAULT_TOKEN` env | Vault token override |

### `secrets init`

Generate `defaults.crypt_password` and `defaults.crypt_salt` in the config file when they are not already set (local backend only). Requires `--unsafe-local`.

| Flag | Description |
|------|-------------|
| `--unsafe-local` | Required — allow writing crypt defaults to local config |
| `--force` | Regenerate password and salt even if both are already present |

```bash
abc secrets init --unsafe-local
abc secrets init --unsafe-local --force   # rotate stored crypt material
```

### `secrets set KEY VALUE`

Store a secret. For the local backend, requires `--unsafe-local`. For nomad/vault backends, requires a token with write permissions.

```bash
# Local (AES-256-GCM in config file)
abc secrets set aws-key "AKIAIOSFODNN7EXAMPLE" --unsafe-local

# Nomad Variables (abc-nodes)
abc secrets set my-key "s3cr3t" --backend nomad

# Vault KV v2 (abc-nodes with Vault)
export VAULT_TOKEN=<root-token>
abc secrets set my-key "s3cr3t" --backend vault
```

### `secrets get KEY`

Retrieve a secret value.

```bash
abc secrets get aws-key --unsafe-local
abc secrets get my-key --backend nomad
abc secrets get my-key --backend vault
```

> **Note (nomad backend):** Secrets stored in Nomad Variables are ACL-protected. Non-admin tokens receive a 403 with instructions to use `abc secrets ref` instead.

### `secrets list`

List stored secret keys (and values with `--unsafe-local` for the local backend).

```bash
$ abc secrets list                          # local: key names only
$ abc secrets list --unsafe-local           # local: keys + decrypted values
$ abc secrets list --backend nomad          # nomad: lists abc/secrets/<namespace>/* paths
$ abc secrets list --backend vault          # vault: lists secret/metadata/abc/<namespace>/ keys
```

### `secrets delete KEY`

Delete a secret.

```bash
abc secrets delete aws-key --unsafe-local
abc secrets delete my-key --backend nomad
abc secrets delete my-key --backend vault
```

### `secrets ref KEY`

Print the Nomad template HCL snippet to read a secret at runtime inside a Nomad job allocation. The secret value is never exposed in plaintext through the CLI.

```bash
$ abc secrets ref my-key --backend nomad
{{ with nomadVar "abc/secrets/su-mbhg-hostgen/my-key" }}{{ index . "value" }}{{ end }}

$ abc secrets ref my-key --backend vault
{{ with secret "secret/data/abc/su-mbhg-hostgen/my-key" }}{{ .Data.data.value }}{{ end }}
```

Use these snippets in hand-written job template blocks, `#ABC --secret` / `--secret-file` in [`job run`](#job-run), or `secret://name` in pipeline params (see [`pipeline run`](#pipeline-run) below) — the last two translate automatically.

`secrets list` shows only the secrets your own token may read: Nomad silently filters
variables by ACL, so a secret written with an admin token may exist even when the list is empty.

### `secrets backend setup`

Create the Nomad ACL policy that lets job allocations read secrets at runtime (nomad backend only). Run once per namespace. Requires a token with `acl:write` (management).

```bash
abc secrets backend setup --backend nomad --namespace su-everest-nf
# Creates policy "abc-secrets-alloc-read-su-everest-nf": read on abc/secrets/su-everest-nf/*,
# attached (JobACL) to every job in that namespace
```

**Local backend encryption details:**

- Algorithm: AES-256-GCM with random nonce per secret
- Key derivation: scrypt (16384, 8, 1) — same as `abc data encrypt/decrypt`
- Environment variables: `ABC_CRYPT_PASSWORD` (required), `ABC_CRYPT_SALT` (optional)
- Offline: No network, no external KMS — suitable for air-gapped environments
- Storage: `~/.abc/config.yaml` under the `secrets` section (encrypted)

---

## `submit` (removed)

> **Removed.** The unified `abc submit` auto-dispatch entry point is no longer
> a command. Call the underlying verb directly:
>
> | Target | Use |
> |--------|-----|
> | Nextflow pipeline (saved name or `owner/repo` / URL) | [`abc pipeline run`](#pipeline-run) |
> | nf-core module (e.g. `nf-core/modules/bwa/mem`) | [`abc module run`](#module-run) |
> | Local batch script | [`abc job run`](#job-run) |
>
> Map the old flags: `--input` → `--param input=…` / `--params-file`,
> `--output` → `--param outdir=…`, and `--cores`/`--mem`/`--time` are `#ABC`
> preamble directives for `abc job run`.

---

## `pipeline run`

Submit a Nextflow pipeline as a head job on Nomad. The positional argument is either a saved
pipeline name (stored in Nomad Variables via `pipeline add`) or a GitHub/GitLab URL for an
ad-hoc run.

```
abc pipeline run <name-or-url> [flags]
```

### Flags

| Flag                  | Description                                                         | Default |
|-----------------------|---------------------------------------------------------------------|---------|
| `--params-file`       | YAML or JSON file with Nextflow pipeline parameters                 |         |
| `--param`             | Inline parameter override `key=value` (repeatable; merged on top of `--params-file`) | |
| `--revision`          | Pipeline revision (branch, tag, or commit SHA)                      |         |
| `--profile`           | Nextflow config profile(s), comma-separated                         |         |
| `--config`            | Extra Nextflow config file to merge into the run                    |         |
| `--plugin`            | Pin a Nextflow plugin to a version, `id@version` (repeatable), e.g. `--plugin nf-nomad@0.4.4`. Plugins otherwise default to pinned stable releases (`nf-nomad` 0.4.4 / `nf-nomad-s5cmd` 0.1.10). | |
| `--project`           | Override active project (slug or ID); `--no-project` disables       |         |
| `--investigation`     | Override active investigation (slug or ID); `--no-investigation` disables | |
| `--head-pool`         | Nomad node-pool for the pipeline head (defaults to context's `head_pool`, typically `platform`) | |
| `--worker-pool`       | Nomad node-pool for nf-nomad workers (defaults to context's `worker_pool`, typically `compute`) | |
| `--wave`              | Enable Wave container augmentation (routes to `abc-wave` if healthy, else falls back to `wave.seqera.io`) | |
| `--fusion`            | Enable Fusion filesystem alongside Wave (requires `--wave` and an `s3://` work dir) | |
| `--scratch-gb`        | Scratch storage reservation (GB) for accounting/emissions reporting |         |
| `--name`              | Name used in the Nomad job name, after the run tag                   | the pipeline |
| `--resume`            | Append `-resume` to the `nextflow run` command (checkpoint restart) |         |
| `--wait`              | Block until the head job completes                                  |         |
| `--logs`              | Stream head job logs after submit                                   |         |
| `--dry-run`           | Print generated HCL without submitting                              |         |
| `--estimate`          | Show what earlier runs of this pipeline cost, without submitting    |         |
| `--downloads`         | With `--estimate`: how many times the results will be downloaded    | `1`     |
| `--share`             | Make the derived work dir and results readable by the group (same as `--visibility=group`) | |
| `--visibility`        | Who can read the derived work dir and results: `user` or `group`    | `user`  |
| `--node`              | Pin the head job to a node; add `--pin-workers` to pin the tasks too |        |
| `--worker-exclude-host` | Keep every task off this node (repeatable)                        |         |
| `--singularity`, `--apptainer` | Use that container runtime instead of Docker               |         |
| `--disk`              | Head job disk in MB                                                 | `4096`  |
| `--env`               | Pass an environment variable to the head job, `KEY=VALUE` or `KEY` (repeatable) | |
| `--git-token`         | `GITHUB_TOKEN` for cloning a private pipeline                       |         |
| `--wave-endpoint`     | Wave endpoint to use instead of the routed one                      |         |

> **`--nf-plugin-version` was removed** — pin the plugin with `--plugin nf-nomad@<v>` instead (plugins otherwise default to the newest published release via the bare id). The legacy `--nf-version`, `--datacenter`, `--work-dir`, `--cpu`, and `--memory` flags still work but are now hidden from `--help`; prefer node-pool placement (`--head-pool` / `--worker-pool`) and auto-derived work dirs. Run `abc pipeline run --help` for the full current flag set.

### Secret params (`secret://name`)

On **abc-nodes** contexts, param values that start with `secret://` are automatically translated to Nomad template references before the job is submitted. The secret is resolved at alloc start inside the allocation — the plaintext is never passed through the CLI.

The backend is determined by `capabilities.secrets` in the active context (set by `abc cluster capabilities sync`):
- `nomad` → `{{ with nomadVar "abc/secrets/<namespace>/name" }}{{ index . "value" }}{{ end }}`
- `vault` / `vault+sealed` → `{{ with secret "secret/data/abc/<namespace>/name" }}{{ .Data.data.value }}{{ end }}`

```yaml
# params.yaml
input: "secret://s3-input-key"
outdir: "s3://my-bucket/results"
```

```bash
abc pipeline run rnaseq --params-file params.yaml
# → secret://s3-input-key is rewritten to the nomadVar/vault template ref at submission time
```

### Examples

```bash
# Run a saved pipeline by name
abc pipeline run rnaseq --params-file params.yaml

# Ad-hoc run from GitHub
abc pipeline run https://github.com/nf-core/rnaseq --revision 3.14

# Pin a plugin version and choose node pools for a large run
abc pipeline run nf-core/rnaseq \
  --params-file params.yaml \
  --plugin nf-nomad@0.4.4 \
  --worker-pool compute \
  --profile test,docker \
  --wait

# Dry-run to inspect the generated HCL (including translated secret refs)
abc pipeline run rnaseq --params-file params.yaml --dry-run
```

---

## Pipeline lifecycle

Pipelines are stored as JSON in Nomad Variables at `nomad/pipelines/<name>` and can be versioned,
exported, and imported.

### `pipeline add <repository>`

Save a pipeline configuration to the cluster.

```
abc pipeline add <repository> --name <name> [flags]
```

| Flag                  | Description                                              |
|-----------------------|----------------------------------------------------------|
| `--name`              | Pipeline name (**required**)                             |
| `--description`       | Human-readable description                               |
| `--revision`          | Default git revision                                     |
| `--profile`           | Default Nextflow profile(s), comma-separated             |
| `--work-dir`          | Default work directory                                   |
| `--config`            | Default extra Nextflow config file                       |
| `--params-file`       | Default pipeline parameters (YAML/JSON)                  |
| `--nf-version`        | Default Nextflow Docker image tag                        |
| `--nf-plugin-version` | Default nf-nomad plugin version                          |
| `--cpu`               | Default head job CPU in MHz                              |
| `--memory`            | Default head job memory in MB                            |
| `--datacenter`        | Default Nomad datacenter(s) (repeatable)                 |

```bash
abc pipeline add https://github.com/nf-core/rnaseq \
  --name rnaseq \
  --revision 3.14 \
  --profile test,docker
```

### `pipeline list`

List all saved pipelines.

```bash
abc pipeline list
```

### `pipeline show <name>`

Show full details of a saved pipeline, including all stored defaults. (`info` is kept as an alias.)

```bash
abc pipeline show rnaseq
abc pipeline show rnaseq --json
```

### `pipeline update <name>`

Update the default configuration of a saved pipeline. Only flags that are explicitly provided
are changed; omitted flags keep their existing value.

```
abc pipeline update <name> [flags]
```

Accepts the same flags as `pipeline add` (except `--name`).

```bash
abc pipeline update rnaseq --revision 3.15
abc pipeline update rnaseq --cpu 2000 --memory 4096
```

### `pipeline delete <name>`

Remove a saved pipeline from the cluster. By default only the spec (Nomad Variables entry) is deleted.

| Flag | Description |
|------|-------------|
| `--yes` | Skip confirmation prompt |
| `--with-data` | Also delete associated MinIO data buckets |
| `--with-jobs` | Also stop and purge Nomad jobs for this pipeline |

```bash
abc pipeline delete rnaseq
abc pipeline delete rnaseq --yes           # skip confirmation
abc pipeline delete rnaseq --with-data --with-jobs --yes
```

### `pipeline export <name> [output-file]`

Export a saved pipeline configuration to YAML. Useful for version control and cluster migration.

```bash
abc pipeline export rnaseq              # prints YAML to stdout
abc pipeline export rnaseq rnaseq.yaml  # writes to file
```

### `pipeline import <file>`

Import a pipeline configuration from a YAML file.

```bash
abc pipeline import rnaseq.yaml
abc pipeline import rnaseq.yaml --name rnaseq-v2   # override name
```

### `pipeline params <name>`

Show the parameter schema for a saved pipeline.

| Flag | Description |
|------|-------------|
| `--json` | Output params as JSON |

```bash
abc pipeline params rnaseq
```

---

## `module run`

Generate and run an nf-core module driver pipeline using
[nf-pipeline-gen](https://github.com/abc-cluster/nf-pipeline-gen) as a two-phase Nomad batch job.

**Phase 1 (prestart task):** Downloads the nf-pipeline-gen release JAR, fetches the nf-core/modules
tree, then runs `java -jar … module … --outdir … --force` (and **`--no-run-manifest`** when you pass
`--pipeline-gen-no-run-manifest` to `abc module run`) so the driver directory is regenerated idempotently
before the main task starts.

**Phase 2 (main task):** Runs the generated driver with Nextflow on the cluster.

```
abc module run <nf-core/module> [flags]
```

### Flags

| Flag                    | Description                                                              | Default |
|-------------------------|--------------------------------------------------------------------------|---------|
| `--name`                | Override Nomad job name                                                   | `module-<slug>` |
| `--profile`             | Nextflow profile(s) for the generated driver run (auto-includes `test` when `--test` is set) | `test` |
| `--test`                | Run the module's bundled `tests/main.nf.test` fixtures; forces `test` profile and ignores `--params-file` inputs |  |
| `--samplesheet`         | Local CSV samplesheet; staged into prestart and validated against the module's `meta.yml`. Scaffold one with `abc module samplesheet emit`. |  |
| `--params-file`         | Optional `params.yml` to pass to nf-pipeline-gen (default: auto-generated from `meta.yml`) |         |
| `--config-file`         | Optional `module.config` for nf-pipeline-gen                              |         |
| `--driver`              | Nomad task driver for prestart + run tasks (`docker` or `containerd-driver`) | `docker` |
| `--host-volume`         | Name of the Nomad host volume to mount as the shared work dir            | `scratch` |
| `--project`             | Override active project (slug or ID); `--no-project` disables             |         |
| `--investigation`       | Override active investigation (slug or ID); `--no-investigation` disables |         |
| `--scratch-gb`          | Scratch storage reservation (GB) for accounting/emissions reporting       |         |
| `--s3-access-key` / `--s3-secret-key` | S3 credentials for the generated driver (fall back to `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY`) | |
| `--pipeline-gen-url-base` | Direct URL base for the nf-pipeline-gen JAR (skips GitHub)              |         |
| `--pipeline-gen-jar-url` | Complete JAR URL (overrides `--pipeline-gen-url-base`); auto-resolved from the context's `abc admin tools push nf-pipeline-gen` artifact when unset | |
| `--nf-plugin-zip-url`   | Optional URL to a Nextflow plugin `.zip` fetched before launching nextflow (e.g. a patched nf-nomad) | |
| `--wait`                | Block until the module run job completes                                  |         |
| `--logs`                | Stream module run logs after submit                                       |         |
| `--dry-run`             | Print generated HCL without submitting                                    |         |

> The default profile is now `test` (was `nomad,test`). `--minio-endpoint` was removed. The legacy `--work-dir`, `--output-prefix`, `--module-revision`, `--pipeline-gen-repo`, `--pipeline-gen-version`, `--nf-version`, `--nf-plugin-version`, `--cpu`, `--memory`, `--datacenter`, and `--github-token` flags still work but are now hidden from `--help`. Run `abc module run --help` for the full current set.

### Examples

```bash
# Run the bwa/mem module
abc module run nf-core/modules/bwa/mem

# Run the module's bundled tests and wait for completion
abc module run nf-core/modules/fastqc --test --wait

# Run with a local samplesheet (validated against the module's meta.yml)
abc module run nf-core/modules/samtools/sort \
  --samplesheet ./samplesheet.csv

# Dry-run to inspect generated HCL
abc module run nf-core/modules/bwa/mem --dry-run

# Supply params/config for nf-pipeline-gen (typical for real inputs)
abc module run nf-core/modules/fastqc \
  --params-file ./params.yml \
  --config-file ./module.config

# Omit run-manifest.json in the driver (smaller tree; less metadata on disk)
abc module run nf-core/modules/fastqc \
  --params-file ./params.yml \
  --config-file ./module.config \
  --pipeline-gen-no-run-manifest
```

For **multiple drivers from one params/config** (tool comparison on the same dataset), run
[`nf-pipeline-gen` `matrix`](https://github.com/abc-cluster/nf-pipeline-gen) locally or in CI; `abc module run`
still submits a **single** module per Nomad job.

---

## `job run`

Parse `#ABC`/`#NOMAD` preamble directives from an annotated shell script and produce a Nomad HCL
batch job spec. Jobs are submitted by default. Use `--no-submit` to print generated HCL only.

```
abc job run <script> [flags]
```

### Submission flags

| Flag            | Description                                                  |
|-----------------|--------------------------------------------------------------|
| `--submit`      | Submit the job to Nomad (default: true)                      |
| `--no-submit`   | Generate HCL only (do not submit)                            |
| `--dry-run`     | Plan the job server-side without submitting                  |
| `--watch`       | Stream logs immediately after submission                      |
| `--output-file` | Write generated HCL to a file instead of stdout              |
| `--ssh`         | Execute the job on a remote host via SSH instead of Nomad    |
| `--ssh-timeout` | Timeout for SSH job execution (e.g. `30m`, `2h`); `0` = none |

### Scheduler flags (Class 1)

These flags configure Nomad HCL stanza fields and can also be set via script preamble directives.

| Flag                            | Preamble directive                  | Description                                                       |
|---------------------------------|-------------------------------------|-------------------------------------------------------------------|
| `--name`                        | `--name=<string>`                   | Job name (default: script filename stem)                          |
| `--namespace`                   | `--namespace=<string>`              | Nomad namespace                                                   |
| `--region`                      | `--region=<string>`                 | Nomad region                                                      |
| `--dc`                          | `--dc=<datacenter>`                 | Target datacenter (repeatable)                                    |
| `--priority`                    | `--priority=<1-100>`                | Scheduler priority (default: 50)                                  |
| `--nodes`                       | `--nodes=<int>`                     | Parallel group instances / array width (default: 1)               |
| `--cores`                       | `--cores=<int>`                     | CPU cores per task                                                |
| `--mem`                         | `--mem=<size>[K\|M\|G]`             | Memory per task (e.g. `4G`, `512M`)                               |
| `--gpus`                        | `--gpus=<int>`                      | GPU count (nvidia/gpu device plugin)                              |
| `--time`                        | `--time=<HH:MM:SS>`                 | Walltime limit; wraps command in `timeout(1)`                     |
| `--chdir`                       | `--chdir=<path>`                    | Working directory inside the task sandbox                         |
| `--driver`                      | `--driver=<string>`                 | Task driver: `exec` (default), `hpc-bridge`, `docker`, `containerd` |
| `--depend`                      | `--depend=<complete:job-id>`        | Block on another job via prestart lifecycle hook                  |
| `--output`                      | `--output=<filename>`               | Tee stdout to `$NOMAD_TASK_DIR/<filename>`                        |
| `--error`                       | `--error=<filename>`                | Tee stderr to `$NOMAD_TASK_DIR/<filename>`                        |
| `--conda`                       | `--conda=<spec>`                    | Conda spec (meta `abc_conda`; no automatic conda wrapper)         |
| `--runtime`                     | `--runtime=<kind>`                  | Software stack provisioner: `pixi-exec` (alias `pixi`), `micromamba-exec` (alias `micromamba`/`mamba`), `wave-exec` (alias `wave`). Orthogonal to `--driver`. See [Software stack](#software-stack-runtime-and-from-file). |
| `--from-file`                   | `--from-file=<path>`                | Local path to the runtime's definition file: Pixi → `pixi.toml`/`pixi.lock`, micromamba → `environment.yml`, wave → `environment.yml`. (Deprecated alias: `--from`.) |
| `--shell`                       | `--shell=<name-or-path>`            | Script interpreter override: bare name (`bash`, `sh`, `dash`, …) → `/bin/<name>`, absolute path used verbatim. OCI drivers default to `/bin/sh`; host drivers default to `/bin/bash`. See [Shell override](#shell-override). |
| `--task-tmp`                    | `--task-tmp`                        | Task-local temp: `TMPDIR`/`TMP`/`TEMP` → `${NOMAD_TASK_DIR}/tmp` (see [below](#task-workspace-temp)) |
| `--hpc-compat-env`              | `--hpc_compat_env`                  | Inject legacy `SLURM_*` / `PBS_*` compatibility aliases           |
| `--no-network`                  | `--no-network`                      | Disable network access (Nomad mode = `"none"`)                    |
| `--port`                        | `--port=<label>`                    | Named dynamic port; injects `NOMAD_IP/PORT/ADDR_<label>`          |
| `--constraint=<attr><op><val>`  | `--constraint=<attr><op><val>`      | Nomad placement constraint (repeatable). Ops: `== != =~ !~ < <= > >=` |
| `--affinity=<expr>[,weight=N]`  | `--affinity=<expr>[,weight=N]`      | Nomad placement affinity (repeatable)                             |
| `--spread`                      | `--spread`                          | Emit a Nomad `spread` stanza on `${node.unique.id}`; best-effort 1-per-node distribution for scatter jobs |
| `--reservation=<name>`          | `--reservation=<name>`              | SLURM reservation name (`--driver=slurm` or `hpc-bridge`)        |
| `--slurm-extra=<arg>`           | `--slurm-extra=<arg>`               | Extra `sbatch` argument (repeatable); e.g. `--slurm-extra='--qos=high'` |
| *(preamble only)*               | `--driver.config.<key>=<val>`       | Arbitrary driver config field                                     |

#### Reschedule flags

| Flag                    | Preamble directive                  | Description                               |
|-------------------------|-------------------------------------|-------------------------------------------|
| `--reschedule-mode`     | `--reschedule-mode=<delay\|fail>`   | Reschedule policy mode                    |
| `--reschedule-attempts` | `--reschedule-attempts=<int>`       | Maximum reschedule attempts               |
| `--reschedule-interval` | `--reschedule-interval=<duration>`  | Reschedule evaluation window (e.g. `30s`) |
| `--reschedule-delay`    | `--reschedule-delay=<duration>`     | Base reschedule delay (e.g. `5s`)         |
| `--reschedule-max-delay`| `--reschedule-max-delay=<duration>` | Maximum reschedule delay (e.g. `1m`)      |

### Software stack: runtime and from-file

These options configure **how dependencies are provisioned for your script**, separately from **`--driver`** (how Nomad launches the task — `exec`, `containerd-driver`, `docker`, etc.). Three runtimes are wired up:

| Runtime | Alias | `--from-file` extension | What it does |
|---|---|---|---|
| `pixi-exec` | `pixi` | `pixi.toml` or `pixi.lock` | Re-execs your script under `pixi run` against the manifest, so the body runs inside Pixi's project environment. |
| `micromamba-exec` | `micromamba`, `mamba` | `environment.yml` / `environment.yaml` | Creates a per-task conda environment from the YAML, activates it, then runs your script. |
| `wave-exec` | `wave` | `environment.yml` / `environment.yaml` | Asks the Wave service to build a container image containing the env, then runs your script in that image. (Cluster-side feature; requires a configured Wave endpoint.) |

**Two flags, both required when a runtime is selected:**

| Preamble directive | CLI flag | Description |
|---|---|---|
| `--runtime=<kind>` | `--runtime=<kind>` | Stack provisioner. Use the canonical name (`pixi-exec`, `micromamba-exec`, `wave-exec`) or one of the aliases above. |
| `--from-file=<path>` | `--from-file=<path>` | Local path to the environment definition file. Read at submit time and embedded as a Nomad template under `local/`. Aligns with `--from-file` on `abc auth context add`. (Deprecated alias: `--from`.) |

**Resolution:** After `--driver` is chosen, the CLI checks runtime × driver compatibility, then **rewrites the embedded script** so the task re-invokes itself through the runtime's wrapper. The user-visible UX is unchanged — submit a bash script, it runs.

**Directive precedence:** CLI flag > `#ABC` preamble > params-file (same rule as every other `job run` setting).

#### Pixi (`pixi-exec`)

The CLI prepends a guard to the embedded script that runs:

```
pixi run --manifest-path "${NOMAD_TASK_DIR}/local/<pixi-file>" \
    -- /bin/sh "${NOMAD_TASK_DIR}/local/<scriptname>" "$@"
```

so the preamble and body execute inside the **default** environment for that manifest. (`pixi exec` does not support `--manifest-path` in current releases; workspace-bound execution uses `pixi run`.)

When you point `--from-file` at a **`pixi.lock`** instead of `pixi.toml`, the wrapper passes `--locked` to `pixi install`, giving bit-for-bit reproducibility across runs.

**Allowed Nomad task drivers with `pixi-exec`:** `exec`, `exec2`, `raw_exec`, `docker`, `containerd-driver`, `podman`, `singularity`, `hpc-bridge`. The cluster image or host must provide the `pixi` binary on `PATH` — if it doesn't, the wrapper downloads it once into the task directory using the URL configured at `contexts.<name>.admin.tools.pixi_url` (cluster-side setup; the operator runs `abc admin tools push pixi` to populate this).

**Not supported with `pixi-exec`:** `slurm`, `pbs` — those bridges run your script inline on the host scheduler, so there is no task-local copy to re-exec under Pixi.

**Worked example** — a small bioinformatics workload pinned via `pixi.lock`:

```bash
mkdir myproj && cd myproj
pixi init                                                       # creates pixi.toml
pixi add --feature bio --platform linux-64 samtools fastqc      # adds + resolves
pixi install --locked --feature bio                             # writes pixi.lock

cat > run.sh <<'EOF'
#!/bin/bash
#ABC --name=qc-batch
#ABC --runtime=pixi-exec
#ABC --from-file=pixi.lock
#ABC --driver=containerd
#ABC --driver.config.image=docker.io/library/debian:12-slim
#ABC --cores=4
#ABC --mem=8G
set -euo pipefail
samtools --version | head -1
fastqc --version
EOF

abc job run run.sh
```

(The `debian:12-slim` image is just a stable rootfs — Pixi brings in samtools/fastqc itself, so the image doesn't need them.)

**Edge cases:**

- **`--no-network`** is rejected with `pixi-exec` (Pixi needs network to solve/download).
- **`--conda` / `#ABC --conda`** is rejected together with `pixi-exec` (pick one stack).
- **`#ABC --pixi`** (the bare meta hint) is still accepted as a label only; it does NOT turn on automatic wrapping. Use `--runtime=pixi-exec` + `--from-file=…` for that.
- **Relative `--from-file`** is resolved on the **submit-side** filesystem at job-run time. The file content is embedded into a Nomad template under `local/`, so the cluster never reads the path again — but spelling errors at submit time fail loudly there.

#### Micromamba (`micromamba-exec`)

Creates a per-task conda environment from an `environment.yml`, activates it, and runs your script inside. Best for workloads where pinned conda packages (especially bioconda) are the right packaging story and you don't already have a Pixi project set up.

The wrapper that gets prepended to your script runs:

```
micromamba create -y -p "${NOMAD_TASK_DIR}/conda-env" \
    --file "${NOMAD_TASK_DIR}/local/<env-yaml>"
eval "$(micromamba shell hook --shell bash)"
micromamba activate "${NOMAD_TASK_DIR}/conda-env"
```

then re-execs your script. The environment is task-local — created fresh per allocation, destroyed when the task ends.

**Allowed Nomad task drivers:** same set as pixi-exec — `exec`, `exec2`, `raw_exec`, `docker`, `containerd-driver`, `podman`, `singularity`, `hpc-bridge`. The `micromamba` binary is fetched per-task from the URL at `contexts.<name>.admin.tools.micromamba_url` (operator-pushed via `abc admin tools push micromamba`), so the cluster image doesn't need it preinstalled.

**Cleanup:** `#ABC --mamba-cleanup` (or `--mamba-cleanup` on the CLI) `rm -rf`s the env directory on exit. Off by default — on shared host filesystems the cached env can shave many seconds off the next run. Turn it on for one-shot jobs.

**Worked example:**

```bash
cat > environment.yml <<'EOF'
name: bio
channels:
  - conda-forge
  - bioconda
dependencies:
  - samtools=1.20
  - fastqc=0.12.1
  - python=3.12
EOF

cat > qc.sh <<'EOF'
#!/bin/bash
#ABC --name=qc-mamba
#ABC --runtime=micromamba-exec
#ABC --from-file=environment.yml
#ABC --driver=containerd
#ABC --driver.config.image=docker.io/library/debian:12-slim
#ABC --cores=4
#ABC --mem=8G
#ABC --mamba-cleanup
set -euo pipefail
samtools --version | head -1
fastqc --version
python -c 'import sys; print("python", sys.version.split()[0])'
EOF

abc job run qc.sh
```

**Edge cases:**

- **`--no-network`** is rejected with `micromamba-exec` (conda needs network to download packages).
- **`--conda` / `#ABC --conda`** is rejected together with `micromamba-exec` (two stacks; the legacy `--conda` flag predates `--runtime` and only writes a meta label — `--runtime=micromamba-exec` does the actual provisioning).

#### Wave (`wave-exec`)

Asks the [Seqera Wave](https://www.nextflow.io/docs/latest/wave.html) service to build a container image from an `environment.yml` at submit time, then runs your script in that image. The Wave-built image gets cached, so subsequent runs with the same env hash skip the build.

This runtime requires a **cluster-side Wave endpoint** — operators set its address as `admin.services.wave.http` in the context. If your context doesn't have a Wave endpoint, the runtime errors at submit time with a friendly note pointing at the setup command.

**Allowed Nomad task drivers:** `docker`, `containerd-driver`, `podman`, `singularity` (anything that runs OCI images). NOT supported on host-side drivers (`exec`, `exec2`, `raw_exec`) — Wave's whole point is to package the env *into* the image.

Worked example: identical preamble to the micromamba example above, with `--runtime=wave-exec` instead. The image you specify in `--driver.config.image` gets ignored — Wave decides the base image based on what's in the env.

#### Choosing between the three

| If you have… | …use |
|---|---|
| an existing Pixi project (`pixi.toml` + lockfile already in the repo) | `pixi-exec` (bit-for-bit reproducible via the lock) |
| an `environment.yml` from a colleague / a bioconda recipe | `micromamba-exec` (zero setup; runs anywhere a base rootfs works) |
| a need for a portable, content-addressed image that downstream users can pull | `wave-exec` (Wave builds + caches the image; subsequent runs skip the build) |

#### Common gotchas across all three

- **`--shell`** still applies. If your runtime-wrapper script uses bashisms (arrays, `[[ ]]`, process substitution), keep the default `/bin/bash` shell on host drivers. On OCI drivers (containerd-driver, docker, podman, singularity) the wrapper-script default is `/bin/sh` for image portability; if your script needs bash and the image ships it, add `#ABC --shell=bash`. See the *Shell override* section below.
- **Nomad meta** stamped on the job: `abc_runtime` (canonical runtime name), `abc_from_file` (the path passed to `--from-file`). These join the standard `abc_user_whoami`, `abc_user_id`, `abc_workspace`, `abc_tenant`, `abc_cli_version`, `abc_submitted_at` keys that every job carries — same key shape pipeline runs use, so jurist / Grafana / `nomad job inspect` queries pivot across both surfaces with one field name.
- **Submitted file is canonical**: the CLI reads `--from-file` at submit time and embeds the contents as a Nomad template. The cluster never reads the original path again, so a working `abc job run` doesn't depend on the original file staying in place after submission.

### Shell override

The CLI picks a default interpreter for the embedded script based on the task driver, then runs the script via `<shell> ${NOMAD_TASK_DIR}/<script>` (OCI drivers) or `<shell> local/<script>` (host drivers). Defaults:

| Driver | Default shell | Why |
|---|---|---|
| `docker`, `containerd-driver`, `podman`, `singularity` | `/bin/sh` | Image portability — alpine and other minimal images ship `sh` but not `bash`. The default works on every standard base image. |
| `exec`, `exec2`, `raw_exec`, `java`, `hpc-bridge`, `slurm`, `pbs` | `/bin/bash` | Host filesystem — bash is reliably present on the Nomad client agent. |

**Override** with `--shell=<name-or-path>`:

| Form | Resolved to |
|---|---|
| `--shell=bash` | `/bin/bash` |
| `--shell=sh` | `/bin/sh` |
| `--shell=dash` (any bare shell name) | `/bin/<name>` |
| `--shell=/usr/local/bin/fish` (absolute path) | used verbatim |

Shell-metacharacter values (`;`, `|`, `&`, `$()`, backticks, etc.) are rejected at directive-parse time — the value lands directly in the HCL `command` attribute, so this is a real security boundary.

**Worked examples:**

```bash
#ABC --driver=docker
#ABC --driver.config.image=docker.io/library/alpine:3.19
# default /bin/sh, alpine has it → works

#ABC --driver=docker
#ABC --driver.config.image=docker.io/library/ubuntu:24.04
#ABC --shell=bash
# ubuntu ships bash → opt back in for arrays, [[ ]], process substitution

#ABC --driver=exec
# host driver → defaults to /bin/bash without an override
```

If your script's first line is `#!/usr/bin/env bash`, the CLI does NOT consult the shebang when picking the interpreter — it uses `--shell` (or the driver default). To run a bash-only script on an OCI driver, write `#ABC --shell=bash` even if the shebang already declares bash.

### Driver alignment notes

Every OCI driver (`docker`, `containerd-driver`, `podman`, `singularity`) now produces equivalent user-visible behaviour for the standard `abc job run` UX:

- Same default shell (`/bin/sh`).
- Same in-container `$(hostname)` shape (`${NOMAD_SHORT_ALLOC_ID}` — 8-char Nomad alloc identifier).
- Same script-wrapping pattern (singularity uses an inlined `-c` body because apptainer doesn't bind `${NOMAD_TASK_DIR}` by default — from the user's side it's transparent).

**Auto-driver resolution** picks the safer option when you don't pin a driver:

| Hint | Resolves to (when both available) |
|---|---|
| `--driver=auto-container` | `containerd-driver` (rootless) over `docker` (root daemon) |
| `--driver=auto-exec` | `exec2` (dynamic non-root UID + landlock fs + zero caps) over `exec` (legacy) |

The priority order is configurable per-context via `contexts.<name>.job.driver.container_priority` and `…exec_priority` lists — see `abc config set --help`.

### Task workspace temp

The **`--task-tmp`** flag (or **`#ABC --task-tmp`** in the preamble) opts into a **writable scratch directory inside the task sandbox** for programs that respect `TMPDIR` (and related variables), instead of whatever the image or host defaults to.

| Source | Form |
|--------|------|
| CLI | `--task-tmp` (boolean) |
| Preamble | `#ABC --task-tmp` *(no value)* |
| Params file | `task-tmp: true` *(YAML boolean becomes the same as the CLI flag)* |

**Behavior:**

- Nomad **meta:** `abc_task_tmp=true`.
- Task **environment:** `TMPDIR`, `TMP`, and `TEMP` are set to `${NOMAD_TASK_DIR}/tmp` in the generated HCL.
- **Embedded script:** right after the shebang, the CLI inserts a small block that `mkdir -p`s that directory and exports the same variables for the shell session.

If you combine **`--task-tmp`** with **`--runtime=pixi-exec`**, the temp block is emitted **before** the Pixi re-exec guard so caches and downloads that honor `TMPDIR` stay on task-local disk.

### Runtime-exposure flags (Class 2)

These preamble directives inject the corresponding `NOMAD_*` variable into the task's environment
block so the script can read the value at execution time.

#### Task identity

| Preamble directive  | Env var injected       | Notes                                    |
|---------------------|------------------------|------------------------------------------|
| `--hpc_compat_env`  | `SLURM_*`, `PBS_*` aliases | Opt-in migration shim for legacy scripts |
| `--alloc_id`        | `NOMAD_ALLOC_ID`       | Unique per execution                     |
| `--short_alloc_id`  | `NOMAD_SHORT_ALLOC_ID` |                                          |
| `--alloc_name`      | `NOMAD_ALLOC_NAME`     | `<job>.<group>[<index>]`                 |
| `--alloc_index`     | `NOMAD_ALLOC_INDEX`    | 0-based; use to shard array jobs         |
| `--job_id`          | `NOMAD_JOB_ID`         |                                          |
| `--job_name`        | `NOMAD_JOB_NAME`       |                                          |
| `--parent_job_id`   | `NOMAD_JOB_PARENT_ID`  | Dispatched jobs only                     |
| `--group_name`      | `NOMAD_GROUP_NAME`     |                                          |
| `--task_name`       | `NOMAD_TASK_NAME`      |                                          |
| `--namespace`       | `NOMAD_NAMESPACE`      | Use without `=<value>` to expose env only|
| `--dc`              | `NOMAD_DC`             | Use without `=<value>` to expose env only|

#### Resources

| Preamble directive | Env var injected         | Notes                              |
|--------------------|--------------------------|------------------------------------|
| `--cpu_limit`      | `NOMAD_CPU_LIMIT`        | MHz                                |
| `--cpu_cores`      | `NOMAD_CPU_CORES`        | Use for `-t` in BWA/samtools/STAR  |
| `--mem_limit`      | `NOMAD_MEMORY_LIMIT`     | MB; use for JVM `-Xmx`             |
| `--mem_max_limit`  | `NOMAD_MEMORY_MAX_LIMIT` |                                    |

#### Directories

| Preamble directive | Env var injected      | Notes                              |
|--------------------|-----------------------|------------------------------------|
| `--alloc_dir`      | `NOMAD_ALLOC_DIR`     | Shared across the task group       |
| `--task_dir`       | `NOMAD_TASK_DIR`      | Per-task private scratch space     |
| `--secrets_dir`    | `NOMAD_SECRETS_DIR`   | In-memory, noexec                  |

### Package manager directives

| Preamble directive | Description |
|--------------------|-------------|
| `#ABC --conda=<spec>` | Conda environment label (`spec` = package name or env file path). Recorded as `abc_conda` in Nomad meta. Does not wrap the script automatically. |
| `#ABC --pixi` | Pixi hint; recorded as `abc_pixi=true` in Nomad meta. For automatic Pixi wrapping, use **`#ABC --runtime=pixi-exec`** and **`#ABC --from-file=…/pixi.toml`** (see [Software stack](#software-stack-runtime-and-from-file)). |
| `#ABC --task-tmp` | Task-local temp defaults (`TMPDIR`/`TMP`/`TEMP` under `${NOMAD_TASK_DIR}/tmp`). See [Task workspace temp](#task-workspace-temp). |

### Meta flags (Class 3)

| Flag / Directive       | Description                                                          |
|------------------------|----------------------------------------------------------------------|
| `--meta=<key>=<value>` | Nomad meta block entry (repeatable). Key is uppercased for env access as `NOMAD_META_<KEY>`. |

### Secret flags

| Flag / Directive | Description |
|------------------|-------------|
| `--secret=<ENV>=<name>` | Export the abc secret `<name>` (or `secret://<name>`) as `$ENV` in the task (repeatable). |
| `--secret-file=[<file>=]<name>` | Write the secret to `$NOMAD_SECRETS_DIR/<file>` (default `<file>` = `<name>`, mode `0400`, repeatable). Use for multi-line values such as an `rclone.conf`. |

Both read `abc/secrets/<namespace>/<name>` (the job's namespace) through a Nomad template when the
allocation starts, so the value never passes through the CLI and never appears in the submitted job
definition — `abc job run --no-submit` shows only the `nomadVar` reference. Env secrets are rendered
JSON-quoted into `secrets/abc-secrets.env`, so spaces, `#`, quotes and newlines survive; templates use
`change_mode = "noop"` so a rotated secret never restarts a running task. Not available with the
`slurm`/`pbs` drivers (they render no Nomad templates).

```bash
#!/bin/sh
#ABC --namespace=su-everest-nf
#ABC --driver=docker
#ABC --driver.config.image=rclone/rclone:1.68.2
#ABC --secret-file=rclone.conf=acacia-rclone-conf
#ABC --secret=RCLONE_S3_SECRET_ACCESS_KEY=acacia-sk
export RCLONE_CONFIG="$NOMAD_SECRETS_DIR/rclone.conf"
rclone lsd acacia:
```

Prerequisites: the secret exists (`abc secrets set <name> <value> --backend nomad --namespace <ns>`)
and the namespace's alloc-read policy is in place (`abc secrets backend setup --backend nomad
--namespace <ns>`, once, with a management token). If either is missing the task stays pending and
`abc job trace` shows `Missing: nomad.var.block(abc/secrets/<ns>/<name>@…)`.

### Params file

| Flag            | Description                                                        |
|-----------------|--------------------------------------------------------------------|
| `--params-file` | YAML file with directive key/value pairs (lowest priority after env vars). Nested keys are dot-flattened: `cores: 8` → `--cores=8`. Boolean values emit boolean flags only when true, e.g. `task-tmp: true` → `--task-tmp`. |

### Nomad connection flags

| Flag            | Env var        | Description             | Default                 |
|-----------------|----------------|-------------------------|-------------------------|
| `--nomad-addr`  | `NOMAD_ADDR`   | Nomad API base URL (paths like `/v1/jobs` are appended). Bare `http://host` gets port **4646**. The CLI also derives this from the active context when unset.        | `http://127.0.0.1:4646` |
| `--nomad-token` | `NOMAD_TOKEN`  | Nomad ACL token. The CLI derives this from the active context when unset.                                                                                              | *(unset)*               |
| `--region`      | `NOMAD_REGION` | Nomad **RPC** region (e.g. `global`). Not the same as `ABC_REGION` (sovereignty selector). Config: `admin.services.nomad.nomad_region`.                                | *(unset)*               |

> The `--nomad-*` flags address the backing Nomad cluster directly
> (a vendor-namespace concept). For the abc-cluster API itself, use
> `--address` / `ABC_API_ADDRESS` and `--access-token` / `ABC_API_TOKEN`.
> In seedling-tier contexts the two pairs typically resolve to the same
> values via the active context. See [tier semantics](./docs/reference/env-vars.md)
> for details.

### Directive precedence

From highest to lowest priority:

```
CLI flags  >  #ABC preamble  >  #NOMAD preamble  >  NOMAD_* env vars  >  params file
```

### Preamble directives

Scripts can include a block of `#ABC` or `#NOMAD` comment directives before the first
non-comment line. Both prefix styles accept the same directive keys. `#SBATCH` directives are
also understood (mapped to their ABC equivalents) for SLURM script compatibility.

```bash
#ABC --cores=8    # 8 cores per task (inline comments are stripped)
```

#### `#SBATCH` directive support

When a script contains at least one `#SBATCH` line (and `--preamble-mode` is `auto` or `slurm`),
the following `#SBATCH` directives are translated:

| `#SBATCH` directive | ABC equivalent |
|---------------------|----------------|
| `--job-name` / `-J` | `--name` |
| `--cpus-per-task` / `-c` | `--cores` |
| `--mem` | `--mem` |
| `--time` / `-t` | `--time` |
| `--partition` / `-p` | SLURM partition (driver config) |
| `--account` / `-A` | SLURM account (driver config) |
| `--output` / `-o` | SLURM stdout file (driver config) |
| `--error` / `-e` | SLURM stderr file (driver config) |
| `--chdir` / `-D` | `--chdir` |
| `--ntasks` | SLURM ntasks (driver config) |
| `--qos` | appended to `--slurm-extra` (e.g. `--qos=high` → `--slurm-extra=--qos=high`) |
| `--reservation` | `--reservation` |
| `--nodes`, `--exclusive`, `--gres`, `--constraint`, `--licenses` | silently accepted (cluster-topology; not translated) |

Any other unrecognised `#SBATCH` directive emits a warning to stderr so scripts don't silently drop options.

**`#ABC` SLURM-specific directives** (valid in preamble, and as CLI flags):

| Directive | Description |
|-----------|-------------|
| `#ABC --spread` | Emit a Nomad `spread` stanza; 1-per-node best-effort for scatter jobs |
| `#ABC --reservation=<name>` | SLURM reservation name |
| `#ABC --slurm-extra=<arg>` | Extra `sbatch` argument (repeatable) |

### Examples

```bash
# Print generated HCL (no cluster needed)
abc job run bwa-align.sh

# Built-in sanity workload (no local script required)
abc job run hello-world

# Pipe to Nomad directly
abc job run bwa-align.sh | nomad job run -

# Dry-run: plan server-side, show placement feasibility
abc job run bwa-align.sh --dry-run --region za-cpt

# Submit and tail logs immediately
abc job run bwa-align.sh --submit --region za-cpt --watch

# Override a preamble directive from the CLI
abc job run bwa-align.sh --submit --nodes=96 --cores=16

# Write generated HCL to a file
abc job run bwa-align.sh --output-file bwa-align.hcl
```

### Annotated script examples

```bash
#!/bin/bash
# Nomad exec driver — scatter across all nodes (1-per-node)
#ABC --name=ocean-model
#ABC --nodes=4
#ABC --cores=28
#ABC --mem=64G
#ABC --time=02:00:00
#ABC --spread            # best-effort 1-per-node distribution
#ABC --alloc_id          # expose NOMAD_ALLOC_ID
#ABC --alloc_index       # expose NOMAD_ALLOC_INDEX (0-based, for sharding)
#ABC --task_dir          # expose NOMAD_TASK_DIR
#ABC --task-tmp         # TMPDIR/TMP/TEMP under ${NOMAD_TASK_DIR}/tmp
#ABC --cpu_cores         # expose NOMAD_CPU_CORES (use for -t in tools)
#ABC --meta=sample_id=S001

mpirun -np 112 ./ocean_model
```

```bash
#!/bin/bash
# SLURM driver — submit through the slurm or hpc-bridge task driver
#SBATCH --job-name=gwas-scan
#SBATCH --partition=compute
#SBATCH --account=mygroup
#SBATCH --cpus-per-task=4
#SBATCH --mem=16G
#SBATCH --time=02:00:00
#SBATCH --qos=high           # mapped to --slurm-extra=--qos=high
#SBATCH --reservation=maint  # mapped to --reservation=maint

plink2 --bfile /data/cohort --assoc --out /scratch/results
```

---

## `job list`

List Nomad batch jobs.

```
abc job list [flags]
```

| Flag          | Description                                              | Default |
|---------------|----------------------------------------------------------|---------|
| `--status`    | Filter by status: `running`, `complete`, `dead`, `pending` | *(all)* |
| `--region`    | Filter by Nomad region                                   | *(all)* |
| `--namespace` | Filter by namespace                                      | *(all)* |
| `--limit`     | Maximum number of results to show                        | `20`    |

```bash
abc job list --status running
abc job list --namespace my-ns --limit 50
```

---

## `job show`

Show detailed information about a Nomad batch job, including task groups and recent allocations.

```
abc job show <job-id> [flags]
```

| Flag          | Description     |
|---------------|-----------------|
| `--namespace` | Nomad namespace |

When a job was submitted via the `slurm` or `hpc-bridge` driver, `abc job show` additionally
displays a **SLURM JOB IDS** table mapping each Nomad allocation to its native SLURM job ID.
This lets you cross-reference `squeue`/`sacct` output without extra lookups.

```bash
abc job show script-job-bwa-align-a1b2c3d4
```

---

## `job stop`

Stop a running Nomad batch job.

```
abc job stop <job-id> [flags]
```

| Flag          | Description                                            |
|---------------|--------------------------------------------------------|
| `--purge`     | Remove the job definition from Nomad after stopping    |
| `--detach`    | Return immediately without waiting for the stop        |
| `--yes`       | Skip the confirmation prompt                           |
| `--namespace` | Nomad namespace                                        |

```bash
abc job stop script-job-bwa-align-a1b2c3d4 --purge --yes
```

---

## `job logs`

Stream or print logs for a Nomad batch job.

```
abc job logs <job-id> [flags]
```

| Flag          | Short | Description                                              |
|---------------|-------|----------------------------------------------------------|
| `--follow`    | `-f`  | Stream logs in real time                                 |
| `--alloc`     |       | Filter to a specific allocation ID prefix                |
| `--task`      |       | Task name within the allocation (default: `main`)        |
| `--type`      |       | Log stream: `stdout` or `stderr` (default: `stdout`)     |
| `--namespace` |       | Nomad namespace                                          |
| `--since`     |       | Show logs since this timestamp (RFC3339)                 |
| `--output`    |       | Write stdout logs to a file                              |
| `--error`     |       | Write stderr logs to a file                              |

```bash
abc job logs script-job-bwa-align-a1b2c3d4 --follow
abc job logs my-job --type stderr --alloc a1b2c3d4
abc job logs my-job --output job-output.txt
```

---

## `job status`

Print a compact one-line status summary for a Nomad batch job and exit with a machine-readable code.

```
abc job status <job-id> [flags]
```

| Exit code | Meaning                               |
|-----------|---------------------------------------|
| `0`       | Job complete with no failures         |
| `1`       | Job dead or failed                    |
| `2`       | Job still running or pending          |
| `3`       | Error reaching Nomad or job not found |

| Flag          | Description     |
|---------------|-----------------|
| `--namespace` | Nomad namespace |

```bash
abc job status script-job-bwa-align-a1b2c3d4
echo "Exit: $?"
```

---

## `job dispatch`

Dispatch an instance of a parameterized Nomad batch job.

```
abc job dispatch <job-id> [flags]
```

| Flag       | Description                                                          |
|------------|----------------------------------------------------------------------|
| `--meta`   | Meta key=value pair to pass to the dispatched job (repeatable)       |
| `--input`  | Path to a file whose contents are passed as the dispatch payload     |
| `--detach` | Do not wait for the dispatched allocation to start                   |

```bash
abc job dispatch my-parameterized-job \
  --meta sample_id=S001 \
  --meta lane=L001 \
  --input payload.bin
```

---

## `job translate`

Translate a SLURM or PBS job script to `#ABC` directives. Output is a shell script with
`#ABC`/`#NOMAD` preamble replacing the original scheduler directives — it is **not** HCL.

```
abc job translate <script> [flags]
```

| Flag         | Description                                            |
|--------------|--------------------------------------------------------|
| `--out`      | Write translated script to file (default: stdout)      |
| `--strict`   | Fail when an unmapped directive is found               |
| `--executor` | Force scheduler type: `slurm` or `pbs`                 |

```bash
# Translate a SLURM script and preview
abc job translate slurm-job.sh

# Translate and write to a new file
abc job translate slurm-job.sh --out abc-job.sh

# Strict mode — fail on unmapped directives
abc job translate slurm-job.sh --strict
```

---

## `job trace`

Show a detailed execution trace for a Nomad job: allocation placement, task lifecycle events,
resource usage, and log excerpts in one view. *(stub — not yet implemented)*

```
abc job trace <job-id> [flags]
```

| Flag | Description |
|------|-------------|
| `--json` | Output trace as JSON |
| `--alloc` | Restrict trace to a specific allocation ID |

```bash
abc job trace nextflow-head-abc123
abc job trace my-job --alloc a1b2c3d4
```

---

## `data upload`

Upload a local file or folder using the tus resumable upload protocol.

```
abc data upload <path> [flags]
```

| Flag               | Env var               | Description                                                         |
|--------------------|-----------------------|---------------------------------------------------------------------|
| `--name`           |                       | Display name for the uploaded file                                  |
| `--endpoint`       | `ABC_UPLOAD_ENDPOINT` | Tus endpoint URL (default: context `upload_endpoint` → abc-nodes `admin.services.tusd.http/files/` → `<url>/files/` from API URL) |
| `--upload-token`   | `ABC_UPLOAD_TOKEN`    | Bearer token for tus (or context upload token; falls back to `--access-token`) |
| `--crypt-password` |                       | rclone crypt password for client-side encryption                    |
| `--crypt-salt`     |                       | rclone crypt salt (password2)                                       |
| `--compress`       |                       | zstd-compress raw files before upload (`fast`/`default`/`better`/`best`; bare flag = `default`). Already-compressed files pass through; compression runs **before** encryption |
| `--checksum`       |                       | Include SHA-256 checksum metadata (default: `true`)                 |
| `--progress`       |                       | Show live progress bars (default: `true`)                           |
| `--parallel`       |                       | Upload directory files in parallel (default: `true`)                |
| `--parallel-jobs`  |                       | Number of parallel workers (default: CPU count)                     |
| `--chunk-size`     |                       | Upload chunk size (e.g. `64MB`; default: `64MB`)                    |
| `--max-rate`       |                       | Maximum upload throughput (e.g. `50MB/s`); unlimited by default     |
| `--meta`           |                       | Extra tus metadata as `key=value` (repeatable)                      |
| `--no-resume`      |                       | Ignore stored resume state; always start a fresh upload             |
| `--status`         |                       | Show stored resume state (does not upload)                          |
| `--clear`          |                       | Clear stored resume state (does not upload)                         |

```bash
abc data upload ./data.csv
abc data upload ./dataset                             # recursive, parallel
abc data upload ./data.csv --crypt-password "secret"
abc data upload ./calls.vcf --compress                # zstd raw outputs before upload
abc data upload ./calls.vcf --compress=best --crypt-password "secret"  # compress, then encrypt
abc data upload ./data.csv --status
abc data upload ./data.csv --clear && abc data upload ./data.csv --no-resume
```

---

## `data encrypt`

Encrypt a file or folder with rclone-compatible crypt format.

Two encryption modes are supported:

- **Managed** (default, not yet available): key is derived from your control-plane session token.
  Provides managed key storage and recovery. Requires an authenticated session.
- **Local** (`--crypt-password`): key is derived from a locally-provided password and salt.
  No key management — if you lose the password, your data cannot be recovered.
  Credentials are automatically stored in `~/.abc/config.yaml` for reuse in future encryption/decryption operations.

```
abc data encrypt <path> [flags]
```

| Flag               | Description                                                               |
|--------------------|---------------------------------------------------------------------------|
| `--unsafe-local`   | Use local mode with credentials from config; if password/salt are provided, they are written to config if missing |
| `--crypt-password` | rclone crypt password (stored in config for future use)                  |
| `--crypt-salt`     | rclone crypt salt / password2 (optional; only used with `--crypt-password`) |
| `--output`         | Output file path (single-file encryption)                                 |
| `--output-dir`     | Output directory (folder encryption)                                      |
| `--progress`       | Show live progress bars (default: `true`)                                 |

Output files are written with the `.bin` suffix by default.

**Note:** Once crypt credentials are stored in the config file, they are automatically used for all subsequent `abc data encrypt` and `abc data decrypt` operations. If you need to change credentials, manually edit `~/.abc/config.yaml` to remove or update the `crypt_password` and `crypt_salt` fields under the `defaults:` section.

```bash
# First encryption with a local password — stored in config
abc data encrypt ./data.csv --crypt-password "secret"
abc data encrypt ./dataset  --crypt-password "secret" --crypt-salt "pepper"

# Subsequent operations use stored credentials (no flags needed)
abc data encrypt ./another.csv
abc data decrypt ./encrypted.csv.bin
```

Expected output:
```
WARNING: local encryption active. Encryption key is NOT managed by the control plane.
         If you lose your password, your data cannot be recovered.
File encrypted successfully.
  Output: ./data.csv.bin
```

---

## `data decrypt`

Decrypt a file or folder previously encrypted with `abc data encrypt` or rclone crypt.

Mirrors the two-mode model of `abc data encrypt`:

- **Managed** (default, not yet available): key derived from control-plane session token.
- **Local** (`--crypt-password` or stored config): decrypt with a locally-provided password — must match the password used during encryption.
  Credentials can be stored in `~/.abc/config.yaml` and reused automatically.

```
abc data decrypt <path> [flags]
```

| Flag               | Description                                                               |
|--------------------|---------------------------------------------------------------------------|
| `--unsafe-local`   | Use local mode with credentials from config; if password/salt are provided, they are written to config if missing |
| `--crypt-password` | rclone crypt password (stored in config for future use)                  |
| `--crypt-salt`     | rclone crypt salt / password2 (optional; only used with `--crypt-password`) |
| `--output`         | Output file path (single-file decryption)                                 |
| `--output-dir`     | Output directory (folder decryption)                                      |

If `--output` is omitted, the `.bin` suffix is stripped from the filename. If the resulting path already exists, `.dec` is appended.

**Note:** Once crypt credentials are stored in the config file, they are automatically used for all subsequent `abc data encrypt` and `abc data decrypt` operations. If you need to change credentials, manually edit `~/.abc/config.yaml` to remove or update the `crypt_password` and `crypt_salt` fields under the `defaults:` section.

```bash
# First decryption with a local password — stored in config
abc data decrypt ./data.csv.bin --crypt-password "secret"

# Subsequent decryption uses stored credentials (no flags needed)
abc data decrypt ./another.bin
abc data decrypt ./folder.bin --output-dir ./decrypted
```

Expected output:
```
WARNING: local decryption active. Decrypting with locally-provided password (no key management).
File decrypted successfully.
  Output: ./data.csv
```

---

## `data compress`

Compress a file or folder with zstd. Raw files become `<name>.zst`; files that are
already compressed (gzip, **BGZF**, zstd) are passed through unchanged —
recompressing them gains nothing and would break BGZF (`.bam`, tabix-indexed
`.vcf.gz`) random access.

Each `.zst` carries an integrity frame (original name, size, SHA-256), so
`abc data decompress` can verify the result and `--replace` can safely delete the
source only after a verified round-trip. The output is still readable by stock
`zstd -d`.

```
abc data compress <path> [flags]
```

| Flag           | Description                                                                 |
|----------------|-----------------------------------------------------------------------------|
| `--level`      | Compression level: `fast`, `default`, `better`, `best` (default: `default`) |
| `--output`     | Output file path (single-file compression)                                  |
| `--output-dir` | Output directory (folder compression)                                       |
| `--replace`    | Delete the source after a successful, verified compression                  |
| `--force`/`-f` | Overwrite an existing output (SHA-256-compares; identical content is a no-op) |
| `--progress`   | Show live progress bars (default: `true`)                                   |

```bash
# Compress a raw VCF (≈8–10× on real genomic text):
abc data compress ./calls.vcf

# Best ratio, and delete the source after a verified round-trip:
abc data compress ./calls.vcf --level best --replace

# A whole folder (already-compressed files are skipped):
abc data compress ./run-outputs --output-dir ./run-outputs-zst
```

The same `--compress` capability is available inline on `abc data upload` and
`abc data push`; `abc data pull --decompress` expands `.zst` artifacts on the way
down.

---

## `data decompress`

Decompress a zstd file or folder produced by `abc data compress` (or any stock
zstd file). When an abc integrity frame is present, the output is verified against
the original SHA-256 before it is trusted; stock zstd files decompress too, with a
note that verification was skipped.

```
abc data decompress <path> [flags]
```

| Flag           | Description                                                                 |
|----------------|-----------------------------------------------------------------------------|
| `--output`     | Output file path (single-file); default strips the `.zst` suffix            |
| `--output-dir` | Output directory (folder decompression)                                     |
| `--replace`    | Remove the source `.zst` after successful, verified decompression           |
| `--force`/`-f` | Overwrite an existing output (SHA-256-compares; identical content is a no-op) |
| `--progress`   | Show live progress bars (default: `true`)                                   |

```bash
abc data decompress ./calls.vcf.zst
abc data decompress ./calls.vcf.zst --output ./restored.vcf --replace
```

---

## `data download`

Acquire data from a scientific database by **accession**, storing it in cluster
storage (MinIO). The source database is auto-detected from the accession ID — SRA/
ENA accessions submit an [nf-core/fetchngs](https://github.com/nf-core/fetchngs)
pipeline run via the control plane; NCBI Datasets accessions use the `datasets`
tool — or set it explicitly with `--from`.

For other acquisition paths:

- **From an arbitrary URL** (aria2/rclone/wget/s5cmd on the cluster): `abc data fetch <url>`.
- **From cluster storage to your local machine**: `abc data pull <s3-uri>`.

```
abc data download <accession> [accession...] [flags]
```

| Flag             | Description                                                                 |
|------------------|-----------------------------------------------------------------------------|
| `--from`         | Source database ID/alias (auto-detected when omitted): `sra`, `ena`, `geo`, `refseq` |
| `--format`       | Output format (default: the database default, e.g. `fastq`)                 |
| `--destination`  | `storage` → `downloads/<user>/` in your group's bucket (default), or an explicit `s3://...` URI |
| `--storage-path` | Override the S3 path under `--destination storage`                          |
| `--name`         | Custom pipeline run name                                                    |
| `--profile`      | Nextflow profile (e.g. `singularity`, `docker`)                             |
| `--work-dir`     | Nextflow work directory                                                     |
| `--revision`     | Pipeline revision (tag or commit)                                           |
| `--config`       | Nextflow config file to include                                             |
| `--params-file`  | YAML/JSON params file (alternative to positional accessions)                |
| `--node`         | Pin the Nomad job to a specific node (UUID or name)                         |

At least one accession argument or `--params-file` is required. The destination replaces an
`outdir` set in the params file. A context that belongs to no group needs an explicit address.

```bash
# Auto-detect SRA and submit nf-core/fetchngs:
abc data download SRR1234567
abc data download SRR1234567 SRR1234568

# From a params file:
abc data download --params-file fetchngs-params.yaml

# Store to an explicit destination:
abc data download SRR1234567 --destination s3://su-mbhg-hostgen/user/calm-dassie/raw/
```

Expected output:
```
Detected database: NCBI SRA (sra)
Download pipeline submitted successfully (NCBI SRA).
  Run ID:   r-123
  Run Name: fetchngs-run

Monitor with: abc job logs r-123
```

---

## `app`

Deploy a containerised, browser-facing scientific web app — **Streamlit, R Shiny,
Pode.Web, or a custom image** — as a persistent, auth-gated Nomad `service`. A
single `abc-app.yaml` in the project directory describes the app; the platform
handles Nomad templating, subdomain routing, TLS, and Vault-managed MinIO data
access — no Nomad HCL, router config, or Vault policy is written by hand.

Apps are served at the container root (no path prefix). The `image` must be a
pre-built, fully-qualified OCI reference — there is no source-based build path.

### `abc-app.yaml`

| Field | Required | Description |
|---|---|---|
| `version` | — | Schema version, written first. Defaults to `1.0` (legacy `1` normalises; an unknown version is rejected). |
| `name` | yes | App name, `[a-z0-9-]+`, ≤ 48 chars. |
| `project` | yes | Project/group you deploy as — the `access: team` group check + data-bucket scope. |
| `framework` | yes | `streamlit` \| `shiny` \| `pode` \| `custom`. |
| `image` | yes | Fully-qualified OCI image, e.g. `ghcr.io/org/app:tag`. |
| `port` | custom only | Container listen port (the app must bind `0.0.0.0`). Framework default otherwise. |
| `health` | custom only | HTTP readiness path Nomad polls. Framework default otherwise. |
| `access` | — | `team` (default; the only supported value today). |
| `expose` | — | Network-reach planes, a set of `public` / `shared` / `private` — see below. (Legacy scalar `exposure: public\|internal\|both` still accepted.) |
| `replicas` | — | `1` (default). |
| `resources` | — | `cpu` (MHz, default 500), `memory` (MiB, default 1024). |
| `env` | — | Plain (non-secret) env vars. `ABC_*` / `AWS_*` are platform-injected and rejected here. |
| `data` | — | MinIO buckets the app reads/writes: list of `{ bucket, access: read\|read-write }`. Accessed via injected `AWS_*` creds — no filesystem mount. |

Framework defaults (port / health): `streamlit` → `8501` / `/_stcore/health`;
`shiny` → `3838` / `/`; `pode` → `8085` / `/health/live`. `custom` requires
explicit `port` + `health`.

**`expose` — the network-reach planes (orthogonal to `access`):**

A **set** of planes; the app keeps the **same name** across all of them, so changing
`expose` never renames the app or its URL path.

| Plane | Reach | URL |
|---|---|---|
| `public` | internet (public edge wildcard) | `https://<project>-<name>.apps.seedling.abc-cluster.cloud/` |
| `shared` | the shared overlay VPN (any member, anywhere) | `https://<overlay-host>/apps/<project>-<name>/` |
| `private` | the hosting institution's own network (on-campus) | `https://<campus-ip>/apps/<project>-<name>/` |

`expose: [shared, private]` means "reachable on the overlay VPN **and** the campus
network, **not** public". `access` (auth) and `expose` (network reach) are independent:
`[private]` + `team` = institution-only **and** authenticated. Override at deploy time
with `--expose public,shared,private`. The legacy scalar `exposure:` still maps
(`internal → [shared, private]`, `both → all`).

> **Path-routed planes (`shared`/`private`) serve under `/apps/<project>-<name>`.** The
> app must be told its base path — Streamlit `--server.baseUrlPath=/apps/<project>-<name>`,
> H2O Wave `H2O_WAVE_BASE_URL=/apps/<project>-<name>/` (Wave also needs
> `H2O_WAVE_ALLOWED_ORIGINS=*`). The `public` plane serves at root.

```yaml
version: "1.0"
name: tb-resistance-viewer
project: mtb-resistotyper-ml
framework: streamlit
image: ghcr.io/your-org/tb-resistance-viewer:1.0
access: team
expose: [private]            # institution-only (campus network); promote later to shared / public
resources:
  cpu: 1000
  memory: 2048
data:
  - bucket: mtb-resistotyper-ml
    access: read
```

### `abc app init`

Scaffold an `abc-app.yaml` (and optionally a framework Dockerfile starter).

```
abc app init [flags]
```

| Flag | Description |
|---|---|
| `--framework` | `streamlit` (default) \| `shiny` \| `pode` \| `custom` |
| `--name` | App name (default: a framework-flavoured placeholder) |
| `--project` | Project/group you deploy as |
| `--with-dockerfile` | Also write a minimal framework Dockerfile starter |
| `--force` | Overwrite existing files |

### `abc app validate`

Validate the descriptor + print the resolved (post-default) values. Does not
contact the cluster (use `deploy --dry-run` for the rendered HCL).

```
abc app validate [flags]
```

| Flag | Description |
|---|---|
| `-f`, `--file` | Descriptor path (default `abc-app.yaml`) |
| `--canonical` | Print the **canonical** YAML (version-first, key-sorted) instead of the summary. Pipe to re-sort a descriptor: `abc app validate --canonical > abc-app.yaml` |

### `abc app deploy`

Provision the app's MinIO service account (if `data:`), template + submit the
Nomad `service` job, and poll Nomad-native health until ready.

```
abc app deploy [flags]
```

| Flag | Description |
|---|---|
| `-f`, `--file` | Descriptor path (default `abc-app.yaml`) |
| `--image` | Override the image without editing the file |
| `--exposure` | `internal` \| `public` \| `both` — override the descriptor (default `public`) |
| `--node-pool` | Nomad node pool to place the app in (overrides the context's `head_pool`) |
| `--dry-run` | Print the templated Nomad HCL and exit; submit nothing |
| `--no-wait` | Return after submission without polling health |

For `exposure: internal`, the printed URL is the internal host; reach it via
Tailscale / campus DNS (an internal app is **not** on the public edge).

### Lifecycle

| Command | Action |
|---|---|
| `abc app list` | Table: name, status, project, **expose** (the plane set), URL (public = full edge URL; shared/private = the `/apps/<app>/` path) |
| `abc app show <name>` | Alloc, health, URL, image, framework, resources, data buckets, deploy time (+ live CPU/mem if running) |
| `abc app logs <name> [-f] [--tail N] [--since]` | Stream app container logs |
| `abc app open <name>` | Open the app URL in a browser |
| `abc app restart <name>` | Restart the running allocation |
| `abc app exec <name> -- <cmd>` | Run a command in the app container |
| `abc app config list\|get\|set\|unset <name> [K=V...]` | View/change env vars and re-roll (protects `ABC_*` / `AWS_*`) |
| `abc app stop <name>` | Stop the job (preserve definition) |
| `abc app delete <name> --confirm` | Stop + purge the job and revoke the MinIO service account |

```bash
abc app init --framework shiny --name diversity --project microbiome
abc app validate
abc app validate --canonical > abc-app.yaml      # normalise: version-first, sorted
abc app deploy --expose private                  # institution-only (campus network)
abc app list                                     # name · status · expose · URL
abc app logs diversity -f
abc app delete diversity --confirm
```

---

## `infra compute add`

Add a compute resource to the cluster. Runs preflight checks, installs Nomad (and optionally
Tailscale and community task drivers), and registers the resource.

Requires `--sudo`.

```
abc infra compute add [flags]
```

### Transport mode (one required)

| Flag              | Description                                                           |
|-------------------|-----------------------------------------------------------------------|
| `--local`         | Install on the current machine                                        |
| `--remote <ip>`   | Install on a remote machine via SSH                                   |
| `--cloud`         | Provision a cloud VM (requires `--cloud` elevation)                   |

### SSH flags (`--remote` mode)

| Flag                    | Description                                                     | Default |
|-------------------------|-----------------------------------------------------------------|---------|
| `--user`                | SSH user                                                        | current OS user |
| `--password`            | Login password for SSH auth and sudo (also `ABC_NODE_PASSWORD`) |         |
| `--ssh-key`             | SSH private key path                                            | `~/.ssh/id_rsa`, then SSH agent |
| `--ssh-port`            | SSH port                                                        | `22`    |
| `--skip-host-key-check` | Disable known_hosts verification (insecure; dev only)           | `false` |
| `--jump-host`           | SSH jump/bastion host (equivalent to `ssh -J`)                  |         |
| `--jump-user`           | Username on the jump host                                       | same as `--user` |
| `--jump-port`           | SSH port on the jump host                                       | `22`    |
| `--jump-key`            | SSH private key for the jump host                               | same as `--ssh-key` |
| `--print-commands`      | Print a self-contained install script instead of executing      | `false` |
| `--target-os`           | Target OS/arch for `--print-commands` with `--remote` (e.g. `linux/amd64`) | `linux/amd64` |

The SSH auth chain (highest to lowest priority): explicit `--ssh-key` → default key files → SSH agent → keyboard-interactive → `--password`. When `--password` is provided it is also used transparently for `sudo -S` so the install proceeds without a second prompt.

Jump host support reads `~/.ssh/config` and resolves `ProxyJump` entries automatically.

### Nomad placement flags

| Flag                    | Description                                            | Default    |
|-------------------------|--------------------------------------------------------|------------|
| `--datacenter`          | Nomad datacenter label                                 | `default`  |
| `--node-class`          | Nomad node class label (optional)                      |            |
| `--server-join`         | Nomad server address(es) to join (repeatable)          |            |
| `--dev-mode`            | Run Nomad in local dev mode (soft onboarding; no cluster join) | `false` |
| `--network-interface`   | Nomad client `network_interface` (bandwidth fingerprint); omit for automatic; avoid `tailscale0` for bridge/CNI | (unset) |
| `--host-volume`         | Nomad host volume `name=path[:read_only]` (repeatable) |            |
| `--scratch-host-volume` | Configure default `scratch` host volume                | `true`     |
| `--scratch-host-volume-path` | Path for the scratch host volume                 | `/opt/nomad/scratch` |

### Tailscale flags

| Flag                           | Description                                                              | Default |
|--------------------------------|--------------------------------------------------------------------------|---------|
| `--tailscale`                  | Join the Tailscale tailnet during provisioning                           | `false` |
| `--tailscale-auth-key`         | Pre-auth key (auto-created if omitted and `TAILSCALE_API_KEY` is set)    |         |
| `--tailscale-hostname`         | Override Tailscale hostname                                              | OS hostname |
| `--tailscale-create-auth-key`  | Auto-create auth key via Tailscale API                                   | `true`  |
| `--tailscale-key-ephemeral`    | Register the node as ephemeral                                           | `true`  |
| `--tailscale-key-reusable`     | Make the auto-created auth key reusable                                  | `false` |
| `--tailscale-key-expiry`       | Auth key expiry (e.g. `30m`, `2h`, `24h`)                                | `24h`   |
| `--tailscale-key-preauthorized`| Mark devices as preauthorized                                            | `true`  |
| `--nomad-use-tailscale-ip`     | Set Nomad advertise address to the node's Tailscale IPv4                 | `false` |

### Community driver flags (requires `--exp`)

| Flag                         | Description                                                  | Default |
|------------------------------|--------------------------------------------------------------|---------|
| `--community-driver`         | Install community task driver(s): `containerd`, `exec2` (repeatable) | |
| `--local-driver`             | Deploy a local driver binary: `[name=]path` (repeatable)     |         |
| `--java-driver`              | Install JDK(s) and configure Nomad Java task driver          | `false` |
| `--jdk-version`              | JDK major versions to install (repeatable, e.g. `17`, `21`) |         |
| `--jdk-default-version`      | Default JDK version for `/usr/local/bin/java`                |         |

### Other flags

| Flag                    | Description                                            | Default    |
|-------------------------|--------------------------------------------------------|------------|
| `--nomad-version`       | Nomad version to install                               | latest stable |
| `--package-install-method` | `static` (download binary) or `package-manager`    | `static`   |
| `--encrypt`             | Nomad gossip encryption key                            |            |
| `--acl`                 | Enable Nomad ACL system on this node                   | `false`    |
| `--skip-preflight`      | Skip OS compatibility checks                           | `false`    |
| `--skip-enable`         | Install binary/config but do not enable the service    | `false`    |
| `--skip-start`          | Enable service but do not start it immediately         | `false`    |
| `--dry-run`             | Print what would be executed without making changes    | `false`    |

### Preflight checks

Before installing, `node add` validates:

| Check | Hard stop if fails |
|-------|--------------------|
| OS detection (Linux/macOS) | Yes — unsupported OS |
| Init system (systemd/launchd) | Yes on Linux — required for service management |
| Sudo access | Yes — required for install |
| Package manager (apt/dnf/brew) | Warning only (static install still works) |
| Nomad already installed | Info only — version will be updated |
| Tailscale already connected | Info only |

### Examples

```bash
# Install on the current machine
abc --sudo infra compute add --local --server-join 10.0.0.1:4647

# Soft onboarding: local Nomad dev mode (no ABC cluster membership required)
abc --sudo infra compute add --local --dev-mode

# Install on a remote machine via SSH
abc --sudo infra compute add --remote 10.0.0.5 --user ubuntu --server-join 10.0.0.1:4647

# Install with password auth (no SSH key)
abc --sudo infra compute add --remote 10.0.0.5 --user ubuntu --password mypassword \
  --server-join 10.0.0.1:4647

# Install via a bastion host
abc --sudo infra compute add --remote 10.0.0.5 --user ubuntu \
  --jump-host bastion.example.com --jump-user ec2-user \
  --server-join 10.0.0.1:4647

# Install with Tailscale auto-key creation
abc --sudo infra compute add --remote 10.0.0.5 --user ubuntu \
  --tailscale --tailscale-key-ephemeral \
  --server-join 10.0.0.1:4647

# Generate a self-contained install script (no execution)
abc --sudo infra compute add --remote 10.0.0.5 --print-commands > install.sh

# Install with community containerd driver (experimental)
abc --sudo --exp infra compute add --remote 10.0.0.5 --user ubuntu \
  --community-driver containerd \
  --server-join 10.0.0.1:4647

# Dry-run — show what would be executed
abc --sudo infra compute add --remote 10.0.0.5 --user ubuntu --dry-run
```

---

## `infra compute list`

List compute nodes. Requires `--sudo`.

```
abc infra compute list [flags]
```

| Flag | Description | Default |
|------|-------------|---------|
| `--output table\|json` | Output format | `table` |
| `--json-path <path>` | When `--output=json`, print only one JSON path | |

JSON path supports dot notation and array indices, for example: `0.Name`, `0.Datacenter`, `active_allocations[0].JobID`.

```bash
# Human-readable table
abc --sudo infra compute list

# Full JSON
abc --sudo infra compute list --output json

# Extract only first node name
abc --sudo infra compute list --output json --json-path 0.Name
```

---

## `infra compute show`

Show one compute node. Requires `--sudo`.

```
abc infra compute show <node-id> [flags]
```

| Flag | Description | Default |
|------|-------------|---------|
| `--output table\|json` | Output format | `table` |
| `--json-path <path>` | When `--output=json`, print only one JSON path | |

`--output json` returns a payload with:
- `node`
- `active_allocations`

```bash
# Full details as JSON
abc --sudo infra compute show nomad-client-02 --output json

# Extract eligibility only
abc --sudo infra compute show nomad-client-02 --output json --json-path node.SchedulingEligibility
```

---

## `infra compute probe`

Run `abc-node-probe` on a specific node via a parameterized system Nomad job.

The job always runs a small `local/probe.sh` bootstrap that downloads the latest
matching `abc-node-probe` GitHub release asset for the **target node's** OS/architecture
(from Nomad node fingerprints), not the machine running `abc`. Override with
`--platform=os/arch` if needed. If GitHub resolution fails, the command errors
(unless `--installed-binary-only`).

```
abc infra compute probe <node-id> [flags] [-- [<probe-arg>...]]
```

| Flag | Description |
|------|-------------|
| `--platform` | Override OS/arch for the downloaded probe binary (e.g. `linux/arm64`) |
| `--installed-binary-only` | Skip GitHub; require `/opt/nomad/abc-node-probe` on the node |
| `--jurisdiction` | Optional jurisdiction forwarded to probe |
| `--skip-categories` | Optional comma-separated probe categories to skip |
| `--json` | Request JSON-only probe output |
| `--fail-fast` | Stop probe after first fail |
| `--detach` | Submit probe and return without waiting for streamed logs |
| `--wait-timeout` | Maximum wait time while streaming probe output |

**Passthrough:** after a bare `--`, remaining tokens are passed verbatim to `abc-node-probe` (only one node ID may appear before `--`). Put all `abc` flags before `--`. See `docs/abc-cli-design-v7.md` (probe subsection) for precedence and examples.

```bash
abc --sudo infra compute probe nomad-client-02 --jurisdiction ZA
abc --sudo infra compute probe nomad-client-02 --json --wait-timeout 2m
abc --sudo infra compute probe nomad-arm-01 --platform=linux/arm64
abc --sudo infra compute probe nomad-client-02 --wait-timeout=10m -- --timeout=5m --verbose
```

---

## `infra compute node debug`

SSH (or local shell) diagnostics for **Linux Nomad clients** when jobs use **`network { mode = "bridge" }`**: checks the **`bridge` kernel module** (scheduler fingerprint), **`cni_path`** / plugin binaries, **`network_interface`** in `client.hcl`, and filtered **`journalctl -u nomad`** lines. Same SSH flags as **`infra compute add --remote=…`** (`--user`, `--password` / `ABC_NODE_PASSWORD`, jump host, etc.).

Does **not** require `--sudo` on the abc command (no Jurist gate); it only needs SSH access to the node.

```
abc infra compute node debug [flags]
```

```bash
abc infra compute node debug --remote=sun-aither
abc infra compute node debug --remote=10.0.0.5 --user=ubuntu --password="$ABC_NODE_PASSWORD"
abc infra compute node debug
```

---

## `infra storage size`

Display storage size and usage for local server volumes and buckets.

```
abc infra storage size [flags]
```

| Flag          | Description                          |
|---------------|--------------------------------------|
| `--servers`   | Show server-local storage sizes      |
| `--buckets`   | Show bucket storage sizes            |
| `--all`       | Show all storage categories          |
| `--namespace` | Nomad namespace                      |

```bash
abc infra storage size --all
abc infra storage size --buckets
```

---

## `admin services nomad cli`

Run the local `nomad` CLI as a preconfigured passthrough alias. Nomad address, token, and region are
resolved from the active abc config context when not explicitly provided via flags.
Run `setup` to optionally download managed binaries into `~/.abc/binaries` (or `ABC_BINARIES_DIR`).

### `admin services nomad cli [--] [nomad-args...]`

Put **`--`** after `cli` so the remainder matches the upstream **`nomad`** argv (recommended). The exception is **`abc admin services nomad cli setup`**, which abc handles itself (binary install), not the HashiCorp CLI.

```bash
abc admin services nomad cli -- job status -short
abc admin services nomad cli -- node status
abc admin services nomad cli setup
```

Use this command for Nomad operations that abc does not yet implement natively.

### `admin services nomad-pack cli [--] [nomad-pack-args...]`

Run the upstream `nomad-pack` binary as a passthrough alias while still inheriting the active abc context for Nomad connection details.

```bash
abc admin services nomad-pack cli -- run deployments/abc-nodes/nomad-packs/abc_nodes_enhanced
```

## `admin services cli setup`

Download managed CLI binaries into `~/.abc/binaries` (or `ABC_BINARIES_DIR`).

The setup command checks whether each binary is already available in `PATH` and skips downloads when possible.
Managed binaries currently include:
- `nomad`
- `abc-node-probe`
- `tailscale`
- `rclone`

Other `abc admin services … cli` wrappers (for example minio, nebula, rustfs, vault, traefik) are not installed by this command; use your OS package manager or upstream installers, or `--binary-location`.

```bash
abc admin services cli setup
```

## `admin services tailscale cli`

Run the local `tailscale` CLI as a passthrough alias.
Run `setup` to optionally download a managed binary into `~/.abc/binaries` (or `ABC_BINARIES_DIR`).

### `admin services tailscale cli [tailscale-args...]`

```bash
abc admin services tailscale cli status
abc admin services tailscale cli ip -4
abc admin services tailscale cli setup
```

## `admin services nebula cli`

Run the local `nebula` CLI as a passthrough alias.

### `admin services nebula cli [nebula-args...]`

```bash
abc admin services nebula cli -version
abc admin services nebula cli -config /etc/nebula/config.yml
```

Use this command to keep networking tooling open-source while preserving a stable `abc` command surface.

## `admin services rustfs cli`

Run the local `rustfs` CLI as a passthrough alias.

### `admin services rustfs cli [rustfs-args...]`

```bash
abc admin services rustfs cli status
abc admin services rustfs cli bucket list
```

Use this command to integrate RustFS as a storage backend option behind the same `abc admin services ... cli` interface.

## `admin services vault cli`

Run the local `vault` CLI as a passthrough alias, with OpenBao compatibility (OpenBao's CLI binary is named `bao`).

### `admin services vault cli [vault-args...]`

```bash
abc admin services vault cli status
abc admin services vault cli secrets list
```

By default this command resolves `vault`, then `bao`, then `openbao` on `PATH`. You can also set `ABC_VAULT_CLI_BINARY` / `ABC_BAO_CLI_BINARY` (or `--binary-location`) to force a specific binary.

---

## `cluster`

The `cluster` group has two distinct areas:

- **`abc cluster capabilities`** — inspects and stores what services are running on an **abc-nodes** cluster (no `--cloud` required; reads Nomad directly).
- **`abc cluster list/status/provision/decommission`** — manages the cloud-managed cluster fleet (all require `--cloud`).

### `cluster capabilities sync`

Query the Nomad service registry (or job listing as fallback) for running `abc-nodes-*` services, populate `capabilities` and `admin.services.*` endpoint URLs in the active context config, and print what was detected.

```bash
abc cluster capabilities sync
```

**Flags** (all optional — defaults come from `admin.services.nomad.*` in the active context):

| Flag | Description |
|------|-------------|
| `--nomad-addr` | Nomad API address (bypasses `$NOMAD_ADDR` env var and active context) |
| `--nomad-token` | Nomad ACL token |
| `--region` | Nomad RPC region |

The command requires at minimum `namespace:list-jobs` (service registry requires `namespace:read-job`; falls back to job listing on 403). Use `abc config set admin.services.nomad.nomad_addr http://<ip>:4646` if your context does not have a Nomad address configured.

**What gets written to config:**

| Config key | Populated from |
|------------|----------------|
| `capabilities.storage` | `minio` or `rustfs` depending on which S3 job is running |
| `capabilities.uploads` | `true` if `abc-nodes-tusd` is running |
| `capabilities.upload_ui` | `true` if `abc-nodes-uppy` is running |
| `capabilities.logging` | `true` if `abc-nodes-loki` is running |
| `capabilities.monitoring` | `true` if `abc-nodes-prometheus` is running |
| `capabilities.observability` | `true` if `abc-nodes-alloy` is running |
| `capabilities.notifications` | `true` if `abc-nodes-ntfy` is running |
| `capabilities.secrets` | `nomad` (default), `vault`, or `vault+sealed` (probed from Vault `/v1/sys/health`) |
| `capabilities.proxy` | `true` if `abc-nodes-traefik` is running |
| `capabilities.last_synced` | RFC 3339 timestamp of the sync run |
| `capabilities.nodes[*].drivers` | Healthy, detected Nomad task drivers on each ready+eligible node |
| `capabilities.nodes[*].volumes` | Host volumes declared in each node's Nomad client config (`name:/path`, `name:/path (ro)` for read-only) |
| `admin.services.<svc>.http` / `.endpoint` | URL discovered from service instances or allocation ports (never overwrites an existing non-empty value) |

```bash
# Example output
Detected services via Nomad service registry.
Capabilities synced for context "my-cluster":
  storage:       minio
  uploads:       true
  upload_ui:     false
  logging:       true
  monitoring:    true
  observability: true
  notifications: false
  secrets:       vault
  proxy:         true
  last_synced:   2026-04-19T10:30:00Z
  nodes:
    - nomad00 (a1b2c3d4)
        drivers: exec, raw_exec
        volumes: scratch:/mnt/scratch, data:/mnt/data (ro)
    - nomad01 (e5f6a7b8)
        drivers: exec, raw_exec, docker
```

> **abc-nodes upload integration:** once `capabilities.uploads == true` and `admin.services.tusd.http` is populated, `abc data upload` automatically uses `<tusd_http>/files/` as the endpoint without any extra flags.

> **Host volumes in job scripts:** use `#ABC --constraint=...` (or `--constraint=` on the CLI) to target a node that has the required volume. The volume name can then be referenced in the Nomad job HCL `volume` block.

### `cluster capabilities show`

Print the stored capabilities for the active context, including per-node drivers and host volumes.

```bash
abc cluster capabilities show
```

---

### `cluster list` (requires `--cloud`)

```bash
abc --cloud cluster list
```

### `cluster status [name]` (requires `--cloud`)

```bash
abc --cloud cluster status
abc --cloud cluster status my-cluster
```

### `cluster provision` (requires `--cloud`)

Provision a new cluster.

```
abc --cloud cluster provision [flags]
```

| Flag              | Description                                         |
|-------------------|-----------------------------------------------------|
| `--name`          | Cluster name (**required**)                         |
| `--region`        | Cloud region (**required**)                         |
| `--size`          | Number of client nodes (default: `3`)               |
| `--node-type`     | VM instance type                                    |
| `--nomad-version` | Nomad version to install (default: latest)          |
| `--dry-run`       | Print the provisioning plan without creating resources |

```bash
abc --cloud cluster provision --name my-cluster --region za-cpt --size 5
```

### `cluster decommission <name>` (requires `--cloud`)

Drain and remove a cluster from the fleet.

```
abc --cloud cluster decommission <name> [flags]
```

| Flag         | Description                                          |
|--------------|------------------------------------------------------|
| `--yes`      | Skip confirmation prompt                             |
| `--drain`    | Drain all jobs before decommissioning (default: `true`) |
| `--deadline` | Maximum time to wait for drain (default: `2h`)       |

```bash
abc --cloud cluster decommission my-cluster --yes
```

---

## `report`

`abc report` is the **canonical showback command**. The summary reads `~/.abc/db/local.db` only, with no network calls, and prints investigations, pipeline runs, total compute, spend and carbon emissions.

`abc report runs` lists the cost of each run and `abc report storage` what stored files cost per month; both also read the cluster. See the [report reference](docs/reference/abc-report.md).

The same rate-card resolver feeds `abc accounting` (write-side caps) and `abc report` (read-side showback), so spend and emissions agree to within float epsilon for the same window.

### Synopsis

```bash
abc report [flags]
```

### Flags

| Flag             | Description                                                                  | Default |
|------------------|------------------------------------------------------------------------------|---------|
| `--since`        | Window start (`YYYY-MM-DD`)                                                  | Jan 1 of current year |
| `--until`        | Window end (`YYYY-MM-DD`)                                                    | now     |
| `--by`           | Aggregation axis: `investigation` \| `pipeline` \| `project` \| `user` (JSON-only in v1) | (personal summary) |
| `--json`         | Emit machine-readable JSON; metric IDs as keys                               | `false` |
| `--show-rate-card` | Add every rate and its source                                              | `false` |
| `--technical`    | Use frozen metric IDs instead of human titles in text output                 | `false` |
| `--all-contexts` | (deferred) cross-context aggregation; currently rejects with a clear error  | `false` |

### Default text output

```text
Your 2026 so far:
────────────────────────────────────────────────────
Questions explored (investigations):  3
Pipeline runs:                        12  (10 worked, 2 retried)
Total compute:                        47 CPU-hrs, 0 GPU-hrs

Spend this period:                    R 1,420
Emissions this period:                47.3 kg CO₂e

These rates are suggestive based on the reasonable default values,
the real-time rates are coming soon.
```

`--show-rate-card` adds every rate and where it comes from.

### Examples

```bash
# YTD personal summary (default)
abc report

# Last quarter
abc report --since=2026-01-01 --until=2026-03-31

# Per-pipeline learning curve via JSON
abc report --json --by=pipeline | jq '.groups[] | {pipeline: .key, mttfs: .metrics.mttfs.value, retries: .metrics.retry_depth.value}'

# Headline number for a Slack update
abc report --json | jq -r '"Time saved this year: \(.metrics.hours_saved.value) hrs"'

# Stable IDs for a manuscript figure script
abc report --technical --since=2026-01-01 > figures/2026q1-metrics.txt

# Per-investigation ROI (combines accounting + report data)
abc report --json --by=investigation | jq '.groups[] | {inv: .key, spend: .metrics.spend_zar.value, hours: .metrics.hours_saved.value}'
```

### What "n/a" means

Each metric returns `(value, computable, reason)`. If a metric's prerequisite migration hasn't run (e.g. for runs predating it), the row prints `n/a (<reason>)` rather than silently zeroing.

### 18 frozen metric IDs

The `--json` and `--technical` outputs use stable IDs frozen at the v1 ship and safe to script against:

| ID | Title (human) |
|---|---|
| `mttfs` | First-success time |
| `failure_to_result_ratio` | Failed runs per result |
| `retry_depth` | Tries before success |
| `mttr_failure` | Recovery time |
| `stabilisation_runs` | Runs to settle |
| `queue_wait_fraction` | Waiting in queue |
| `active_engagement_hours` | Hands-on time |
| `spectator_hours` | Watching time |
| `async_job_fraction` | Walked-away runs |
| `cognitive_overhead_score` | Tools per workflow |
| `workflows_unattended` | Hands-off completions |
| `submission_source` | Submission source (template/handwritten/rerun/automation) |
| `resource_fit` | Right-sized requests |
| `cost_per_investigation` | Spend per question (ZAR) |
| `emissions_per_investigation` | Carbon per question (kg CO₂e) |
| `spend_zar` | Total spend (window aggregate, matches `accounting` for same window) |
| `emissions_kgco2e` | Total emissions (window aggregate) |
| `hours_saved` | Research time saved — headline composite |

### Tuning the rate card

The rate card is loaded from built-in Layer-0 South African defaults, overlaid with operator-specified Layer-1 overrides in `~/.abc/config.yaml`:

```bash
# Override the postdoc rate
abc config accounting set cost.postdoc_per_hour=400

# Override grid intensity (e.g. for non-SA Eskom-dominant grids)
abc config emissions set emissions.grid_factor_gco2_per_kwh=950
abc config emissions set emissions.pue=1.27
```

The three network rates (`cost.network_site_gb`, `cost.network_link_gb`,
`cost.network_cloud_out_gb`) have no built-in value and are reported as "not set" until you
choose one. 0 is allowed.

---

## `accounting`

`abc accounting` is the **write-side budget management surface**: monthly namespace spend caps and admission-gate thresholds enforced by `abc-policy-svc`.

> For showback / cost reporting, see [`report`](#report). This section covers budget management only.

The commands are:

```
abc accounting {list, set, show}
```

The `accounting` commands require `abc-controller-svc` and `abc-policy-svc`. At seedling (no controller, no policy gate) the commands reject with a clear capability message:

```
error: abc accounting requires abc-controller-svc; not available in this context.
```

Top-level alias: **`cost`** (e.g. `abc cost list`).

### `accounting list`

List all configured spend caps:

```bash
abc accounting list
```

### `accounting show`

Show one namespace's cap detail:

```bash
abc accounting show --namespace genpath
```

### `accounting set`

Set or update a namespace spend cap:

```bash
abc accounting set [flags]
```

| Flag          | Description                                                   | Default |
|---------------|---------------------------------------------------------------|---------|
| `--namespace` | Namespace to configure (**required**)                         |         |
| `--monthly`   | Monthly spend cap in workspace currency (`0` = unlimited)     | `0`     |
| `--currency`  | Currency code (e.g. `USD`, `ZAR`, `EUR`)                      | `USD`   |
| `--alert-at`  | Alert threshold as a fraction of cap (0.0–1.0)                | `0.8`   |
| `--block-at`  | Submission block threshold as a fraction of cap (0.0–1.0)     | `1.0`   |

```bash
# 50,000 ZAR/month cap, alert at 80%, block at 100%
abc accounting set --namespace genpath --monthly 50000 --currency ZAR --alert-at 0.8 --block-at 1.0

# Unlimited (0 = no cap), alert-only at the 90% mark of zero (effectively disables alerts)
abc accounting set --namespace lab-internal --monthly 0
```

When `current_spend / monthly` reaches `alert-at`, an alert is emitted; when it reaches `block-at`, new pipeline / job submissions in the namespace are rejected by the policy service until the next billing cycle or a `set --monthly` raise.

---

## `report compliance`

Fetch **compliance** posture from the ABC API (`GET /v1/compliance`). Uses global **`--url`**, **`--access-token`**, and optional **`--workspace`**. (Formerly the top-level `abc compliance`; folded under `abc report` in the verb-tree restructure.)

| Flag      | Description                          |
|-----------|--------------------------------------|
| `--scope` | Optional scope filter (`scope` query) |

```bash
abc report compliance --workspace ws-123
abc report compliance --scope workspace
```

---

## `admin services`

Inspect backend service health and versions.

Valid service names: `nomad`, `jurist`, `minio`, `api`, `tus`, `cloud-gateway`, `xtdb`, `supabase`, `tailscale`, `khan`

### `admin services ping <service>`

Check connectivity to a specific backend service.

```bash
abc admin services ping nomad
abc admin services ping minio
abc admin services ping xtdb
```

### `admin services version <service>`

Show the version of a specific backend service.

```bash
abc admin services version nomad
abc admin services version jurist
```

