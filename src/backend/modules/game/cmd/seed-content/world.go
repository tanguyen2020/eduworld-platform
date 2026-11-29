package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/natsx"
)

// republishNote is the change note of the versions -republish-world creates; a resumed run finds its own open version
// by it and never takes over a version somebody else is editing.
const republishNote = "DEV republish: content.published left the event stream before module competition projected the area"

// projectedArea is one entry of `devtool world-areas` of module competition (ref.world_areas).
type projectedArea struct {
	AreaID        string `json:"area_id"`
	Status        string `json:"status"`
	SourceVersion int64  `json:"source_version"` // released_at of the projected release, microseconds
}

// worldArea is the current published version of a world area in the Game Operations Console.
type worldArea struct {
	configID    string
	areaID      string
	version     int
	publishedAt time.Time
	payload     any
}

// classifyArea decides what -republish-world does with an area: "projected" (competition holds its current release or
// a newer one), "in_stream" (not projected yet, but the release is younger than the event stream retention: the durable
// consumer still receives content.published, a new version would add nothing) or "republish".
func classifyArea(a worldArea, p projectedArea, ok bool, now time.Time, retention time.Duration) string {
	switch {
	case ok && p.Status == "active" && p.SourceVersion >= a.publishedAt.UnixMicro():
		return "projected"
	case now.Sub(a.publishedAt) < retention:
		return "in_stream"
	default:
		return "republish"
	}
}

func readProjected(path string) (map[string]projectedArea, error) {
	if path == "" {
		return nil, errors.New("-republish-world needs -projected (output of `devtool world-areas` of module competition): " +
			"it never republishes without knowing what is projected")
	}
	var b []byte
	var err error
	if path == "-" {
		b, err = io.ReadAll(io.LimitReader(os.Stdin, 4<<20))
	} else {
		b, err = os.ReadFile(path) //nolint:gosec // local dev file named by the developer
	}
	if err != nil {
		return nil, fmt.Errorf("read -projected: %w", err)
	}
	var f struct {
		Areas *[]projectedArea `json:"areas"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("-projected: %w", err)
	}
	if f.Areas == nil {
		return nil, errors.New(`-projected: no "areas" (output of devtool world-areas)`)
	}
	out := map[string]projectedArea{}
	for _, a := range *f.Areas {
		if a.AreaID == "" {
			return nil, errors.New("-projected: entry without area_id")
		}
		out[a.AreaID] = a
	}
	return out, nil
}

// republishWorld is -republish-world (local stack only): the world areas whose content.published left the event stream
// (event_stream_retention) before module competition projected them get a new version identical to the current one,
// through the console workflow (gd.thietke creates it from the current version and submits, cm.duyet approves,
// lo.vanhanh publishes), so content.published reaches competition again. Areas already projected (or whose release is
// still in the stream) are not touched; reviewer and publisher only log in when an area needs it.
func republishWorld(ctx context.Context, projectedPath string, now time.Time) error {
	if os.Getenv("EW_ENV") != "local" {
		return errors.New("seed-content is a local dev seed: EW_ENV must be local")
	}
	internal, err := env("EW_SEED_INTERNAL_API_URL")
	if err != nil {
		return err
	}
	api, err := env("EW_SEED_API_URL")
	if err != nil {
		return err
	}
	pw, err := env("EW_SEED_PASSWORD")
	if err != nil {
		return err
	}
	projected, err := readProjected(projectedPath)
	if err != nil {
		return err
	}
	hc := &http.Client{Timeout: 30 * time.Second}
	author, err := login(ctx, hc, api, "gd.thietke", pw)
	if err != nil {
		return err
	}
	areas, err := currentWorldAreas(ctx, hc, internal, author)
	if err != nil {
		return err
	}
	counts := map[string]int{}
	var todo []worldArea
	for _, a := range areas {
		p, ok := projected[a.areaID]
		c := classifyArea(a, p, ok, now, natsx.DefaultEventRetention)
		counts[c]++
		if c == "republish" {
			todo = append(todo, a)
		}
	}
	republished := 0
	if len(todo) > 0 {
		r := roles{author: author}
		if r.reviewer, err = login(ctx, hc, api, "cm.duyet", pw); err != nil {
			return err
		}
		if r.publisher, err = login(ctx, hc, api, "lo.vanhanh", pw); err != nil {
			return err
		}
		for _, a := range todo {
			n, err := republishArea(ctx, hc, internal, r, a)
			if err != nil {
				return fmt.Errorf("area %s: %w", a.areaID, err)
			}
			republished += n
		}
	}
	slog.InfoContext(ctx, "world republish done", "areas", len(areas), "projected", counts["projected"],
		"in_stream", counts["in_stream"], "republished_now", republished)
	return nil
}

// currentWorldAreas lists the current published version of every world area (every page).
func currentWorldAreas(ctx context.Context, hc *http.Client, base, token string) ([]worldArea, error) {
	items, err := listAll(ctx, hc, base, token, "/game-admin/world-areas?status=published")
	if err != nil {
		return nil, err
	}
	var out []worldArea
	seen := map[string]bool{}
	for _, it := range items {
		if it["is_current"] != true {
			continue
		}
		payload, _ := it["payload"].(map[string]any)
		area, _ := payload["area_id"].(string)
		cfg, _ := it["config_id"].(string)
		no, _ := it["version"].(float64)
		at, err := time.Parse(time.RFC3339Nano, fmt.Sprint(it["published_at"]))
		if area == "" || cfg == "" || no < 1 || err != nil {
			return nil, fmt.Errorf("world area %v: no area_id, config_id, version or published_at", it["config_id"])
		}
		if seen[area] {
			continue
		}
		seen[area] = true
		out = append(out, worldArea{configID: cfg, areaID: area, version: int(no), publishedAt: at, payload: payload})
	}
	return out, nil
}

// republishArea creates version n+1 from the current version n (or resumes the one an earlier run of this tool left
// open), checks it carries the same payload, then takes it through review to published.
func republishArea(ctx context.Context, hc *http.Client, base string, r roles, a worldArea) (int, error) {
	item := "/game-admin/world-areas/" + url.PathEscape(a.configID)
	hist, err := listAll(ctx, hc, base, r.author, item+"/versions")
	if err != nil {
		return 0, err
	}
	var v map[string]any
	etag := ""
	for _, h := range hist {
		no, _ := h["version"].(float64)
		open := h["status"] == "draft" || h["status"] == "in_review" || h["status"] == "approved"
		if int(no) <= a.version || !open {
			continue
		}
		if h["change_note"] != republishNote {
			return 0, fmt.Errorf("open version %d is somebody's work (%v): finish or archive it in the console first", int(no), h["status"])
		}
		if etag, err = do(ctx, hc, base, r.author, http.MethodGet, fmt.Sprintf("%s/versions/%d", item, int(no)), nil, nil, &v); err != nil {
			return 0, err
		}
		break
	}
	if v == nil {
		if etag, err = do(ctx, hc, base, r.author, http.MethodPost, item+"/versions", nil,
			map[string]any{"based_on_version": a.version, "change_note": republishNote}, &v); err != nil {
			return 0, err
		}
	}
	no, _ := v["version"].(float64)
	same, err := samePayload(a.payload, v["payload"])
	if err != nil {
		return 0, err
	}
	if !same {
		return 0, fmt.Errorf("version %d differs from the published version %d: not published", int(no), a.version)
	}
	n, err := advance(ctx, hc, base, r, fmt.Sprintf("%s/versions/%d", item, int(no)), etag, v, republishNote)
	if err == nil && n > 0 {
		slog.InfoContext(ctx, "world area republished", "area_id", a.areaID, "from_version", a.version, "version", int(no))
	}
	return n, err
}

// samePayload compares two JSON values (encoding/json writes map keys in order).
func samePayload(a, b any) (bool, error) {
	x, err := json.Marshal(a)
	if err != nil {
		return false, err
	}
	y, err := json.Marshal(b)
	if err != nil {
		return false, err
	}
	return string(x) == string(y), nil
}
