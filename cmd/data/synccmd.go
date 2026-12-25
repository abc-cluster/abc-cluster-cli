package data

// synccmd.go — `abc data sync`
// Wraps s5cmd sync. Named synccmd.go to avoid conflict with Go stdlib sync package.
//
// s5cmd's --delete is not safe as it comes: with a mistyped or empty source it
// removes everything in the destination and exits 0, and with a destination
// that contains the source it removes the source. checkSyncDelete refuses
// those cases before s5cmd starts.

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	minio "github.com/minio/minio-go/v7"
	"github.com/spf13/cobra"

	"github.com/abc-cluster/abc-cluster-cli/internal/config"
)

// syncPreviewLines is how many files the --delete prompt names.
const syncPreviewLines = 20

func newSyncCmd() *cobra.Command {
	var (
		tool        string
		del, dryRun bool
		yes         bool
	)

	cmd := &cobra.Command{
		Use:          "sync <src> <dst>",
		Short:        "Copy what is new or changed from one folder to another, in storage or local",
		SilenceUsage: true,
		Long: `Copy files that are missing in dst or differ from it. One side or both are in
storage (s3://). End a folder with a slash: results/ copies what is in it.

Files that exist only in dst are kept, unless you pass --delete. That removes
them permanently, after showing them and asking. It needs a folder that is not
empty as src, so that a mistyped src cannot empty dst.

Examples:

  # Sync a local directory to storage:
  abc data sync ./results/ s3://su-mbhg-hostgen/user/calm-dassie/results/

  # Sync between two storage prefixes:
  abc data sync s3://su-mbhg-hostgen/user/calm-dassie/ s3://su-mbhg-hostgen/backup/

  # See what would be copied and removed, without doing it:
  abc data sync ./results/ s3://su-mbhg-hostgen/user/calm-dassie/results/ --delete --dry-run

  # Make dst the same as src, removing what is only in dst:
  abc data sync ./results/ s3://su-mbhg-hostgen/user/calm-dassie/results/ --delete`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if tool != "s5cmd" {
				return fmt.Errorf("--tool %s is not supported: sync always uses s5cmd", tool)
			}
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			actx := cfg.ActiveCtx()
			bin, err := findTool("s5cmd")
			if err != nil {
				return err
			}

			src, dst := args[0], args[1]
			if del {
				if err := checkSyncDelete(cmd.Context(), actx, src, dst); err != nil {
					return err
				}
			}
			var syncArgs []string
			if del {
				syncArgs = append(syncArgs, "--delete")
			}
			syncArgs = append(syncArgs, syncSource(src), dst)

			// s5cmd's --dry-run is a global flag: it goes before "sync".
			preview := s5cmdArgs(actx, "sync", syncArgs, "--dry-run")
			if dryRun {
				return execTool(bin, preview, s3Env(actx))
			}
			if del && !yes {
				removed, err := syncRemovals(bin, preview, s3Env(actx))
				if err != nil {
					return err
				}
				if len(removed) > 0 {
					w := cmd.ErrOrStderr()
					fmt.Fprintf(w, "Only in %s, to be removed permanently (%d):\n", dst, len(removed))
					for i, r := range removed {
						if i == syncPreviewLines {
							fmt.Fprintf(w, "  … and %d more (--dry-run lists them all)\n", len(removed)-i)
							break
						}
						fmt.Fprintf(w, "  %s\n", r)
					}
					if !confirmYesNo(w, "Type 'y' to confirm: ") {
						return fmt.Errorf("aborted; nothing was changed")
					}
				}
			}
			return execTool(bin, s5cmdArgs(actx, "sync", syncArgs), s3Env(actx))
		},
	}
	cmd.Flags().BoolVar(&del, "delete", false, "remove files in dst that are not in src (permanent)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be copied and removed without doing it")
	cmd.Flags().BoolVar(&yes, "yes", false, "with --delete: skip the confirmation prompt")
	cmd.Flags().StringVar(&tool, "tool", "s5cmd", "underlying tool")
	_ = cmd.Flags().MarkDeprecated("tool", "sync always uses s5cmd")
	return cmd
}

func isS3(path string) bool { return strings.HasPrefix(path, "s3://") }

// syncSource gives a folder in storage the trailing glob s5cmd asks for.
func syncSource(src string) string {
	if !isS3(src) || !isPrefixTarget(src) {
		return src
	}
	return strings.TrimSuffix(src, "/") + "/*"
}

// checkSyncDelete refuses a --delete that would remove more than the files that
// are only in dst.
func checkSyncDelete(ctx context.Context, actx config.Context, src, dst string) error {
	// "s3://bucket/dir/*" is s5cmd's way to write a folder.
	folder := strings.TrimSuffix(src, "*")
	if isS3(src) {
		if !isPrefixTarget(folder) {
			return fmt.Errorf("--delete needs a folder as the source, ending in a slash: %q is not one", src)
		}
	} else {
		info, err := os.Stat(src)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("--delete needs a folder as the source: %q is a file, and everything else in the destination would be removed", src)
		}
		if !strings.HasSuffix(src, "/") {
			return fmt.Errorf("with --delete, end the source with a slash: %s/\n  Without it the files go into a new folder %q in the destination, and everything else there would be removed",
				src, filepath.Base(src))
		}
	}

	if isS3(src) && isS3(dst) {
		a, b := strings.TrimSuffix(folder, "/")+"/", strings.TrimSuffix(dst, "/")+"/"
		if strings.HasPrefix(a, b) || strings.HasPrefix(b, a) {
			return fmt.Errorf("--delete needs separate folders: %s and %s overlap, so source files could be removed", src, dst)
		}
	}

	var empty bool
	var err error
	if isS3(src) {
		empty, err = storageFolderEmpty(ctx, actx, folder)
	} else {
		empty, err = localFolderEmpty(src)
	}
	if err != nil {
		return err
	}
	if empty {
		return fmt.Errorf("%s has no files, so --delete would remove everything in %s\n  Check the source. To empty a storage folder on purpose, use: abc data remove <s3-uri> --recursive", src, dst)
	}
	return nil
}

func storageFolderEmpty(ctx context.Context, actx config.Context, uri string) (bool, error) {
	cl, err := newMinioClient(actx)
	if err != nil {
		return false, err
	}
	bucket, prefix := parseBucketPath(uri)
	ctx, cancel := context.WithCancel(ctx) // stops the listing at the first file
	defer cancel()
	for o := range cl.ListObjects(ctx, bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
		if o.Err != nil {
			return false, fmt.Errorf("list %s: %w", uri, o.Err)
		}
		if !strings.HasSuffix(o.Key, "/") { // a key ending in a slash only marks a folder
			return false, nil
		}
	}
	return true, nil
}

func localFolderEmpty(dir string) (bool, error) {
	empty := true
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			empty = false
			return filepath.SkipAll
		}
		return nil
	})
	return empty, err
}

// syncRemovals runs the dry run and returns what it would remove.
func syncRemovals(bin string, args, env []string) ([]string, error) {
	c := exec.Command(bin, args...)
	c.Env = env
	c.Stderr = os.Stderr
	out, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("could not work out what --delete would remove; nothing was changed: %w", err)
	}
	var removed []string
	for _, line := range strings.Split(string(out), "\n") {
		if path, ok := strings.CutPrefix(line, "rm "); ok {
			removed = append(removed, path)
		}
	}
	return removed, nil
}
