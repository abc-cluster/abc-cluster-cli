---
sidebar_position: 5
---

# secrets

Store secrets and hand them to jobs without putting the value in a job definition.

| Backend | Where secrets are kept | Can jobs read them? |
|---|---|---|
| `local` (default) | encrypted in `~/.abc/config.yaml` | no |
| `nomad` | Nomad Variables, `abc/secrets/<namespace>/<name>` | yes |
| `vault` | Vault KV v2, `secret/data/abc/<namespace>/<name>` | yes |

Choose one with `--backend`. A context whose credentials come from a broker uses the
broker's store unless you pass `--backend`.

`<namespace>` is the group the context belongs to, which is also where its jobs look.
Before v0.1.86 many contexts stored secrets under `default` instead; read those with
`--namespace default` and set them again.

## Set, read, list, delete

```bash
abc secrets set db-password "…" --backend nomad
abc secrets get db-password --backend nomad
abc secrets list --backend nomad
abc secrets delete db-password --backend nomad
```

Writing to `nomad` or `vault` needs a token with write access. `list` shows only what
your token may read, so an empty list does not prove there are no secrets.

The local backend asks for `--unsafe-local`:

```bash
abc secrets init --unsafe-local                 # once: create the encryption password
abc secrets set my-key "…" --unsafe-local
```

## Let jobs read secrets

An administrator runs this once per namespace. It needs a management token:

```bash
abc secrets backend setup --backend nomad --namespace su-mbhg-hostgen
```

## Use a secret

In a [job](./jobs.md), as an environment variable or a file:

```bash
#ABC --secret=DB_PASSWORD=db-password
#ABC --secret-file=rclone.conf=my-rclone-conf
```

In a [pipeline](./pipeline.md), as a parameter value: `--param token=secret://db-password`.

For a template you write yourself, print the reference:

```bash
$ abc secrets ref db-password --backend nomad
{{ with nomadVar "abc/secrets/su-mbhg-hostgen/db-password" }}{{ index . "value" }}{{ end }}
```
