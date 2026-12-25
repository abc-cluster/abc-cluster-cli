package pipeline

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/abc-cluster/abc-cluster-cli/internal/state"
	"github.com/abc-cluster/abc-cluster-cli/internal/usage"
)

// usageRunsPerCall bounds how many finished runs one report looks up, so a
// long backlog is worked off over several calls instead of delaying one.
const usageRunsPerCall = 20

// usageRetryFor is how long after a run ended an unreadable trace is retried.
const usageRetryFor = 7 * 24 * time.Hour

// CollectUsage records worker usage for the finished pipeline runs of the
// active context that have none yet, newest first, from the traces their head
// jobs left in the work dir. Returns how many runs were counted. Problems are
// reported to log and never fail the caller.
func CollectUsage(ctx context.Context, db *sql.DB, contextName string, log io.Writer) int {
	runs, err := state.RunsWithoutUsage(ctx, db, contextName, usageRunsPerCall)
	if err != nil {
		fmt.Fprintf(log, "[abc] usage: %v\n", err)
		return 0
	}
	if len(runs) == 0 {
		return 0
	}
	s3, err := newS5(ctx)
	if err != nil {
		fmt.Fprintf(log, "[abc] usage: cannot read pipeline traces: %v\n", err)
		return 0
	}
	return collectUsage(ctx, db, s3, runs, log)
}

type traceStore interface {
	ls(prefix string) ([]string, error)
	cat(url string) (string, error)
}

func collectUsage(ctx context.Context, db *sql.DB, s3 traceStore, runs []state.UsageRun, log io.Writer) int {
	counted, unread := 0, 0
	var firstErr error
	for _, r := range runs {
		sum, found, err := readUsage(s3, r)
		if err != nil {
			// Unreachable store or refused credentials: try again next time,
			// but not for ever, or old runs in a bucket this context may not
			// read would crowd out the new ones.
			if time.Since(time.Unix(r.CompletedAt, 0)) < usageRetryFor {
				unread++
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
		}
		if !found {
			err = state.MarkRunUsageMissing(ctx, db, r.RunID)
		} else if err = state.RecordRunUsage(ctx, db, r.RunID, sum); err == nil {
			counted++
		}
		if err != nil {
			fmt.Fprintf(log, "[abc] usage: run %s: %v\n", r.RunID, err)
		}
	}
	if firstErr != nil {
		msg, _, _ := strings.Cut(firstErr.Error(), "\n")
		fmt.Fprintf(log, "[abc] usage: could not read the task trace of %d run(s): %s\n", unread, msg)
	}
	return counted
}

func readUsage(s3 traceStore, r state.UsageRun) (usage.Summary, bool, error) {
	// The head writes one file per attempt here; see usagePublisher in
	// internal/hclgen/pipeline.
	files, err := s3.ls(strings.TrimRight(r.WorkdirRoot, "/") + "/.abc/usage/" + r.NomadJobID + "/")
	if err != nil {
		if strings.Contains(err.Error(), "no object found") {
			return usage.Summary{}, false, nil
		}
		return usage.Summary{}, false, err
	}
	sort.Strings(files)
	var traces []io.Reader
	for _, f := range files {
		body, err := s3.cat(f)
		if err != nil {
			return usage.Summary{}, false, err
		}
		traces = append(traces, strings.NewReader(body))
	}
	if len(traces) == 0 {
		return usage.Summary{}, false, nil
	}
	sum, err := usage.Summarize(time.Unix(r.SubmittedAt, 0), traces...)
	return sum, err == nil, err
}
