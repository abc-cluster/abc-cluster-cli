-- 0016_runs_worker_usage.sql: what a pipeline's worker tasks reserved and used.
--
-- Read from the Nextflow trace the head job leaves in the work dir. When it is
-- recorded, runs.cpu_hours / memory_gb_hours are raised in the same UPDATE to
-- head + workers, so every existing report total becomes complete.
--
-- usage_source: NULL    not looked for yet
--               'trace' counted from the trace
--               'none'  the run finished and left no trace; not looked for again
--
-- worker_read_bytes / worker_written_bytes are bytes the task processes read
-- and wrote (rchar / wchar). They are NOT network traffic.

ALTER TABLE runs ADD COLUMN usage_source             TEXT;
ALTER TABLE runs ADD COLUMN tasks_total              INTEGER;
ALTER TABLE runs ADD COLUMN tasks_counted            INTEGER;
ALTER TABLE runs ADD COLUMN tasks_measured           INTEGER;
ALTER TABLE runs ADD COLUMN tasks_cached             INTEGER;
ALTER TABLE runs ADD COLUMN worker_cpu_hours         REAL;
ALTER TABLE runs ADD COLUMN worker_cpu_hours_used    REAL;
ALTER TABLE runs ADD COLUMN worker_mem_gb_hours      REAL;
ALTER TABLE runs ADD COLUMN worker_mem_gb_hours_peak REAL;
ALTER TABLE runs ADD COLUMN worker_read_bytes        INTEGER;
ALTER TABLE runs ADD COLUMN worker_written_bytes     INTEGER;
