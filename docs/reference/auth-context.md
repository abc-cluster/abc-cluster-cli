---
sidebar_position: 3
---

# auth context / config

Manage cluster contexts and local configuration.

> `abc context ...` was moved to `abc auth context ...`, and the old name has been removed.

## auth context add

Create a new named context and make it active:

```bash
abc auth context add <name> \
  --endpoint https://api.abc-cluster.io \
  --access-token <token> \
  [--workspace-id <workspace-id>] \
  [--region <region>] \
  [--organization-id <org-id>]
```

## auth context list

```bash
abc auth context list
```

## auth context use

Switch the active context:

```bash
abc auth context use <name>
# or via env var (one-shot override):
ABC_CLI_CONTEXT=dev abc job list
```

## auth context delete

```bash
abc auth context delete <name>
```

## config init

Create `~/.abc/config.yaml` with a blank `default` context:

```bash
abc config init
```

## config set / get / list / unset

```bash
abc config set active_context dev
abc config get active_context
abc config list
abc config unset active_context
```

Common config keys:

| Key | Description |
|---|---|
| `active_context` | Default context name |
| `contexts.<name>.url` | API endpoint |
| `contexts.<name>.access_token` | Access token |
| `contexts.<name>.workspace_id` | Workspace ID |
| `contexts.<name>.controller_url` | abc-controller-svc endpoint for the capability probe (optional; when set, `abc cluster capabilities sync` probes here instead of Nomad) |
| `contexts.<name>.cluster_type` | `abc-seedling` (canonical short form). Long-form `abc-cluster-seedling` and the `-tended` variant are accepted aliases; legacy `abc-nodes` / `abc-seed` resolve to the new canonical on read. Used by tier-default capability seeding. |
