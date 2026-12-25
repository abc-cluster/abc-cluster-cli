package pipeline

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/abc-cluster/abc-cluster-cli/cmd/data"
	acct "github.com/abc-cluster/abc-cluster-cli/internal/accounting"
	abccfg "github.com/abc-cluster/abc-cluster-cli/internal/config"
	"github.com/abc-cluster/abc-cluster-cli/internal/report"
	"github.com/abc-cluster/abc-cluster-cli/internal/state"
	"github.com/spf13/cobra"
)

// estimateRuns bounds how many earlier runs an estimate looks at, newest first.
const estimateRuns = 5

// pastRun is what one earlier run of the pipeline used.
type pastRun struct {
	report.RunRow
	work, results int64 // bytes left in the work dir and in the results folder

	// Whether those could be read. A run's --outdir is not recorded, so its
	// results are found only in the standard place beside the work dir.
	workKnown, resultsKnown bool
}

// runEstimate prices the network from file sizes, because traffic itself is not
// measured: every file in a work dir was sent to storage once, and the results
// cross the institution's link each time someone downloads them.
func runEstimate(cmd *cobra.Command, repository string, downloads int) error {
	if strings.TrimSpace(repository) == "" {
		return fmt.Errorf("--estimate needs a pipeline")
	}
	if downloads < 0 {
		return fmt.Errorf("--downloads cannot be negative")
	}
	ctx, out := cmd.Context(), cmd.OutOrStdout()
	contextName := state.ActiveContextName()
	db, err := state.Open()
	if err != nil {
		return fmt.Errorf("open local state: %w", err)
	}
	defer db.Close()
	CollectUsage(ctx, db, contextName, cmd.ErrOrStderr())

	card, err := report.LoadRateCard(contextName)
	if err != nil {
		return err
	}
	res, err := report.QueryRuns(ctx, db, report.RunsQuery{ContextName: contextName, Verb: "pipeline", Limit: 1000}, card)
	if err != nil {
		return fmt.Errorf("query runs: %w", err)
	}
	runs := comparableRuns(res.Rows, repository)
	if len(runs) == 0 {
		fmt.Fprintf(out, "No estimate for %s: no earlier run on %s was completed and fully counted.\n", repository, contextName)
		fmt.Fprintln(out, "Run it once on a small input, then `abc report runs`, and ask again.")
		return nil
	}

	if c, err := abccfg.Load(); err == nil {
		for i := range runs {
			if err := runs[i].measureFiles(cmd, c.ActiveCtx()); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "[abc] could not read the file sizes of %s: %v\n", runs[i].NomadJobID, err)
			}
		}
	}
	renderEstimate(out, repository, runs, card, downloads)
	return nil
}

// comparableRuns picks the runs an estimate may be based on: completed, every
// task counted, and nothing reused from an earlier run, which would make them
// look cheaper than a fresh one.
func comparableRuns(rows []report.RunRow, repository string) []pastRun {
	want := normalRepository(repository)
	var out []pastRun
	for _, r := range rows {
		if normalRepository(r.WorkloadRef) != want || r.Status != "completed" ||
			r.Workers == nil || r.Workers.Partial() || r.Workers.TasksCached > 0 || r.Workers.TasksTotal == 0 {
			continue
		}
		if out = append(out, pastRun{RunRow: r}); len(out) == estimateRuns {
			break
		}
	}
	return out
}

// normalRepository makes `nf-core/rnaseq` and its GitHub address the same.
func normalRepository(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "github.com/")
	return strings.TrimSuffix(strings.TrimRight(s, "/"), ".git")
}

// measureFiles adds up what the run left in storage.
func (r *pastRun) measureFiles(cmd *cobra.Command, abcCtx abccfg.Context) error {
	sum := func(dir string) (bytes, files int64, err error) {
		err = data.WalkObjects(cmd.Context(), abcCtx, strings.TrimRight(dir, "/")+"/", func(_ string, size int64, _ time.Time) {
			bytes += size
			files++
		})
		return bytes, files, err
	}
	if !strings.HasPrefix(r.WorkdirRoot, "s3://") {
		return nil
	}
	n, files, err := sum(r.WorkdirRoot)
	if err != nil {
		return err
	}
	r.work, r.workKnown = n, files > 0 // an emptied work dir says nothing about the next run
	if dir := standardOutDir(r.WorkdirRoot); dir != "" {
		if n, files, err = sum(dir); err != nil {
			return err
		}
		r.results, r.resultsKnown = n, files > 0
	}
	return nil
}

// standardOutDir is the results folder abc gives a run by default, found from
// its work dir; "" when the work dir is not in the standard layout.
func standardOutDir(workDir string) string {
	cache := deriveCloudCachePath(workDir)
	parts := strings.Split(cache, "/") // s3: "" bucket scope user cache tag ""
	if len(parts) != 8 {
		return ""
	}
	return derivedOutDir(parts[2], parts[3], parts[4], parts[6])
}

func renderEstimate(w io.Writer, repository string, runs []pastRun, card acct.RateCard, downloads int) {
	sym := "R"
	if c := card.Currency.Value; c != "" && c != "ZAR" {
		sym = c
	}
	from := fmt.Sprintf("%d earlier runs", len(runs))
	if len(runs) == 1 {
		from = "1 earlier run"
	}
	fmt.Fprintf(w, "Estimate · %s · from %s\n%s\n", repository, from, strings.Repeat("─", 76))
	fmt.Fprintf(w, "%-34s  %11s  %11s  %11s\n", "", "LOWEST", "MIDDLE", "HIGHEST")

	line := func(label string, format func(float64) string, value func(pastRun) float64, keep func(pastRun) bool) {
		var v []float64
		for _, r := range runs {
			if keep == nil || keep(r) {
				v = append(v, value(r))
			}
		}
		if len(v) == 0 {
			fmt.Fprintf(w, "%-34s  %11s\n", label, "not known")
			return
		}
		slices.Sort(v)
		mid := (v[(len(v)-1)/2] + v[len(v)/2]) / 2
		fmt.Fprintf(w, "%-34s  %11s  %11s  %11s\n", label,
			format(v[0]), format(mid), format(v[len(v)-1]))
	}
	workKnown := func(r pastRun) bool { return r.workKnown }
	resultsKnown := func(r pastRun) bool { return r.resultsKnown }
	money := func(v float64) string { return sym + " " + report.FormatAmount(v) }
	count := func(v float64) string { return fmt.Sprintf("%.0f", v) }
	duration := func(v float64) string { return (time.Duration(v) * time.Second).String() }

	line("Compute", money, func(r pastRun) float64 { return r.CostZAR }, nil)
	line("  core-hours reserved", report.FormatAmount, func(r pastRun) float64 { return r.CPUHours }, nil)
	line("  tasks", count, func(r pastRun) float64 { return float64(r.Workers.TasksTotal) }, nil)
	perMonth := card.Cost.StoragePersistentGbMonth.Value
	gb := func(n int64) float64 { return float64(n) / 1e9 }
	line("Keeping the results, per month", money, func(r pastRun) float64 { return gb(r.results) * perMonth }, resultsKnown)
	line("  GB", report.FormatAmount, func(r pastRun) float64 { return gb(r.results) }, resultsKnown)
	line("Keeping the work dir, per month", money, func(r pastRun) float64 { return gb(r.work) * perMonth }, workKnown)
	line("  GB", report.FormatAmount, func(r pastRun) float64 { return gb(r.work) }, workKnown)
	site := card.Cost.NetworkSiteGb
	if site.IsSet() {
		line("Traffic inside the site, at least", money, func(r pastRun) float64 { return gb(r.work) * site.Value }, workKnown)
	} else {
		fmt.Fprintf(w, "%-34s  %11s\n", "Traffic inside the site", "not set")
	}
	times := "once"
	if downloads != 1 {
		times = fmt.Sprintf("%d times", downloads)
	}
	perGB, linkSet := card.Cost.DownloadPerGb()
	if linkSet {
		line("Downloading the results "+times, money, func(r pastRun) float64 { return gb(r.results) * perGB * float64(downloads) }, resultsKnown)
	} else {
		fmt.Fprintf(w, "%-34s  %11s\n", "Downloading the results "+times, "not set")
	}
	line("Time, start to end", duration, func(r pastRun) float64 { return float64(r.WalltimeSec) }, nil)

	fmt.Fprintln(w)
	fmt.Fprintln(w, "This is what earlier runs cost, whatever their input. Compare the number of")
	fmt.Fprintln(w, "tasks: a run on more samples costs more. Bringing the input in is not included.")
	fmt.Fprintln(w, "Traffic is worked out from file sizes, not measured. Inside the site it counts")
	fmt.Fprintln(w, "what tasks stored, not what they fetched, so the real figure is higher.")
	if !site.IsSet() || !linkSet {
		fmt.Fprintln(w, "To price it, set a rate per GB (0 is allowed):")
	}
	if !site.IsSet() {
		fmt.Fprintln(w, "  abc config accounting set cost.network_site_gb=<rate>")
	}
	if !linkSet {
		fmt.Fprintln(w, "  abc config accounting set cost.network_link_gb=<rate>")
	}
	fmt.Fprintln(w, "Nothing was submitted.")
}
