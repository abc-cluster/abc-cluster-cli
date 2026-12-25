package state

import (
	"context"
	"database/sql"

	"github.com/abc-cluster/abc-cluster-cli/internal/usage"
)

// UsageRun is a finished pipeline run whose worker usage is not recorded yet.
type UsageRun struct {
	RunID       string
	NomadJobID  string
	WorkdirRoot string
	SubmittedAt int64
	CompletedAt int64
}

// RunsWithoutUsage lists finished pipeline runs of a context, newest first,
// that nobody has looked up worker usage for.
func RunsWithoutUsage(ctx context.Context, db *sql.DB, contextName string, limit int) ([]UsageRun, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT run_id, nomad_job_id, workdir_root, submitted_at, completed_at FROM runs
		 WHERE context_name = ? AND verb = 'pipeline' AND usage_source IS NULL
		   AND completed_at IS NOT NULL
		   AND COALESCE(nomad_job_id,'') <> '' AND workdir_root LIKE 's3://%'
		 ORDER BY submitted_at DESC LIMIT ?`, contextName, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UsageRun
	for rows.Next() {
		var r UsageRun
		if err := rows.Scan(&r.RunID, &r.NomadJobID, &r.WorkdirRoot, &r.SubmittedAt, &r.CompletedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// RecordRunUsage stores a run's worker usage and adds what the workers reserved
// to the run's own hours, which until then hold the head job alone. One
// statement, guarded on usage_source, so two abc processes cannot add it twice.
func RecordRunUsage(ctx context.Context, db *sql.DB, runID string, s usage.Summary) error {
	_, err := db.ExecContext(ctx, `
		UPDATE runs SET usage_source = 'trace',
		       cpu_hours = COALESCE(cpu_hours,0) + ?, memory_gb_hours = COALESCE(memory_gb_hours,0) + ?,
		       tasks_total = ?, tasks_counted = ?, tasks_measured = ?, tasks_cached = ?,
		       worker_cpu_hours = ?, worker_cpu_hours_used = ?,
		       worker_mem_gb_hours = ?, worker_mem_gb_hours_peak = ?,
		       worker_read_bytes = ?, worker_written_bytes = ?
		 WHERE run_id = ? AND usage_source IS NULL`,
		s.CPUHours, s.MemGBHours,
		s.TasksTotal, s.TasksCounted, s.TasksMeasured, s.TasksCached,
		s.CPUHours, s.CPUHoursUsed, s.MemGBHours, s.MemGBHoursPeak,
		s.ReadBytes, s.WrittenBytes, runID)
	return err
}

// MarkRunUsageMissing notes that a finished run left no trace, so it is not
// looked for again.
func MarkRunUsageMissing(ctx context.Context, db *sql.DB, runID string) error {
	_, err := db.ExecContext(ctx,
		`UPDATE runs SET usage_source = 'none' WHERE run_id = ? AND usage_source IS NULL`, runID)
	return err
}

// MarkRunUnknown closes a run whose job Nomad no longer knows. completed_at
// stays NULL: when it ended, and what it used, cannot be found out any more.
func MarkRunUnknown(ctx context.Context, db *sql.DB, runID, reason string) error {
	_, err := db.ExecContext(ctx,
		`UPDATE runs SET status = 'unknown', exit_reason = ? WHERE run_id = ? AND status = 'running'`, reason, runID)
	return err
}
