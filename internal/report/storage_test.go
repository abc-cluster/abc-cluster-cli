package report

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	acct "github.com/abc-cluster/abc-cluster-cli/internal/accounting"
)

func TestStorageReport(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	s := NewStorage("")
	s.Add("user/ann/workdir/ann-1/ab/cdef/x.bam", 6e9, day(1))
	s.Add("user/ann/workdir/ann-2/ab/cdef/x.bam", 1e9, day(2))
	s.Add("user/ann/results/ann-1/x.vcf", 2e9, day(3))
	s.Add("user/ben/notes.txt", 5e8, day(4))
	s.Add("reference/hg38/genome.fa", 4e8, day(5))
	s.Add("README", 1e8, day(6))

	card := acct.ZADefaults()
	r := s.Price("s3://lab/", card)
	if r.Total.Bytes != 10e9 || r.Total.Files != 6 || !r.Total.Newest.Equal(day(6)) {
		t.Errorf("total = %+v", r.Total)
	}
	if math.Abs(r.Total.PerMonth-1.0) > 1e-9 { // 10 GB at R0.10
		t.Errorf("per month = %v, want 1.00", r.Total.PerMonth)
	}
	// Each table must account for every byte, or a cost goes missing.
	for name, rows := range map[string][]StorageGroup{"kinds": r.Kinds, "users": r.Users, "folders": r.Folders} {
		var sum int64
		for _, g := range rows {
			sum += g.Bytes
		}
		if sum != r.Total.Bytes {
			t.Errorf("%s add up to %d, want %d", name, sum, r.Total.Bytes)
		}
	}
	if r.Kinds[0].Name != "workdir" || r.Kinds[0].Bytes != 7e9 {
		t.Errorf("largest kind = %+v", r.Kinds[0])
	}
	if r.Folders[0].Name != "user/ann/workdir/ann-1" {
		t.Errorf("largest folder = %+v", r.Folders[0])
	}

	// A link nobody priced is not a free one.
	if r.DownloadCost != nil {
		t.Errorf("download cost = %v without a link rate", *r.DownloadCost)
	}
	var out bytes.Buffer
	RenderStorageText(&out, r, 2, day(25))
	for _, want := range []string{"price per GB not set", "for a year: R 12.00", "Work dirs hold 7.00 GB", "10.00 GB"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "reference/") || strings.Count(out.String(), "user/ann/") != 2 {
		t.Errorf("--top=2 not respected\n%s", out.String())
	}

	for _, c := range []struct {
		link, cloud string
		want        float64
	}{{"0", "", 0}, {"0.85", "", 8.5}, {"0.85", "2.15", 30}} {
		over := map[string]string{acct.KeyCostNetworkLinkGb: c.link}
		if c.cloud != "" {
			over[acct.KeyCostNetworkCloudOutGb] = c.cloud
		}
		card, err := acct.Resolve(acct.ZADefaults(), acct.LayeredOverrides{Accounting: over}, acct.FlagOverrides{})
		if err != nil {
			t.Fatal(err)
		}
		got := s.Price("s3://lab/", card).DownloadCost
		if got == nil || math.Abs(*got-c.want) > 1e-9 {
			t.Errorf("link %s, cloud %q: download cost = %v, want %v", c.link, c.cloud, got, c.want)
		}
	}

	out.Reset()
	RenderStorageText(&out, NewStorage("").Price("s3://lab/", card), 10, day(25))
	if !strings.Contains(out.String(), "no files here") {
		t.Errorf("empty address:\n%s", out.String())
	}
}

// Below a folder that is not in the standard layout, the next level is shown.
func TestStorageReport_OtherFolder(t *testing.T) {
	s := NewStorage("projects/tb/")
	now := time.Now()
	s.Add("projects/tb/raw/a/1.fq", 3e6, now)
	s.Add("projects/tb/ref/genome.fa", 1e6, now)
	s.Add("projects/tb/README", 10, now)
	r := s.Price("s3://lab/projects/tb/", acct.ZADefaults())
	if len(r.Kinds) != 3 || r.Kinds[0].Name != "raw" || r.Kinds[1].Name != "ref" || r.Kinds[2].Name != "(top level)" {
		t.Errorf("kinds = %+v", r.Kinds)
	}
	var out bytes.Buffer
	RenderStorageText(&out, r, 10, now)
	if strings.Contains(out.String(), "LARGEST FOLDERS") || !strings.Contains(out.String(), "<0.01") {
		t.Errorf("want one table, and small costs not shown as nothing:\n%s", out.String())
	}
}
