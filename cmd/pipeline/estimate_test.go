package pipeline

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	acct "github.com/abc-cluster/abc-cluster-cli/internal/accounting"
	"github.com/abc-cluster/abc-cluster-cli/internal/report"
)

func estimateRow(ref, status string, cost float64, u *report.WorkerUsage) report.RunRow {
	return report.RunRow{WorkloadRef: ref, Status: status, CostZAR: cost, CPUHours: cost * 2, WalltimeSec: 3600, Workers: u}
}

func TestComparableRuns(t *testing.T) {
	all := &report.WorkerUsage{TasksTotal: 4, TasksCounted: 4}
	rows := []report.RunRow{
		estimateRow("nf-core/rnaseq", "completed", 1, all),
		estimateRow("https://github.com/nf-core/rnaseq.git", "completed", 2, all),
		estimateRow("nf-core/sarek", "completed", 90, all),                                                                  // another pipeline
		estimateRow("nf-core/rnaseq", "failed", 91, all),                                                                    // stopped early
		estimateRow("nf-core/rnaseq", "completed", 92, nil),                                                                 // head job only
		estimateRow("nf-core/rnaseq", "completed", 93, &report.WorkerUsage{TasksTotal: 4, TasksCounted: 3}),                 // counted in part
		estimateRow("nf-core/rnaseq", "completed", 94, &report.WorkerUsage{TasksTotal: 1, TasksCounted: 1, TasksCached: 3}), // resumed
	}
	got := comparableRuns(rows, "NF-core/rnaseq")
	if len(got) != 2 || got[0].CostZAR != 1 || got[1].CostZAR != 2 {
		t.Fatalf("picked %+v, want the first two", got)
	}
	many := make([]report.RunRow, 20)
	for i := range many {
		many[i] = rows[0]
	}
	if n := len(comparableRuns(many, "nf-core/rnaseq")); n != estimateRuns {
		t.Errorf("used %d runs, want %d", n, estimateRuns)
	}
}

func TestRenderEstimate(t *testing.T) {
	u := &report.WorkerUsage{TasksTotal: 4, TasksCounted: 4}
	runs := []pastRun{
		{RunRow: estimateRow("p", "completed", 30, u), work: 40e9, results: 10e9, workKnown: true, resultsKnown: true},
		{RunRow: estimateRow("p", "completed", 10, u)}, // its files could not be read
		{RunRow: estimateRow("p", "completed", 12, u), work: 20e9, workKnown: true},
	}
	render := func(card acct.RateCard, downloads int) string {
		var out bytes.Buffer
		renderEstimate(&out, "p", runs, card, downloads)
		return regexp.MustCompile(` +`).ReplaceAllString(out.String(), " ")
	}
	out := render(acct.ZADefaults(), 1)
	for _, want := range []string{
		"from 3 earlier runs",
		"Compute R 10.00 R 12.00 R 30.00",
		"Keeping the work dir, per month R 2.00 R 3.00 R 4.00", // a run without sizes is left out, not taken as 0
		"Keeping the results, per month R 1.00 R 1.00 R 1.00",
		"Traffic inside the site not set",
		"Downloading the results once not set",
		"set cost.network_site_gb=",
		"set cost.network_link_gb=",
		"Nothing was submitted.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	card := acct.ZADefaults()
	card.Cost.NetworkLinkGb = acct.RateValue{Value: 0.85, Source: acct.SourceLocal}
	card.Cost.NetworkSiteGb = acct.RateValue{Value: 0.05, Source: acct.SourceLocal}
	if out := render(card, 1); !strings.Contains(out, "results once R 8.50 R 8.50 R 8.50") ||
		!strings.Contains(out, "inside the site, at least R 1.00 R 1.50 R 2.00") || strings.Contains(out, "To price it") {
		t.Errorf("with both rates:\n%s", out)
	}
	if out := render(card, 20); !strings.Contains(out, "results 20 times R 170.00 R 170.00 R 170.00") {
		t.Errorf("20 downloads:\n%s", out)
	}
	card.Cost.NetworkSiteGb.Value = 0 // chosen, so it is a price and not a gap
	if out := render(card, 0); !strings.Contains(out, "at least R 0.00 R 0.00 R 0.00") || !strings.Contains(out, "results 0 times R 0.00") {
		t.Errorf("free traffic, no download:\n%s", out)
	}
}

func TestStandardOutDir(t *testing.T) {
	work := derivedWorkDir("lab", "user", "ann", "ann-1798197536482913")
	if got, want := standardOutDir(work), derivedOutDir("lab", "user", "ann", "ann-1798197536482913"); got != want {
		t.Errorf("standardOutDir(%s) = %q, want %q", work, got, want)
	}
	for _, other := range []string{"s3://lab/ann/work/", "/work/nextflow-work", ""} {
		if got := standardOutDir(other); got != "" {
			t.Errorf("standardOutDir(%q) = %q, want none", other, got)
		}
	}
}
