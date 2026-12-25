package pipeline

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Two runs in the same second used to share a tag, and so a Nomad job ID:
// registering the second replaced the first.
func TestNewRunTag(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfg, []byte("version: 1.0\nactive_context: c\ncontexts:\n  c:\n    admin:\n      whoami: abhinav\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABC_CLI_CONFIG_FILE", cfg)

	a, b := newRunTag(), newRunTag()
	if a == b {
		t.Fatalf("two tags in a row are both %q", a)
	}
	// Everything that takes a tag apart must give the whole tag back, or
	// `pipeline stop` on one run could reach another from the same second.
	for _, tag := range []string{a, "abhinav-1788628378"} { // new and old form
		if !regexp.MustCompile(`^abhinav-(\d{10}|\d{16})$`).MatchString(tag) {
			t.Errorf("tag %q is not <whoami>-<digits>", tag)
		}
		head, worker := headJobName(tag, "nextflow-io-hello"), tag+"-eecd7d55-SAY_HELLO"
		if runTagOf(head) != tag || runTagOf(worker) != tag || normalizeRunArg(head) != tag {
			t.Errorf("%q is not recovered from its job IDs", tag)
		}
		if proc, hash, ok := parseChildJob(worker, tag); !ok || proc != "SAY_HELLO" || hash != "eecd7d55" {
			t.Errorf("worker of %q parsed as %q, %q, %v", tag, proc, hash, ok)
		}
		workDir := derivedWorkDir("bucket", "user", "abhinav", tag)
		if workDirRunTag(workDir) != tag || deriveCloudCachePath(workDir) == "" {
			t.Errorf("%q cannot be resumed from %s", tag, workDir)
		}
		// Nextflow's own rule for -name, including a resume's _<n>.
		if !regexp.MustCompile(`^[a-z](?:[a-z\d]|[-_][a-z\d]){0,79}$`).MatchString(tag + "_12") {
			t.Errorf("%q is not a valid Nextflow run name", tag+"_12")
		}
	}
}
