# Changelog

All notable changes to `abc-cluster-cli` are documented here. Format loosely follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versions before v0.1.40 are
not individually documented — see `git tag` for the full history.

## v0.1.87 — 2026-12-25
- `abc pipeline run --estimate` prices traffic from file sizes: what the tasks
  sent to storage, and the results times `--downloads` (default 1). It is an
  estimate; traffic is not measured, and what tasks fetch is not included.
- `abc report --show-rate-card` lists the stored-file rate and the three network
  rates, which it left out.
- Hints, help texts and docs no longer name commands, flags or defaults that do
  not exist. A test now checks them against the real commands. The secrets page
  was rewritten, and the `pipeline run` defaults and data commands corrected.
- `abc data sync` accepts `--delete`, `--dry-run` and `--yes`. Its help offered
  the first two, but they were always refused. `--delete` lists what it will
  remove and asks, and it refuses a source that is empty, is not a folder, or
  overlaps the destination.
- `abc data sync` accepts a storage folder as the source. This always failed.
- `abc data sync --tool` is deprecated: `rclone` never worked, and s5cmd is always
  used.

## v0.1.86 — 2026-12-25
- `abc report storage [s3-uri]`: what the files in cluster storage cost each
  month, by kind (work dirs, results, cache), by user, and the largest folders.
- `abc pipeline run <pipeline> --estimate`: what up to five earlier runs of the
  pipeline cost, without submitting anything. Only completed runs with every
  task counted are used.
- Three network rates replace `cost.storage_egress_gb`: `cost.network_site_gb`,
  `cost.network_link_gb` and `cost.network_cloud_out_gb`. They have no built-in
  value, so reports say "not set" until you choose one, and 0 is a valid choice.
  A `storage_egress_gb` already in a config file is read as the link rate.
- `abc data du` without an address reads the user's area in their group's bucket.
  For most members it asked for a bucket called `default`.
- `abc data download` and `abc data fetch` store files in the group's bucket too,
  instead of one called `default`. A context without a group gets a clear error.
- `abc secrets` keeps secrets in the group's namespace, where jobs look for them.
  Many contexts stored them under `default`; read those with `--namespace default`.

## v0.1.85 — 2026-12-25
- `abc report runs` now counts a pipeline's worker tasks, not only its head job,
  and shows a cost for it. The head turns on Nextflow's trace (a pipeline's own
  `trace` settings win) and copies it into the work dir; the report adds up what
  the tasks reserved and used. The new TASKS column shows how many were counted.
  Needs an S3 work dir, and applies to runs submitted from this version on.
- `abc accounting` says when a total is too low because pipelines in it count
  their head job only.
- A pipeline head's CPU request is converted with the clock speed of the node it
  ran on. It was taken as 1000 MHz per core, 3.5 times too many on a 3500 MHz node.
- Runs whose job Nomad no longer has are closed as `unknown` instead of being
  asked about on every report. Reports only ask the cluster a run belongs to.
- `abc pipeline run --wait` records the job ID before it waits, so an interrupted
  wait no longer leaves a run that can never be completed. It also no longer stops
  with `unknown task name "nf-task"` when the head has not started yet.
- The background watcher no longer closes the shared database handle before it
  writes a run's result; the write failed while the log reported success.
- The first run of this version upgrades `~/.abc/db/local.db`; older `abc`
  versions then refuse to open it.
- The `cmd/job` and `cmd/module` tests no longer write to the developer's own
  `~/.abc/db/local.db`.
- `abc pipeline run`: two runs submitted by the same user in the same second no
  longer get the same run tag. Nomad replaced the first job with the second, so
  the first run was lost without an error, and the two shared a work dir. The
  tag now ends in six more random digits (`abhi-1798197536482913`). Runs with
  the old, shorter tag can still be stopped, inspected and resumed.
- `abc pipeline stop` works for users with a dash in their name (`solar-civet`);
  it answered `could not read a run tag`.

## v0.1.84 — 2026-11-09
- `abc pipeline run`: `nf-nomad-s5cmd` defaults to 0.1.10 (was 0.1.7).

## v0.1.83 — 2026-11-06
- `abc job run`: new `--secret=ENV=<name>` and `--secret-file=[<file>=]<name>`
  (flags and `#ABC` directives) read `abc secrets` into a batch job at alloc
  start — as an env var, or as a file under `$NOMAD_SECRETS_DIR` for multi-line
  values such as an `rclone.conf`. The job definition carries only the
  `nomadVar` reference, never the value. `secret://<name>` is accepted, same as
  `pipeline run` params. Rejected with the `slurm`/`pbs` drivers, which render
  no Nomad templates. Previously the only way to get a secret into a job was
  to hand-edit the generated HCL.
- `abc secrets backend setup --backend nomad` now actually grants job
  allocations read access. The policy it wrote put `variables` at the top
  level, which Nomad's strict policy parser rejects (so setup could never
  succeed), and it carried no `JobACL`, so even a valid policy would never have
  reached allocations — their templates block as
  `Missing: nomad.var.block(...)`. It now nests the rule in
  `namespace "<ns>" { … }`, attaches it to every job in the namespace, and is
  named per namespace (`abc-secrets-alloc-read-<ns>`) so setting up a second
  namespace no longer overwrites the first.
- `abc secrets list` no longer reports "No secrets" as if the namespace were
  empty: Nomad hides variables the caller's token cannot read, so the message
  now says what is *visible* and that admin-written secrets may still exist.

## v0.1.70 — 2026-07-08
- `abc job run`: unconstrained runs now default `node_pool` to `worker_pool`
  ("compute") instead of `head_pool` ("platform") — an ad-hoc job script is
  the workload itself (the analog of a pipeline's worker tasks), not a
  lightweight orchestrator, so it belongs on the compute pool. Previously
  every unconstrained `abc job run` on seedling-prod landed only on aither
  (the sole platform-pool node) instead of the compute pool
  (nomad01/02/03, oci-af).
- Fixed the generated `docs/` site's `url`/`baseUrl` (`docusaurus.config.ts`)
  — hardcoded a domain that has never resolved, so every canonical link,
  Open Graph tag, and Twitter card on the live docs site pointed at a dead
  host instead of `seedling.abc-cluster.cloud`.
- Public seedling docs no longer mention the grove/garden tiers — neither
  is shipped, and referencing them (a comparison table, a "Grove-tier
  roadmap" section, dangling links to already tier-hidden pages) leaked
  unshipped roadmap content to seedling-tier readers.
- Removed the compiled-in default API endpoint (`https://api.abc-cluster.io`,
  also never resolved) that `EnsureDefaultContext()` seeded into every fresh
  `config.yaml`, `abc auth login`'s prompt fell back to, and the `data` API
  client would attempt to hit. Real onboarded users are unaffected (the
  seedling claim-code flow stamps a working endpoint directly and never
  touches this path); a cold `abc config init`/`abc auth login` with no
  prior config now gets a clear "required"/"empty" error instead of a DNS
  failure against a domain that was never registered.

## v0.1.69 — 2026-07-06
- `abc pipeline run --node`: the head job's node constraint now uses
  `node.unique.name` instead of the OS-level hostname, matching the attribute
  `--pin-workers` and `--worker-exclude-host` already used. Previously a
  single `--node` value couldn't place both head and workers on any node
  whose OS hostname differs from its Nomad node name (e.g. oci-af).
- `--worker-exclude-host` is now repeatable (previously a later value silently
  replaced an earlier one).
- `--pin-workers` no longer silently drops the worker job's `nodePool` line,
  which left per-task Nomad jobs on the zero-node `default` pool.
- S3-workdir pipeline workers now mount `nf-work` (RW on every node) instead
  of `abc-tools` as the `/nxf-work` tools carrier, fixing worker registration
  on nodes where `abc-tools` is registered read-only (e.g. aither, oci-af).
- `deployments/abc-nodes/clients/aither-client.hcl` resynced with aither's
  live single-node server+client config — the checked-in file had drifted
  since a 2026-05-07 architecture change and was missing 7 of 8 registered
  host volumes.
- Fixed two `abc app deploy` bugs for data-bucket-backed apps: a missing
  explicit secret key on MinIO service-account creation, and generated
  access-key names exceeding MinIO's 20-character limit.

## v0.1.68 — 2026-07-03
- `abc auth whoami` now caches the Nomad ACL token type
  (`admin.services.nomad.token_type`) and shows it alongside role/group —
  a `management` token bypasses all Nomad ACL policy checks, so
  `group: (none)` on such a context is now flagged as expected rather than
  left ambiguous.

## v0.1.67 — 2026-07-02
- `abc pipeline run` fails fast with an actionable error when a group-less
  user's S3 work-dir would silently derive an inaccessible
  `s3://nextflow-work/` bucket, instead of a confusing Nextflow retry-storm.
- `abc pipeline run --wait --logs` no longer dies with `400 unknown task
  name "main"` when the alloc's task states aren't populated yet —
  resolves the real head task name (`nf-task`/`nextflow`) deterministically.

## v0.1.66 — 2026-07-02
- Pipeline workers now mount `abc-tools` read-only when a work-dir host volume is also
  present (non-S3 pipelines), matching ADR-0061. S3-workdir pipelines still mount it
  read-write (tracked as an open follow-up — see ADR-0061).

## v0.1.65 — 2026-06-30
- Bump pinned nf-nomad `0.4.3` → `0.4.4` (fixes `restart-attempts-0` handling)

## v0.1.64 — 2026-06-30
- Pin `nf-nomad`/`nf-nomad-s5cmd` to stable releases; bump bundled Nextflow to `26.04.3`

## v0.1.63 — 2026-06-27
- Managed uploads now stamp `abc-group` + `abc-key-version` on stored objects, so files
  self-describe which key encrypted them (supports future key rotation)

## v0.1.62 — 2026-06-27
- Fixed upload token exchange for `seedling/v1` contexts (opaque token → Nomad token)

## v0.1.61 — 2026-06-27
- Upload encryption migrated to native age (X25519) — see managed encryption below

## v0.1.60 — 2026-06-27
- Managed encryption: dropped the `--group` flag — the active context is now the sole
  source of truth for which group's key is used

## v0.1.59 — 2026-06-26
- **Managed age encryption.** `abc data encrypt`/`decrypt`/`upload` gained a managed mode
  backed by native age X25519 keys (broker-issued, per-group). Passphrase encryption
  remains available as an alternative. rclone-crypt is no longer the encryption path.

## v0.1.58 — 2026-06-26
- Pipeline runs read `s5cmd` from the `abc-tools` volume instead of downloading it per run

## v0.1.57 — 2026-06-12
- `abc app`: per-deployment ingress resolved from context config (no more
  environment-specific hardcoding)

## v0.1.56 — 2026-06-12
- `abc app list`: full clickable URLs for private/shared apps

## v0.1.55 — 2026-06-12
- `abc app`: `stripPrefix` middleware support for custom-framework private/shared apps;
  dry-run placement warnings

## v0.1.54 — 2026-06-12
- **App exposure planes.** `expose:` now accepts a scalar or array in pipeline/job YAML;
  apps are addressed uniformly at `/apps/<app>`
- Fixed an `abc data` round-trip bug

## v0.1.53 — 2026-06-10
- `abc app`: bridge networking with dynamic ports (no port collisions); configurable
  health-check timeout

## v0.1.52 — 2026-06-08
- `abc pipeline`: `--env`/`--git-token` flags; `abc job logs` auto-resolves the task name;
  `s5cmd` served from the `abc-tools` volume; concurrent-submit throttling

## v0.1.51 — 2026-06-07
- Documented `abc data compress`/`decompress`; fixed stale download tests and download docs

## v0.1.50 — 2026-06-07
- `abc data compress`/`decompress` (zstd); `--compress` on upload/push, `--decompress` on pull

## v0.1.49 — 2026-06-07
- User-secret portability: broker secrets backend, `cred_source`-driven crypt password

## v0.1.48 — 2026-06-06
- `abc whoami`: identity-only output (Nomad is no longer surfaced as an implementation detail)

## v0.1.47 — 2026-06-06
- `abc whoami` UX redesign; upload/push clarified (both verbs kept, distinct purposes)

## v0.1.46 — 2026-06-06
- Renamed the space-saving encrypt/decrypt flag: `--remove-source` → `--replace`

## v0.1.45 — 2026-06-06
- Smart trailing-`/` handling on `list`; content-hash `--force`; `--remove-source` flag

## v0.1.44 — 2026-06-06
- `abc data encrypt`/`decrypt`: no more `.dec` suffix; refuses to silently clobber
  existing files; added `--force`

## v0.1.43 — 2026-06-06
- `abc admin`: `tools.toml` auto-initializes on first run

## v0.1.42 — 2026-06-06
- SDK-based control plane (phases 1–3): `presign`/`ls`/`stat`/`du` via `minio-go`

## v0.1.41 — 2026-06-05
- `abc data` command surface cleanup

## v0.1.40 — 2026-06-04
- **`abc data send`** — ephemeral, expiring file transfer; upload progress bar
