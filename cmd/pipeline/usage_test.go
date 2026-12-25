package pipeline

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/abc-cluster/abc-cluster-cli/internal/state"
)

type fakeStore map[string]string

func (f fakeStore) ls(prefix string) ([]string, error) {
	if e, ok := f["err:"+prefix]; ok {
		return nil, errors.New(e)
	}
	var out []string
	for k := range f {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			out = append(out, k)
		}
	}
	if out == nil {
		return nil, errors.New(`ERROR "ls ` + prefix + `": no object found`)
	}
	return out, nil
}
func (f fakeStore) cat(url string) (string, error) { return f[url], nil }

func usageDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := state.OpenAt(filepath.Join(t.TempDir(), "local.db"))
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestCollectUsage(t *testing.T) {
	db, ctx := usageDB(t), context.Background()
	add := func(id, ctxName, verb, workdir string, done any) {
		if _, err := db.Exec(`INSERT INTO runs (run_id, context_name, verb, workload_ref, submitted_at, completed_at,
			status, cpu_hours, memory_gb_hours, nomad_job_id, workdir_root, created_at)
			VALUES (?,?,?,'wf',1000,?,'completed',0.5,1,?,?,1000)`, id, ctxName, verb, done, "head-"+id, workdir); err != nil {
			t.Fatal(err)
		}
	}
	add("counted", "c", "pipeline", "s3://b/w1/", 2000)
	add("notrace", "c", "pipeline", "s3://b/w2/", 2000)
	add("denied", "c", "pipeline", "s3://b/w3/", time.Now().Unix())
	add("denied-old", "c", "pipeline", "s3://b/w4/", 2000)
	add("running", "c", "pipeline", "s3://b/w1/", nil)
	add("elsewhere", "other", "pipeline", "s3://b/w1/", 2000)
	add("job", "c", "job", "s3://b/w1/", 2000)

	store := fakeStore{
		"s3://b/w1/.abc/usage/head-counted/1.txt": "hash\tstatus\tsubmit\tstart\tcomplete\tcpus\tmemory\n" +
			"a\tCOMPLETED\t2026-12-25 10:00:00\t2026-12-25 10:00:00\t2026-12-25 11:00:00\t4\t8 GB\n",
		"err:s3://b/w3/.abc/usage/head-denied/":     "AccessDenied: status code: 403",
		"err:s3://b/w4/.abc/usage/head-denied-old/": "AccessDenied: status code: 403",
	}
	var log bytes.Buffer
	for i, want := range []int{1, 0} { // a second pass must not add the hours again
		runs, err := state.RunsWithoutUsage(ctx, db, "c", 20)
		if err != nil {
			t.Fatal(err)
		}
		if got := collectUsage(ctx, db, store, runs, &log); got != want {
			t.Errorf("pass %d counted %d runs, want %d (%s)", i, got, want, log.String())
		}
	}

	var cpu, mem float64
	if err := db.QueryRow(`SELECT cpu_hours, memory_gb_hours FROM runs WHERE run_id='counted'`).Scan(&cpu, &mem); err != nil {
		t.Fatal(err)
	}
	if cpu != 4.5 || mem != 9 {
		t.Errorf("head + workers = %v core-h, %v GB-h; want 4.5 and 9", cpu, mem)
	}
	for id, want := range map[string]string{"counted": "trace", "notrace": "none", "denied": "", "denied-old": "none", "running": "", "elsewhere": "", "job": ""} {
		var got string
		if err := db.QueryRow(`SELECT COALESCE(usage_source,'') FROM runs WHERE run_id=?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: usage_source = %q, want %q", id, got, want)
		}
	}
}
