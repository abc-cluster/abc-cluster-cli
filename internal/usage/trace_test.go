package usage

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"
)

const header = "task_id\thash\tname\tstatus\tsubmit\tstart\tcomplete\trealtime\t%cpu\tcpus\tmemory\tpeak_rss\trchar\twchar\n"

func row(hash, status, submit, start, complete, rest string) string {
	return strings.Join([]string{"1", hash, "A", status, submit, start, complete, rest}, "\t") + "\n"
}

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestSummarize_ReservedAndUsed(t *testing.T) {
	tr := header +
		// 1 h on 4 cores and 8 GB, using 150% of a core for 30 min
		row("aa/1", "COMPLETED", "2026-12-25 10:00:00.000", "2026-12-25 10:10:00.000", "2026-12-25 11:10:00.000",
			"30m\t150.0%\t4\t8 GB\t2 GB\t1 KB\t2 MB") +
		// a failed attempt held its cores too; no memory request, so not fully counted
		row("aa/2", "FAILED", "2026-12-25 10:00:01.000", "2026-12-25 10:00:00", "2026-12-25 10:30:00",
			"-\t-\t2\t-\t-\t-\t-") +
		"#abc-stats succeeded=1 failed=2\n"
	s, err := Summarize(time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC), strings.NewReader(tr))
	if err != nil {
		t.Fatal(err)
	}
	near(t, "CPUHours", s.CPUHours, 5)
	near(t, "CPUHoursUsed", s.CPUHoursUsed, 0.75)
	near(t, "MemGBHours", s.MemGBHours, 8)
	near(t, "MemGBHoursPeak", s.MemGBHoursPeak, 2)
	if s.ReadBytes != 1024 || s.WrittenBytes != 2<<20 {
		t.Errorf("bytes = %d / %d", s.ReadBytes, s.WrittenBytes)
	}
	// Nextflow says 3 tasks ran, the trace holds 2, and one of those is complete.
	if s.TasksTotal != 3 || s.TasksCounted != 1 || s.TasksMeasured != 1 {
		t.Errorf("tasks = %+v", s)
	}
}

func TestSummarize_CachedTasks(t *testing.T) {
	hour := "1h\t100%\t1\t1 GB\t-\t-\t-"
	mine := func(status string) string {
		return row("bb/1", status, "2026-12-25 10:00:00.000", "2026-12-25 10:00:00", "2026-12-25 11:00:00", hour)
	}
	old := row("bb/2", "CACHED", "2026-12-01 10:00:00.000", "2026-12-01 10:00:00", "2026-12-01 11:00:00", hour)
	submitted := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)

	// Head restarted: its second trace repeats the first task as CACHED.
	s, _ := Summarize(submitted, strings.NewReader(header+mine("COMPLETED")), strings.NewReader(header+mine("CACHED")+old))
	if s.TasksTotal != 1 || s.TasksCached != 1 {
		t.Errorf("restart: %+v", s)
	}
	near(t, "restart CPUHours", s.CPUHours, 1)

	// The first attempt was killed before it could leave a trace.
	s, _ = Summarize(submitted, strings.NewReader(header+mine("CACHED")+old))
	near(t, "lost trace CPUHours", s.CPUHours, 1)
}

func TestSummarize_RawTrace(t *testing.T) {
	start := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC).UnixMilli()
	tr := header + row("cc/1", "COMPLETED", fmt.Sprint(start), fmt.Sprint(start), fmt.Sprint(start+3600_000),
		"1800000\t200.0\t2\t1073741824\t-\t-\t-")
	s, _ := Summarize(time.Time{}, strings.NewReader(tr))
	near(t, "CPUHours", s.CPUHours, 2)
	near(t, "CPUHoursUsed", s.CPUHoursUsed, 1)
	near(t, "MemGBHours", s.MemGBHours, 1)
}

// Set ABC_TEST_TRACE to the 90-genome MTBseq-nf trace to check the published
// figures: 194 core-hours reserved (4 per task) and 84 used, within 2%.
func TestSummarize_NinetyGenomeRun(t *testing.T) {
	path := os.Getenv("ABC_TEST_TRACE")
	if path == "" {
		t.Skip("ABC_TEST_TRACE not set")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// That trace predates the cpus and memory columns; every step had 4 cores.
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	for i := range lines {
		if i == 0 {
			lines[i] += "\tcpus\tmemory"
		} else {
			lines[i] += "\t4\t8 GB"
		}
	}
	s, err := Summarize(time.Time{}, strings.NewReader(strings.Join(lines, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%+v", s)
	if s.TasksCounted != 636 || math.Abs(s.CPUHours-194) > 0.02*194 || math.Abs(s.CPUHoursUsed-84) > 0.02*84 {
		t.Errorf("got %d tasks, %.1f reserved, %.1f used", s.TasksCounted, s.CPUHours, s.CPUHoursUsed)
	}
}
