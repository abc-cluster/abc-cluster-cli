package data

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// syncBed runs `abc data sync` with a stand-in for s5cmd that records its
// arguments, and a store that holds files only under s3://lab/in/.
type syncBed struct {
	dir, log string
}

func newSyncBed(t *testing.T) syncBed {
	t.Helper()
	store := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := ""
		switch r.URL.Query().Get("prefix") {
		case "in/", "":
			key = "<Contents><Key>in/a.txt</Key><Size>1</Size></Contents>"
		case "marker/":
			key = "<Contents><Key>marker/</Key><Size>0</Size></Contents>"
		}
		fmt.Fprintf(w, `<?xml version="1.0"?><ListBucketResult><Name>lab</Name>%s<IsTruncated>false</IsTruncated></ListBucketResult>`, key)
	}))
	t.Cleanup(store.Close)

	dir := t.TempDir()
	b := syncBed{dir: dir, log: filepath.Join(dir, "calls")}
	for _, d := range []string{"src", "empty"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, text string, mode os.FileMode) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("src/a.txt", "a", 0o600)
	t.Setenv("ABC_BIN_S5CMD", write("s5cmd", `#!/bin/sh
shift 2 # --endpoint-url <address>
echo "$*" >> "$SYNC_LOG"
[ "$1" = "--dry-run" ] && printf '%s' "$SYNC_PREVIEW"
exit 0
`, 0o755))
	t.Setenv("SYNC_LOG", b.log)
	t.Setenv("SYNC_PREVIEW", "cp src/a.txt s3://lab/out/a.txt\nrm s3://lab/out/old.txt\n")
	t.Setenv("ABC_CLI_CONTEXT", "")
	t.Setenv("ABC_CLI_CONFIG_FILE", write("config.yaml", fmt.Sprintf(`version: "1"
active_context: lab
contexts:
  lab:
    admin:
      services:
        minio:
          endpoint: %s
          access_key: test
          secret_key: testtest
`, store.URL), 0o600))
	return b
}

// run answers the prompt with the given text and returns the s5cmd calls.
func (b syncBed) run(t *testing.T, answer string, args ...string) (calls []string, prompt string, err error) {
	t.Helper()
	os.Remove(b.log)
	in := filepath.Join(b.dir, "answer")
	if err := os.WriteFile(in, []byte(answer), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(in)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	stdin := os.Stdin
	os.Stdin = f
	defer func() { os.Stdin = stdin }()

	cmd := newSyncCmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err = cmd.ExecuteContext(t.Context())
	if raw, readErr := os.ReadFile(b.log); readErr == nil {
		calls = strings.Split(strings.TrimSpace(string(raw)), "\n")
	}
	return calls, out.String(), err
}

func TestSyncArguments(t *testing.T) {
	b := newSyncBed(t)
	src := b.dir + "/src/"
	for _, tc := range []struct {
		name, answer string
		args, want   []string
	}{
		{"plain", "", []string{src, "s3://lab/out/"}, []string{"sync " + src + " s3://lab/out/"}},
		{"storage folder", "", []string{"s3://lab/in/", "s3://lab/out/"}, []string{"sync s3://lab/in/* s3://lab/out/"}},
		{"storage object", "", []string{"s3://lab/in/a.txt", "s3://lab/out/"}, []string{"sync s3://lab/in/a.txt s3://lab/out/"}},
		{"dry run", "", []string{src, "s3://lab/out/", "--delete", "--dry-run"}, []string{"--dry-run sync --delete " + src + " s3://lab/out/"}},
		{"delete, yes", "y\n", []string{src, "s3://lab/out/", "--delete"},
			[]string{"--dry-run sync --delete " + src + " s3://lab/out/", "sync --delete " + src + " s3://lab/out/"}},
		{"delete, --yes", "", []string{"s3://lab/in/*", "s3://lab/out/", "--delete", "--yes"}, []string{"sync --delete s3://lab/in/* s3://lab/out/"}},
		{"delete a sibling's look-alike", "", []string{"s3://lab/in/", "s3://lab/in-copy/", "--delete", "--yes"}, []string{"sync --delete s3://lab/in/* s3://lab/in-copy/"}},
	} {
		calls, _, err := b.run(t, tc.answer, tc.args...)
		if err != nil || strings.Join(calls, "\n") != strings.Join(tc.want, "\n") {
			t.Errorf("%s: calls %q, %v; want %q", tc.name, calls, err, tc.want)
		}
	}
}

func TestSyncDeleteAsksFirst(t *testing.T) {
	b := newSyncBed(t)
	for _, answer := range []string{"n\n", ""} {
		calls, prompt, err := b.run(t, answer, b.dir+"/src/", "s3://lab/out/", "--delete")
		if err == nil || len(calls) != 1 || !strings.HasPrefix(calls[0], "--dry-run ") {
			t.Errorf("answer %q: calls %q, %v; want only the dry run", answer, calls, err)
		}
		if !strings.Contains(prompt, "s3://lab/out/old.txt") || strings.Contains(prompt, "a.txt\n") {
			t.Errorf("the prompt must list what is removed and nothing else:\n%s", prompt)
		}
	}

	// Nothing to remove, nothing to ask.
	t.Setenv("SYNC_PREVIEW", "cp src/a.txt s3://lab/out/a.txt\n")
	if calls, _, err := b.run(t, "", b.dir+"/src/", "s3://lab/out/", "--delete"); err != nil || len(calls) != 2 {
		t.Errorf("nothing to remove: calls %q, %v", calls, err)
	}
}

// In each of these s5cmd would remove files that --delete should not touch.
func TestSyncDeleteRefusesUnsafe(t *testing.T) {
	b := newSyncBed(t)
	for _, tc := range []struct{ name, src, dst, want string }{
		{"mistyped storage folder", "s3://lab/typo/", "s3://lab/out/", "has no files"},
		{"only a folder marker", "s3://lab/marker/", "s3://lab/out/", "has no files"},
		{"empty local folder", b.dir + "/empty/", "s3://lab/out/", "has no files"},
		{"missing local folder", b.dir + "/nosuch/", "s3://lab/out/", "no such file"},
		{"local folder without a slash", b.dir + "/src", "s3://lab/out/", "end the source with a slash"},
		{"one local file", b.dir + "/src/a.txt", "s3://lab/out/", "is a file"},
		{"one stored file", "s3://lab/in/a.txt", "s3://lab/out/", "needs a folder"},
		{"a pattern", "s3://lab/in/*.gz", "s3://lab/out/", "needs a folder"},
		{"destination holds the source", "s3://lab/in/", "s3://lab/", "overlap"},
		{"destination holds the source, bare bucket", "s3://lab/in/", "s3://lab", "overlap"},
		{"source holds the destination", "s3://lab/in/", "s3://lab/in/sub/", "overlap"},
		{"same folder", "s3://lab/in/", "s3://lab/in/", "overlap"},
	} {
		calls, _, err := b.run(t, "y\n", tc.src, tc.dst, "--delete", "--yes")
		if err == nil || !strings.Contains(err.Error(), tc.want) || len(calls) != 0 {
			t.Errorf("%s: calls %q, error %v; want no call and %q", tc.name, calls, err, tc.want)
		}
	}
}

func TestSyncToolIsAlwaysS5cmd(t *testing.T) {
	b := newSyncBed(t)
	if calls, _, err := b.run(t, "", b.dir+"/src/", "s3://lab/out/", "--tool", "rclone"); err == nil || len(calls) != 0 {
		t.Errorf("rclone: calls %q, %v; want an error", calls, err)
	}
	if calls, _, err := b.run(t, "", b.dir+"/src/", "s3://lab/out/", "--tool", "s5cmd"); err != nil || len(calls) != 1 {
		t.Errorf("s5cmd: calls %q, %v", calls, err)
	}
}
