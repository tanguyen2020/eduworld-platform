package report

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// Hist is one Prometheus histogram of a server summed over its label sets: cumulative count per upper bound.
type Hist struct {
	Bounds []float64 // sorted, +Inf last when present
	Counts []float64 // cumulative, same order
	Count  float64
}

// ParseHistograms reads the histograms named in names from a Prometheus text exposition (the /metrics page of
// core-api or worker); other metrics are ignored.
func ParseHistograms(r io.Reader, names []string) (map[string]Hist, error) {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	acc := map[string]map[float64]float64{}
	count := map[string]float64{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || line[0] == '#' {
			continue
		}
		name, labels, value, ok := splitSample(line)
		if !ok {
			continue
		}
		switch {
		case strings.HasSuffix(name, "_bucket") && want[strings.TrimSuffix(name, "_bucket")]:
			le, ok := label(labels, "le")
			if !ok {
				continue
			}
			b, err := strconv.ParseFloat(le, 64)
			if err != nil {
				continue
			}
			base := strings.TrimSuffix(name, "_bucket")
			if acc[base] == nil {
				acc[base] = map[float64]float64{}
			}
			acc[base][b] += value
		case strings.HasSuffix(name, "_count") && want[strings.TrimSuffix(name, "_count")]:
			count[strings.TrimSuffix(name, "_count")] += value
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	out := map[string]Hist{}
	for n, m := range acc {
		h := Hist{Count: count[n]}
		for b := range m {
			h.Bounds = append(h.Bounds, b)
		}
		sort.Float64s(h.Bounds)
		for _, b := range h.Bounds {
			h.Counts = append(h.Counts, m[b])
		}
		out[n] = h
	}
	return out, nil
}

func splitSample(line string) (name, labels string, value float64, ok bool) {
	i := strings.IndexAny(line, "{ ")
	if i < 0 {
		return "", "", 0, false
	}
	name, rest := line[:i], line[i:]
	if rest[0] == '{' {
		j := strings.LastIndexByte(rest, '}')
		if j < 0 {
			return "", "", 0, false
		}
		labels, rest = rest[1:j], rest[j+1:]
	}
	f := strings.Fields(rest)
	if len(f) == 0 {
		return "", "", 0, false
	}
	v, err := strconv.ParseFloat(f[0], 64)
	return name, labels, v, err == nil
}

func label(labels, key string) (string, bool) {
	for _, p := range strings.Split(labels, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(p), "=")
		if ok && k == key {
			return strings.Trim(v, `"`), true
		}
	}
	return "", false
}

// Sub returns h − before (the observations made between two scrapes); bounds missing before count as 0.
func (h Hist) Sub(before Hist) Hist {
	prev := map[float64]float64{}
	for i, b := range before.Bounds {
		prev[b] = before.Counts[i]
	}
	out := Hist{Bounds: append([]float64(nil), h.Bounds...), Count: h.Count - before.Count}
	for i, b := range h.Bounds {
		out.Counts = append(out.Counts, h.Counts[i]-prev[b])
	}
	return out
}

// Quantile estimates quantile q in seconds by linear interpolation inside the bucket (histogram_quantile); a rank in
// the +Inf bucket returns the last finite bound. 0 when the histogram is empty.
func (h Hist) Quantile(q float64) float64 {
	if len(h.Counts) == 0 {
		return 0
	}
	total := h.Counts[len(h.Counts)-1]
	if total <= 0 {
		return 0
	}
	rank := q * total
	lower, prev := 0.0, 0.0
	for i, b := range h.Bounds {
		if h.Counts[i] >= rank {
			if math.IsInf(b, 1) {
				return lower
			}
			if h.Counts[i] == prev {
				return b
			}
			return lower + (b-lower)*(rank-prev)/(h.Counts[i]-prev)
		}
		if !math.IsInf(b, 1) {
			lower = b
		}
		prev = h.Counts[i]
	}
	return lower
}

// ServerQuantiles are the p50/p95/p99 (ms) of the observations made between two scrapes, per histogram.
func ServerQuantiles(before, after map[string]Hist) map[string]Quantiles {
	out := map[string]Quantiles{}
	for name, a := range after {
		d := a.Sub(before[name])
		ms := func(q float64) float64 { return math.Round(d.Quantile(q)*1e6) / 1e3 }
		n := d.Count
		if len(d.Counts) > 0 {
			n = d.Counts[len(d.Counts)-1] // the +Inf bucket counts every observation
		}
		out[name] = Quantiles{Count: int(n), P50: ms(.50), P95: ms(.95), P99: ms(.99)}
	}
	return out
}

// ScrapeHistograms fetches url (a /metrics page) and parses the named histograms.
func ScrapeHistograms(ctx context.Context, hc *http.Client, url string, names []string) (map[string]Hist, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("report: scrape %s: status %d", url, res.StatusCode)
	}
	return ParseHistograms(io.LimitReader(res.Body, 64<<20), names)
}

// Merge adds the histograms of b into a (several servers exposing the same histogram).
func Merge(a, b map[string]Hist) map[string]Hist {
	out := map[string]Hist{}
	for _, src := range []map[string]Hist{a, b} {
		for n, h := range src {
			cur, ok := out[n]
			if !ok {
				out[n] = Hist{Bounds: append([]float64(nil), h.Bounds...), Counts: append([]float64(nil), h.Counts...), Count: h.Count}
				continue
			}
			sum := map[float64]float64{}
			for i, x := range cur.Bounds {
				sum[x] += cur.Counts[i]
			}
			for i, x := range h.Bounds {
				sum[x] += h.Counts[i]
			}
			m := Hist{Count: cur.Count + h.Count}
			for x := range sum {
				m.Bounds = append(m.Bounds, x)
			}
			sort.Float64s(m.Bounds)
			for _, x := range m.Bounds {
				m.Counts = append(m.Counts, sum[x])
			}
			out[n] = m
		}
	}
	return out
}
