// storage.go — what stored files cost, for `abc report storage`.

package report

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	acct "github.com/abc-cluster/abc-cluster-cli/internal/accounting"
)

// bytesPerGB is decimal, as storage and traffic are billed.
const bytesPerGB = 1e9

// StorageGroup is one row: a kind of file, a user, or a folder.
type StorageGroup struct {
	Name     string    `json:"name"`
	Bytes    int64     `json:"bytes"`
	Files    int64     `json:"files"`
	Newest   time.Time `json:"newest"`
	PerMonth float64   `json:"cost_per_month"`
}

// Storage adds up the objects under one address.
type Storage struct {
	Total   StorageGroup
	prefix  string
	kinds   map[string]*StorageGroup
	owners  map[string]*StorageGroup
	folders map[string]*StorageGroup
}

// NewStorage returns an empty sum for the objects under prefix, which is
// relative to the bucket and may be empty.
func NewStorage(prefix string) *Storage {
	return &Storage{prefix: prefix, kinds: map[string]*StorageGroup{}, owners: map[string]*StorageGroup{}, folders: map[string]*StorageGroup{}}
}

// Add counts one object. Runs live in <scope>/<user>/<kind>/<run>/, where kind is
// workdir, results or cache; anything else is filed under the first folder below
// the prefix.
func (s *Storage) Add(key string, size int64, modified time.Time) {
	parts := strings.Split(key, "/")
	dirs := parts[:len(parts)-1]
	below := strings.Split(strings.TrimPrefix(key, s.prefix), "/")
	kind, owner, folder := "(top level)", "(shared)", "(top level)"
	switch {
	case len(dirs) >= 3 && (dirs[0] == "user" || dirs[0] == "group"):
		kind, owner, folder = dirs[2], dirs[1], strings.Join(dirs[:min(len(dirs), 4)], "/")
	case len(dirs) == 2 && (dirs[0] == "user" || dirs[0] == "group"):
		kind, owner, folder = "(other)", dirs[1], strings.Join(dirs, "/")
	case len(below) > 1:
		kind, folder = below[0], below[0]
	}
	for _, g := range []*StorageGroup{&s.Total, group(s.kinds, kind), group(s.owners, owner), group(s.folders, folder)} {
		g.Bytes += size
		g.Files++
		if modified.After(g.Newest) {
			g.Newest = modified
		}
	}
}

func group(m map[string]*StorageGroup, name string) *StorageGroup {
	if m[name] == nil {
		m[name] = &StorageGroup{Name: name}
	}
	return m[name]
}

// StorageReport is the priced result.
type StorageReport struct {
	Address      string         `json:"address"`
	Currency     string         `json:"currency"`
	PerGBMonth   float64        `json:"rate_per_gb_month"`
	RateSource   string         `json:"rate_source"`
	Total        StorageGroup   `json:"total"`
	Kinds        []StorageGroup `json:"kinds"`
	Users        []StorageGroup `json:"users"`
	Folders      []StorageGroup `json:"folders"`               // largest first
	DownloadCost *float64       `json:"cost_to_download_once"` // null when the link has no rate
}

// Price applies the rate card.
func (s *Storage) Price(address string, card acct.RateCard) StorageReport {
	rate := card.Cost.StoragePersistentGbMonth
	price := func(m map[string]*StorageGroup) []StorageGroup {
		out := make([]StorageGroup, 0, len(m))
		for _, g := range m {
			g.PerMonth = float64(g.Bytes) / bytesPerGB * rate.Value
			out = append(out, *g)
		}
		slices.SortFunc(out, func(a, b StorageGroup) int {
			return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.Name, b.Name))
		})
		return out
	}
	s.Total.Name = "total"
	s.Total.PerMonth = float64(s.Total.Bytes) / bytesPerGB * rate.Value
	r := StorageReport{
		Address: address, Currency: card.Currency.Value,
		PerGBMonth: rate.Value, RateSource: string(rate.Source),
		Total: s.Total, Kinds: price(s.kinds), Users: price(s.owners), Folders: price(s.folders),
	}
	if perGB, ok := card.Cost.DownloadPerGb(); ok {
		cost := float64(s.Total.Bytes) / bytesPerGB * perGB
		r.DownloadCost = &cost
	}
	return r
}

// RenderStorageText writes the report for a person. top limits the folder list.
func RenderStorageText(w io.Writer, r StorageReport, top int, now time.Time) {
	sym := currencySymbol(r.Currency)
	fmt.Fprintf(w, "Storage · %s · %s\n%s\n", r.Address, now.UTC().Format("2006-01-02"), strings.Repeat("─", 76))
	if r.Total.Files == 0 {
		fmt.Fprintln(w, "(no files here)")
		return
	}
	table := func(title string, rows []StorageGroup, width int) {
		fmt.Fprintf(w, "%-*s  %10s  %9s  %12s  %s\n", width, title, "SIZE", "FILES", sym+"/MONTH", "LAST CHANGE")
		for _, g := range rows {
			fmt.Fprintf(w, "%-*s  %10s  %9d  %12s  %s\n", width, g.Name, FormatGB(g.Bytes), g.Files, FormatAmount(g.PerMonth), g.Newest.UTC().Format("2006-01-02"))
		}
		fmt.Fprintln(w)
	}
	folders := r.Folders[:min(top, len(r.Folders))]
	if slices.Equal(r.Folders, r.Kinds) {
		folders = nil // nothing in the standard layout, so both say the same
	}
	width := len("LARGEST FOLDERS")
	for _, rows := range [][]StorageGroup{r.Kinds, r.Users, folders} {
		for _, g := range rows {
			width = max(width, len(g.Name))
		}
	}
	table("WHAT", append(slices.Clone(r.Kinds), r.Total), width)
	if len(r.Users) > 1 {
		table("USER", r.Users, width)
	}
	if len(folders) > 0 {
		table("LARGEST FOLDERS", folders, width)
	}

	fmt.Fprintf(w, "Keeping all of this for a year: %s %s, at %s %g per GB a month (%s rate).\n",
		sym, FormatAmount(r.Total.PerMonth*12), sym, r.PerGBMonth, r.RateSource)
	if r.DownloadCost != nil {
		fmt.Fprintf(w, "Downloading all of it once: %s %s.\n", sym, FormatAmount(*r.DownloadCost))
	} else {
		fmt.Fprintln(w, "Downloading it: price per GB not set. Set it, to 0 if you pay a flat fee:")
		fmt.Fprintln(w, "  abc config accounting set cost.network_link_gb=<rate>")
	}
	for _, g := range r.Kinds {
		if g.Name == "workdir" {
			fmt.Fprintf(w, "Work dirs hold %s. They are needed to resume a run or read its task logs.\n", FormatGB(g.Bytes))
		}
	}
	fmt.Fprintln(w, "Older versions of files and unfinished uploads are not counted.")
}

// FormatAmount renders money or a quantity with two decimals, without letting a
// small amount look like none.
func FormatAmount(v float64) string {
	if v > 0 && v < 0.01 {
		return "<0.01"
	}
	return fmt.Sprintf("%.2f", v)
}

// FormatGB renders a size in decimal units.
func FormatGB(b int64) string {
	for _, u := range []struct {
		size float64
		name string
	}{{1e12, "TB"}, {1e9, "GB"}, {1e6, "MB"}, {1e3, "KB"}} {
		if float64(b) >= u.size {
			return fmt.Sprintf("%.2f %s", float64(b)/u.size, u.name)
		}
	}
	return fmt.Sprintf("%d B", b)
}
