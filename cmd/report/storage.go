package report

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/abc-cluster/abc-cluster-cli/cmd/data"
	cfg "github.com/abc-cluster/abc-cluster-cli/internal/config"
	rep "github.com/abc-cluster/abc-cluster-cli/internal/report"
	"github.com/abc-cluster/abc-cluster-cli/internal/state"
	"github.com/spf13/cobra"
)

func newStorageCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "storage [s3-uri]",
		Short: "What the files in cluster storage cost to keep",
		Long: `Add up the files under an address in cluster storage and show what they cost
each month: by kind (work dirs, results, cache), by user, and the largest
folders. Without an address it reports on your own area.

It reads every file's size, so a large bucket takes a while. The price comes
from cost.storage_persistent_gb_month (see "abc config accounting show").

Examples:
  abc report storage
  abc report storage s3://su-mbhg-hostgen/       # a group's whole bucket
  abc report storage --top=25
  abc report storage --json
`,
		Args: cobra.MaximumNArgs(1),
		RunE: runReportStorage,
	}
	cmd.Flags().Int("top", 10, "how many of the largest folders to list")
	cmd.Flags().Bool("json", false, "emit machine-readable JSON")
	return cmd
}

func runReportStorage(cmd *cobra.Command, args []string) error {
	top, _ := cmd.Flags().GetInt("top")
	if top < 0 {
		return fmt.Errorf("--top must be 0 or more (got %d)", top)
	}
	c, err := cfg.Load()
	if err != nil {
		return err
	}
	abcCtx := c.ActiveCtx()
	var uri string
	if len(args) == 1 {
		uri = "s3://" + strings.TrimPrefix(args[0], "s3://")
	} else if uri, err = data.UserPrefix(abcCtx); err != nil {
		return err
	}
	card, err := rep.LoadRateCard(state.ActiveContextName())
	if err != nil {
		return err
	}
	_, prefix, _ := strings.Cut(strings.TrimPrefix(uri, "s3://"), "/")
	sum := rep.NewStorage(prefix)
	if err := data.WalkObjects(cmd.Context(), abcCtx, uri, sum.Add); err != nil {
		return err
	}
	r := sum.Price(uri, card)
	if boolFlag(cmd, "json") {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	rep.RenderStorageText(cmd.OutOrStdout(), r, top, time.Now())
	return nil
}
