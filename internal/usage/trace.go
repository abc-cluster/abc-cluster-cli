// Package usage adds up what a pipeline's worker tasks reserved and used, from
// the Nextflow trace files its head job left behind.
package usage

import (
	"bufio"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// StatsPrefix starts the line the head job appends to a trace with the number
// of tasks Nextflow itself says it executed, so a truncated trace is noticed.
const StatsPrefix = "#abc-stats "

// Summary is the usage of one run's worker tasks.
type Summary struct {
	TasksTotal    int // tasks this run executed
	TasksCounted  int // of those, tasks whose cores, memory and run time are all known
	TasksMeasured int // of those, tasks that also report the CPU they used
	TasksCached   int // tasks reused from an earlier run; they cost this run nothing

	CPUHours       float64 // cores reserved x time
	CPUHoursUsed   float64
	MemGBHours     float64 // memory reserved x time
	MemGBHoursPeak float64 // highest memory seen x time, so an upper bound on use

	ReadBytes    int64 // by the task processes; not network traffic
	WrittenBytes int64
}

// Summarize adds up the traces of one run. A head that was restarted leaves one
// trace per attempt, and the later one lists the earlier tasks as CACHED: a
// cached task submitted after the run was is this run's own work, any other
// was paid for by an earlier run.
func Summarize(submitted time.Time, traces ...io.Reader) (Summary, error) {
	var s Summary
	seen := map[string]bool{}
	expected := 0
	for _, r := range traces {
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 0, 64<<10), 4<<20)
		var col map[string]int
		for sc.Scan() {
			line := strings.TrimRight(sc.Text(), "\r")
			if rest, ok := strings.CutPrefix(line, StatsPrefix); ok {
				expected += parseStats(rest)
				continue
			}
			f := strings.Split(line, "\t")
			if col == nil {
				col = map[string]int{}
				for i, name := range f {
					col[strings.TrimSpace(name)] = i
				}
				continue
			}
			if strings.TrimSpace(line) == "" {
				continue
			}
			get := func(name string) string {
				if i, ok := col[name]; ok && i < len(f) {
					if v := strings.TrimSpace(f[i]); v != "-" {
						return v
					}
				}
				return ""
			}
			s.add(submitted, seen, get)
		}
		if err := sc.Err(); err != nil {
			return Summary{}, err
		}
	}
	if expected > s.TasksTotal {
		s.TasksTotal = expected
	}
	return s, nil
}

func (s *Summary) add(submitted time.Time, seen map[string]bool, get func(string) string) {
	key := get("hash") + "|" + get("submit")
	if key == "|" {
		key = get("task_id") + "|" + get("name")
	}
	if seen[key] {
		return
	}
	seen[key] = true

	if get("status") == "CACHED" {
		at, ok := parseTime(get("submit"))
		if !ok || at.Before(submitted) {
			s.TasksCached++
			return
		}
	}
	s.TasksTotal++

	hours, hasTime := reservedHours(get)
	cpus, errCPU := strconv.ParseFloat(get("cpus"), 64)
	mem, hasMem := parseBytes(get("memory"))
	if hasTime && errCPU == nil {
		s.CPUHours += cpus * hours
	}
	if hasTime && hasMem {
		s.MemGBHours += mem / (1 << 30) * hours
	}
	if hasTime && errCPU == nil && hasMem {
		s.TasksCounted++
	}

	if pct, err := strconv.ParseFloat(strings.TrimSuffix(get("%cpu"), "%"), 64); err == nil {
		if ran, ok := parseDuration(get("realtime")); ok {
			s.CPUHoursUsed += pct / 100 * ran.Hours()
			s.TasksMeasured++
		}
	}
	if peak, ok := parseBytes(get("peak_rss")); ok && hasTime {
		s.MemGBHoursPeak += peak / (1 << 30) * hours
	}
	if b, ok := parseBytes(get("rchar")); ok {
		s.ReadBytes += int64(b)
	}
	if b, ok := parseBytes(get("wchar")); ok {
		s.WrittenBytes += int64(b)
	}
}

// reservedHours is how long the task held its reservation: start to complete,
// or the script's own run time when the trace lacks either.
func reservedHours(get func(string) string) (float64, bool) {
	start, ok1 := parseTime(get("start"))
	end, ok2 := parseTime(get("complete"))
	if ok1 && ok2 && !end.Before(start) {
		return end.Sub(start).Hours(), true
	}
	d, ok := parseDuration(get("realtime"))
	return d.Hours(), ok
}

func parseStats(s string) int {
	n := 0
	for _, kv := range strings.Fields(s) {
		if _, v, ok := strings.Cut(kv, "="); ok {
			i, _ := strconv.Atoi(v)
			n += i
		}
	}
	return n
}

// parseTime reads a trace timestamp: UTC text, or epoch milliseconds when the
// pipeline sets trace.raw.
func parseTime(s string) (time.Time, bool) {
	if ms, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.UnixMilli(ms).UTC(), true
	}
	t, err := time.Parse("2006-01-02 15:04:05", s) // also accepts fractions
	return t, err == nil
}

var durationPart = regexp.MustCompile(`([\d.]+)\s*(ms|s|m|h|d)`)

func parseDuration(s string) (time.Duration, bool) {
	if ms, err := strconv.ParseFloat(s, 64); err == nil {
		return time.Duration(ms * float64(time.Millisecond)), true
	}
	units := map[string]time.Duration{"ms": time.Millisecond, "s": time.Second,
		"m": time.Minute, "h": time.Hour, "d": 24 * time.Hour}
	parts := durationPart.FindAllStringSubmatch(s, -1)
	var d time.Duration
	for _, p := range parts {
		v, err := strconv.ParseFloat(p[1], 64)
		if err != nil {
			return 0, false
		}
		d += time.Duration(v * float64(units[p[2]]))
	}
	return d, len(parts) > 0
}

// parseBytes reads "3.3 MB" (Nextflow units are powers of 1024) or raw bytes.
func parseBytes(s string) (float64, bool) {
	num, unit, _ := strings.Cut(s, " ")
	v, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0, false
	}
	if unit == "" {
		return v, true
	}
	i := strings.Index("BKMGTPE", unit[:1])
	if i < 0 {
		return 0, false
	}
	return v * float64(uint64(1)<<(10*i)), true
}
