package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

// Relative times of the console seed (seed/console, F111): a string "now", "now+14d", "now-10m" or "now+2h" in a seed
// payload is the run time plus that offset (RFC 3339, UTC), so the DEV festival is live whenever the seed runs — the
// clocks of the stack are never changed.
var relativeTime = regexp.MustCompile(`^now(?:([+-])([0-9]{1,4})([mhd]))?$`)

// liveMinLeft is how long the current window of a relative-time item must still run for a seed run to leave it as it is;
// shorter (or ended) → a new version with a fresh window.
const liveMinLeft = 48 * time.Hour

// liveRefreshNote is the change note of the versions refreshLive creates: a resumed run finds its own open version by it
// and never takes over a version somebody else is editing.
const liveRefreshNote = "DEV seed: new live window (schedule relative to the seed run)"

// relativeAt is the time of a relative-time string at now (ok = s is one).
func relativeAt(s string, now time.Time) (time.Time, bool) {
	m := relativeTime.FindStringSubmatch(s)
	if m == nil {
		return time.Time{}, false
	}
	at := now.UTC().Truncate(time.Second)
	if m[1] == "" {
		return at, true
	}
	n, _ := strconv.Atoi(m[2])
	unit := map[string]time.Duration{"m": time.Minute, "h": time.Hour, "d": 24 * time.Hour}[m[3]]
	d := time.Duration(n) * unit
	if m[1] == "-" {
		d = -d
	}
	return at.Add(d), true
}

// hasRelativeTime reports a payload holding a relative-time string.
func hasRelativeTime(v any) bool {
	switch x := v.(type) {
	case map[string]any:
		for _, e := range x {
			if hasRelativeTime(e) {
				return true
			}
		}
	case []any:
		for _, e := range x {
			if hasRelativeTime(e) {
				return true
			}
		}
	case string:
		return relativeTime.MatchString(x)
	}
	return false
}

// resolveTimes returns v with every relative-time string replaced by its RFC 3339 time at now.
func resolveTimes(v any, now time.Time) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = resolveTimes(e, now)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = resolveTimes(e, now)
		}
		return out
	case string:
		if at, ok := relativeAt(x, now); ok {
			return at.Format(time.RFC3339)
		}
	}
	return v
}

// scheduleEnd is schedule.end_at of a payload (zero when absent or malformed).
func scheduleEnd(payload any) time.Time {
	p, _ := payload.(map[string]any)
	s, _ := p["schedule"].(map[string]any)
	end, _ := s["end_at"].(string)
	at, err := time.Parse(time.RFC3339, end)
	if err != nil {
		return time.Time{}
	}
	return at
}

// needsNewWindow decides whether refreshLive creates a version: the current published window ends within liveMinLeft
// of now (or has ended).
func needsNewWindow(current any, now time.Time) bool {
	end := scheduleEnd(current)
	return end.IsZero() || end.Before(now.Add(liveMinLeft))
}

// refreshLive keeps a relative-time item (the DEV live festival) live: when its current published version ends within
// liveMinLeft, it creates a version from it (or resumes the one an earlier run left open, found by liveRefreshNote), puts
// the payload of this run (fresh window) in the draft and takes it through review to published. A live run takes the
// new version at its effective time (F077-AC-11, never shortened); an ended run gets a new run. Returns 1 when it
// published a version.
func refreshLive(ctx context.Context, hc *http.Client, base string, r roles, it seedItem, now time.Time) (int, error) {
	id, _ := it.payload[it.idField].(string)
	item := "/game-admin/" + it.configType + "/" + url.PathEscape(id)
	hist, err := listAll(ctx, hc, base, r.author, item+"/versions")
	if err != nil {
		return 0, err
	}
	current, latest, open := 0, 0, 0
	for _, h := range hist {
		no, _ := h["version"].(float64)
		switch h["status"] {
		case "published":
			if h["is_current"] == true {
				current = int(no)
			}
			latest = max(latest, int(no))
		case "draft", "in_review", "approved":
			if h["change_note"] != liveRefreshNote {
				return 0, fmt.Errorf("%s %s: open version %d is somebody's work (%v): finish or archive it in the console first",
					it.configType, id, int(no), h["status"])
			}
			open = int(no)
		}
	}
	if current == 0 {
		current = latest // no is_current flag in the history: the newest published version
	}
	if current == 0 {
		return 0, fmt.Errorf("%s %s: no published version", it.configType, id)
	}
	var cur map[string]any
	if _, err := do(ctx, hc, base, r.author, http.MethodGet, fmt.Sprintf("%s/versions/%d", item, current), nil, nil, &cur); err != nil {
		return 0, err
	}
	if open == 0 && !needsNewWindow(cur["payload"], now) {
		return 0, nil
	}
	var v map[string]any
	etag := ""
	if open > 0 {
		if etag, err = do(ctx, hc, base, r.author, http.MethodGet, fmt.Sprintf("%s/versions/%d", item, open), nil, nil, &v); err != nil {
			return 0, err
		}
	} else if etag, err = do(ctx, hc, base, r.author, http.MethodPost, item+"/versions", nil,
		map[string]any{"based_on_version": current, "change_note": liveRefreshNote}, &v); err != nil {
		return 0, err
	}
	no, _ := v["version"].(float64)
	path := fmt.Sprintf("%s/versions/%d", item, int(no))
	if v["status"] == "draft" {
		if etag, err = do(ctx, hc, base, r.author, http.MethodPatch, path, map[string]string{"If-Match": etag,
			"Content-Type": "application/merge-patch+json"}, map[string]any{"payload": it.payload}, &v); err != nil {
			return 0, err
		}
	}
	n, err := advance(ctx, hc, base, r, path, etag, v, liveRefreshNote)
	if err == nil && n > 0 {
		slog.InfoContext(ctx, "live window refreshed", "config_type", it.configType, "config_id", id, "version", int(no),
			"end_at", scheduleEnd(it.payload).Format(time.RFC3339))
	}
	return n, err
}
