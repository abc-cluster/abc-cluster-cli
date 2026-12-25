package runner

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abc-cluster/abc-cluster-cli/internal/state"
)

func TestReconcileStuckRuns(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var mu sync.Mutex
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()
		switch {
		case r.URL.Path == "/v1/job/done/allocations":
			fmt.Fprint(w, `[{"ID":"a","NodeID":"n1","ClientStatus":"complete","TaskStates":{"nextflow":
				{"StartedAt":"2026-12-25T10:00:00Z","FinishedAt":"2026-12-25T12:00:00Z"}}}]`)
		case r.URL.Path == "/v1/node/n1":
			fmt.Fprint(w, `{"ID":"n1","Attributes":{"cpu.totalcompute":"168000","cpu.numcores":"48"}}`)
		case strings.HasSuffix(r.URL.Path, "/allocations"):
			fmt.Fprint(w, `[]`)
		case r.URL.Path == "/v1/job/queued":
			fmt.Fprint(w, `{"ID":"queued"}`)
		case r.URL.Path == "/v1/job/hidden":
			http.Error(w, "Permission denied", http.StatusForbidden)
		default:
			http.Error(w, "job not found", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	db, err := state.Open()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct{ id, ctx, ns string }{
		{"done", "c", "ns"}, {"gone", "c", "ns"}, {"queued", "c", "ns"}, {"hidden", "c", "ns"},
		{"nonamespace", "c", ""}, {"othercluster", "d", "ns"},
	} {
		if _, err := db.Exec(`INSERT INTO runs (run_id, context_name, verb, workload_ref, submitted_at, status,
			cpu_request, mem_request_gb, nomad_job_id, namespace, created_at)
			VALUES (?,?,'pipeline','wf',1000,'running',1.0,4,?,?,1000)`, r.id, r.ctx, r.id, r.ns); err != nil {
			t.Fatal(err)
		}
	}

	if n := ReconcileStuckRuns(context.Background(), srv.URL, "", "", "c", time.Second, io.Discard, "ns"); n != 2 {
		t.Errorf("reconciled %d runs, want 2", n)
	}
	for id, want := range map[string]string{"done": "completed", "gone": "unknown", "queued": "running",
		"hidden": "running", "nonamespace": "running", "othercluster": "running"} {
		var got string
		if err := db.QueryRow(`SELECT status FROM runs WHERE run_id=?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: status %q, want %q", id, got, want)
		}
	}
	// 1000 MHz on a 3500 MHz core for 2 h.
	var cpu float64
	if err := db.QueryRow(`SELECT cpu_hours FROM runs WHERE run_id='done'`).Scan(&cpu); err != nil {
		t.Fatal(err)
	}
	if math.Abs(cpu-2*1000.0/3500) > 1e-9 {
		t.Errorf("head core-hours = %v, want 0.571", cpu)
	}
	asked = nil
	ReconcileStuckRuns(context.Background(), srv.URL, "", "", "c", time.Second, io.Discard, "ns")
	for _, p := range asked {
		if strings.Contains(p, "gone") {
			t.Errorf("a forgotten job was asked about again: %s", p)
		}
	}
}

// The watcher used to close the shared database handle before its own
// goroutine wrote the result, so the write was lost while the log said it was made.
func TestWatch_WritesCompletion(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/allocations") {
			fmt.Fprint(w, `[{"ID":"a","ClientStatus":"complete","TaskStates":{"t":
				{"StartedAt":"2026-12-25T10:00:00Z","FinishedAt":"2026-12-25T12:00:00Z"}}}]`)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	db, err := state.Open()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO runs (run_id, context_name, verb, workload_ref, submitted_at, status, created_at)
		VALUES ('r','c','job','wf',1000,'running',1000)`); err != nil {
		t.Fatal(err)
	}
	Watch(srv.URL, "", "", WatchTarget{RunID: "r", JobID: "j", Namespace: "ns"}, Config{PollInterval: 20 * time.Millisecond}, nil)
	var status, jobID string
	for range 200 {
		if err := db.QueryRow(`SELECT status, COALESCE(nomad_job_id,'') FROM runs WHERE run_id='r'`).Scan(&status, &jobID); err != nil {
			t.Fatal(err)
		}
		if status == "completed" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if status != "completed" || jobID != "j" {
		t.Errorf("status %q, job %q; want completed, j", status, jobID)
	}
}
