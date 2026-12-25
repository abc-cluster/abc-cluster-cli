package pipeline

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"
)

// The run tag is the prefix shared by a run's head job and every worker job the
// executor submits for it, which is what makes the whole set addressable at
// once. Stopping the head alone leaves the workers running.
func TestRunTagOf(t *testing.T) {
	cases := []struct{ in, want string }{
		{"abhinav-1788628378", "abhinav-1788628378"},                              // bare tag
		{"abhinav-1788628378-nf-head-mtb-resistotyper", "abhinav-1788628378"},     // head
		{"abhinav-1788628378-eecd7d55-SELECT_CONCORDANT", "abhinav-1788628378"},   // worker
		{"abhinav-1788628378-d39cd821-SELECT_FULL@default", "abhinav-1788628378"}, // Nomad UI form
		{"solar-civet-1780492799", "solar-civet-1780492799"},                      // user with a dash
		{"solar-civet-1780492799-nf-head-nextflow-io-hello", "solar-civet-1780492799"},
		{"solar-civet-1780492799482913-d39cd821-SAY_HELLO", "solar-civet-1780492799482913"},
		{"nf-1780492799-nf-head-hello", "nf-1780492799"},              // no whoami
		{"abhi-1780492799-nf-head-run-1780000000", "abhi-1780492799"}, // digits in the pipeline name
		{"abhin-script-job-build_bdq-66a52cc4", ""},                   // a script job, not a run
		{"abc-node-probe-system", ""},                                 // platform job
		{"", ""},
	}
	for _, c := range cases {
		if got := runTagOf(c.in); got != c.want {
			t.Errorf("runTagOf(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// A script job must never be mistaken for a pipeline run — `pipeline stop` on
// one would be a prefix match over unrelated work.
func TestRunTagOf_DoesNotMatchScriptJobs(t *testing.T) {
	for _, id := range []string{
		"abhin-script-job-catjob-75fb6b1c",
		"abhin-script-job-t-1a29993f",
		"abhin-script-job-1780492799-1a29993f",
	} {
		if got := runTagOf(id); got != "" {
			t.Errorf("runTagOf(%q) = %q, want empty — script jobs are not pipeline runs", id, got)
		}
	}
}

// nf-nomad stamps the run correlation onto each worker's job meta. That is what
// decides membership; the name prefix only narrows the candidates cheaply.
func TestMetaBelongsToRun(t *testing.T) {
	const tag = "abhinav-1788623348"
	cases := []struct {
		name string
		meta map[string]string
		want bool
	}{
		{"session name", map[string]string{"nf_session_name": tag}, true},
		{"head job id", map[string]string{"nf_head_job_id": tag + "-nf-head-nf-core-demo"}, true},
		{"abc run name", map[string]string{"abc_run_name": tag + "-nf-head-nf-core-demo"}, true},
		{"no meta at all", map[string]string{}, true}, // name match stands unopposed
		{
			"a different run that shares a name prefix",
			map[string]string{"nf_session_name": "abhinav-17886233480", "nf_head_job_id": "abhinav-17886233480-nf-head-other"},
			false,
		},
		{
			"unrelated job carrying meta",
			map[string]string{"nf_session_name": "abhinav-1700000000"},
			false,
		},
	}
	for _, c := range cases {
		if got := metaBelongsToRun(c.meta, tag); got != c.want {
			t.Errorf("%s: metaBelongsToRun(%v, %q) = %v, want %v", c.name, c.meta, tag, got, c.want)
		}
	}
}

// The whole command for a user with a dash in the name: it stops that run's
// head and workers, head first, and leaves the neighbours alone.
func TestPipelineStop_UserWithDash(t *testing.T) {
	const run = "solar-civet-1780492799"
	jobs := []string{
		run + "-d39cd821-SAY_HELLO",
		run + "-nf-head-hello",
		run + "482913-nf-head-hello", // another run whose tag starts the same
	}
	var mu sync.Mutex
	var stopped []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/v1/job/")
		switch {
		case r.URL.Path == "/v1/jobs":
			var out []map[string]string
			for _, j := range jobs {
				if strings.HasPrefix(j, r.URL.Query().Get("prefix")) {
					out = append(out, map[string]string{"ID": j, "Status": "running"})
				}
			}
			_ = json.NewEncoder(w).Encode(out)
		case r.Method == http.MethodDelete:
			mu.Lock()
			stopped = append(stopped, id)
			mu.Unlock()
			_, _ = w.Write([]byte("{}"))
		default:
			_ = json.NewEncoder(w).Encode(map[string]string{"ID": id})
		}
	}))
	defer srv.Close()

	root := &cobra.Command{Use: "abc"}
	root.AddCommand(NewCmd())
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"pipeline", "stop", run, "--yes", "--nomad-addr", srv.URL, "--namespace", "ns"})
	if err := root.Execute(); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if want := []string{jobs[1], jobs[0]}; !slices.Equal(stopped, want) {
		t.Errorf("stopped %v, want %v\n%s", stopped, want, out.String())
	}
}
