// Command seed-content publishes the DEV-ONLY mini-game configs of module game (seed/minigames: two configs of Toán
// lớp 3 and the quest "Phiên chợ của bác Gấu Nâu" that plays them) through the Game Operations Console of the running
// stack (F078, F073 handoff): create → submit_review → approve → publish, so the question sources are checked by
// validateMinigameQuestionSource of module learning; then assigns them to the demo tenants through the System Admin API
// (ADR-0029). The learning ids of the files (subject, objectives) are placeholders resolved by code through the CMS API
// before anything is created (learning_refs.json), so the selection rules draw from the DEV pool of `make seed-content`.
// The same workflow publishes seed/console (F110, F111): a grade-3 two-phase boss and a co-op quest with an
// interdependent step over the DEV quiz and the two DEV clue cards of `make seed-content` (activities and learning
// materials resolved by title), and a world festival of th-demo-a that is live now (schedule "now±…" resolved at the run
// time, console.go; a new version only when the live window ends within liveMinLeft). The boss is assigned like the
// quests through the System Admin API (boss_assignments, resource_type boss — F145).
// Accounts: author gd.thietke (game_designer), reviewer cm.duyet (content_reviewer), publisher lo.vanhanh
// (liveops), cm.noidung (content_author) to read the curriculum codes, System Admin sa.admin for the assignments
// (demo users of the dev realm), each logged in once per run. Running it again publishes nothing new.
// LOCAL_DEVELOPMENT §5: `make seed-game-content` after `make seed-content`.
//
// With -republish-world (`make seed-republish-world`, world.go) it instead republishes, as a new identical version through
// the same console workflow, the published world areas module competition has not projected and whose content.published
// already left the event stream (-projected = output of `devtool world-areas` of module competition).
//
// Configuration (no default URL in code, AGENTS R3): EW_SEED_API_URL (public gateway, …/api/v1),
// EW_SEED_INTERNAL_API_URL (internal gateway, …/api/v1), EW_SEED_PASSWORD (demo password, never logged), EW_ENV=local.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
)

func main() {
	dirs := flag.String("dir", filepath.Join("modules", "game", "seed", "minigames")+","+filepath.Join("modules", "game", "seed", "console"),
		"comma-separated console seed directories (mini-games F073; boss, co-op quest, live festival F110/F111)")
	republish := flag.Bool("republish-world", false, "republish the world areas module competition has not projected (no mini-game seed)")
	projected := flag.String("projected", "", "with -republish-world: JSON of `devtool world-areas` of module competition (file, - = stdin)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var err error
	if *republish {
		err = republishWorld(ctx, *projected, time.Now())
	} else {
		err = run(ctx, strings.Split(*dirs, ","), time.Now())
	}
	if err != nil {
		slog.Error("game content seed failed", "error", err)
		os.Exit(1)
	}
}

func env(k string) (string, error) {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return "", fmt.Errorf("set %s", k)
	}
	return v, nil
}

// seedItem is one file of a directory: its console type and its authored payload (placeholders not resolved yet).
type seedItem struct {
	configType string
	idField    string
	payload    map[string]any
}

// itemKinds maps the id field of a seed file to its console type and its resource_type of the assignments, in publish
// order: the configs before the quests that play them, the events (which may name quests) last.
var itemKinds = []struct{ idField, configType, resourceType string }{
	{"minigame_config_id", "minigame-configs", "minigame_config"},
	{"boss_id", "bosses", "boss"},
	{"quest_id", "quests", "quest"},
	{"event_id", "events", "event"},
}

// seedDir is what load reads from one directory.
type seedDir struct {
	dir    string
	items  []seedItem
	assign map[string][]string // resource id → tenant codes (assignments / quest_assignments / boss_assignments)
}

func load(dir string) (seedDir, error) {
	out := seedDir{dir: dir, assign: map[string][]string{}}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out, err
	}
	byKind := make([][]seedItem, len(itemKinds))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || e.Name() == learningRefsFile {
			continue // learningRefsFile: placeholders resolved by learningRefs
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // seed file of the repository
		if err != nil {
			return out, err
		}
		if e.Name() == "assignments.v1.json" {
			var f struct {
				Assignments      []map[string]any `json:"assignments"`
				QuestAssignments []map[string]any `json:"quest_assignments"`
				BossAssignments  []map[string]any `json:"boss_assignments"`
			}
			if err := json.Unmarshal(b, &f); err != nil {
				return out, fmt.Errorf("%s: %w", e.Name(), err)
			}
			for _, a := range slices.Concat(f.Assignments, f.QuestAssignments, f.BossAssignments) {
				var id string
				for _, field := range []string{"quest_id", "minigame_config_id", "boss_id"} {
					if id, _ = a[field].(string); id != "" {
						break
					}
				}
				tenants, _ := a["tenants"].([]any)
				if id == "" || len(tenants) == 0 {
					return out, fmt.Errorf("%s: an assignment without id or tenants", e.Name())
				}
				for _, t := range tenants {
					code, _ := t.(string)
					out.assign[id] = append(out.assign[id], code)
				}
			}
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			return out, fmt.Errorf("%s: %w", e.Name(), err)
		}
		kind := slices.IndexFunc(itemKinds, func(k struct{ idField, configType, resourceType string }) bool {
			_, ok := m[k.idField]
			return ok
		})
		if kind < 0 {
			return out, fmt.Errorf("%s: no minigame_config_id, boss_id, quest_id or event_id", e.Name())
		}
		k := itemKinds[kind]
		byKind[kind] = append(byKind[kind], seedItem{configType: k.configType, idField: k.idField, payload: m})
	}
	for _, its := range byKind {
		out.items = append(out.items, its...)
	}
	return out, nil
}

// resourceType is the resource_type of the assignments of the item id of d ("quest" when the id is not a seed item).
func (d seedDir) resourceType(id string) string {
	for _, it := range d.items {
		if it.payload[it.idField] == id {
			for _, k := range itemKinds {
				if k.configType == it.configType {
					return k.resourceType
				}
			}
		}
	}
	return "quest"
}

func run(ctx context.Context, dirs []string, now time.Time) error {
	if os.Getenv("EW_ENV") != "local" {
		return errors.New("seed-content is a local dev seed: EW_ENV must be local")
	}
	api, err := env("EW_SEED_API_URL")
	if err != nil {
		return err
	}
	internal, err := env("EW_SEED_INTERNAL_API_URL")
	if err != nil {
		return err
	}
	pw, err := env("EW_SEED_PASSWORD")
	if err != nil {
		return err
	}
	var seeds []seedDir
	for _, dir := range dirs {
		if dir = strings.TrimSpace(dir); dir == "" {
			continue
		}
		d, err := load(dir)
		if err != nil {
			return err
		}
		seeds = append(seeds, d)
	}
	hc := &http.Client{Timeout: 30 * time.Second}
	// One password login per account and run (the demo accounts have a small login budget).
	admin, err := login(ctx, hc, api, "sa.admin", pw)
	if err != nil {
		return err
	}
	author, err := login(ctx, hc, api, "gd.thietke", pw)
	if err != nil {
		return err
	}
	publisher, err := login(ctx, hc, api, "lo.vanhanh", pw)
	if err != nil {
		return err
	}
	reviewer, err := login(ctx, hc, api, "cm.duyet", pw)
	if err != nil {
		return err
	}
	// The learning ids of the files are placeholders: resolve them on the running stack (learning_refs.json), as the
	// content author of the learning seed (cm.noidung reads the CMS; the reviewer has no curriculum.read).
	contentAuthor, err := login(ctx, hc, api, "cm.noidung", pw)
	if err != nil {
		return err
	}
	r := roles{author: author, reviewer: reviewer, publisher: publisher}
	tenants := map[string]string{}
	tenantOf := func(code string) (string, error) {
		if tid, ok := tenants[code]; ok {
			return tid, nil
		}
		tid, err := tenantID(ctx, hc, internal, admin, code)
		if err == nil {
			tenants[code] = tid
		}
		return tid, err
	}
	published, refreshed, assigned, nItems, nRefs, nAssign := 0, 0, 0, 0, 0, 0
	for _, d := range seeds {
		resolve, err := learningRefs(ctx, hc, api, contentAuthor, d.dir)
		if err != nil {
			return err
		}
		codes, err := tenantRefs(d.dir)
		if err != nil {
			return err
		}
		for placeholder, code := range codes {
			if resolve[placeholder], err = tenantOf(code); err != nil {
				return err
			}
		}
		nItems, nRefs, nAssign = nItems+len(d.items), nRefs+len(resolve), nAssign+len(d.assign)
		for _, it := range d.items {
			relative := hasRelativeTime(it.payload)
			it.payload = resolveTimes(replaceIDs(it.payload, resolve), now).(map[string]any)
			n, err := publishOne(ctx, hc, internal, r, it)
			if err != nil {
				return err
			}
			published += n
			if relative {
				// An item whose schedule follows the run time (the live festival): a new version when its current window
				// ends within liveMinLeft (console.go).
				if n, err = refreshLive(ctx, hc, internal, r, it, now); err != nil {
					return err
				}
				refreshed += n
			}
		}
		n, err := assignDir(ctx, hc, internal, admin, d, tenantOf)
		if err != nil {
			return err
		}
		assigned += n
	}
	slog.InfoContext(ctx, "game content seed done", "items", nItems, "refs", nRefs, "published_now", published,
		"refreshed_now", refreshed, "assignments", nAssign, "assigned_now", assigned)
	return nil
}

// assignDir assigns the resources of d to their tenants through the System Admin API (assignToTenants, ADR-0029), one
// request per resource, only for the tenants without the resource (listTenantAssignments): a second run sends nothing, so
// assignToTenants records no new tenant_data.assigned. It returns the number of assignToTenants requests sent.
func assignDir(ctx context.Context, hc *http.Client, base, token string, d seedDir, tenantOf func(code string) (string, error)) (int, error) {
	ids := make([]string, 0, len(d.assign))
	for id := range d.assign {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	sent := 0
	for _, id := range ids {
		tenants := make([]string, 0, len(d.assign[id]))
		for _, code := range d.assign[id] {
			tid, err := tenantOf(code)
			if err != nil {
				return sent, err
			}
			tenants = append(tenants, tid)
		}
		rt := d.resourceType(id)
		have, err := listAll(ctx, hc, base, token,
			"/admin/tenant-assignments?resource_type="+url.QueryEscape(rt)+"&resource_id="+url.QueryEscape(id))
		if err != nil {
			return sent, err
		}
		tenants = slices.DeleteFunc(tenants, func(t string) bool {
			return slices.ContainsFunc(have, func(a map[string]any) bool { return a["tenant_id"] == t })
		})
		if len(tenants) == 0 {
			continue
		}
		sent++
		if _, err := do(ctx, hc, base, token, http.MethodPost, "/admin/tenant-assignments", nil,
			map[string]any{"resource_type": rt, "resource_id": id, "tenant_ids": tenants}, nil); err != nil {
			return sent, err
		}
	}
	return sent, nil
}

// publishOne creates the item (409 = it exists: its current state is kept), then takes version 1 to published.
// roles are the tokens of the console workflow.
type roles struct{ author, reviewer, publisher string }

func publishOne(ctx context.Context, hc *http.Client, base string, r roles, it seedItem) (int, error) {
	admin := r.author
	id, _ := it.payload[it.idField].(string)
	path := "/game-admin/" + it.configType + "/" + id + "/versions/1"
	var v map[string]any
	etag, err := do(ctx, hc, base, admin, http.MethodPost, "/game-admin/"+it.configType, nil, map[string]any{"payload": it.payload}, &v)
	if err != nil && !strings.Contains(err.Error(), " 409 ") {
		return 0, err
	}
	if err != nil {
		if etag, err = do(ctx, hc, base, admin, http.MethodGet, path, nil, nil, &v); err != nil {
			return 0, err
		}
	}
	return advance(ctx, hc, base, r, path, etag, v, "DEV seed")
}

// advance takes the version at path (v, its ETag) from draft or in_review through approve to published with the roles
// of the console workflow (author submits, reviewer approves, publisher publishes); a version already past approved is
// left as it is (0).
func advance(ctx context.Context, hc *http.Client, base string, r roles, path, etag string, v map[string]any, note string) (int, error) {
	admin, reviewer := r.author, r.reviewer
	var err error
	steps := []struct {
		from, action, token string
	}{{"draft", "submit_review", admin}, {"in_review", "approve", reviewer}}
	for _, s := range steps {
		if v["status"] != s.from {
			continue
		}
		if etag, err = do(ctx, hc, base, s.token, http.MethodPost, path+":transition", map[string]string{"If-Match": etag},
			map[string]any{"action": s.action}, &v); err != nil {
			return 0, err
		}
	}
	if v["status"] != "approved" {
		return 0, nil // already published (or archived): nothing to do
	}
	if _, err := do(ctx, hc, base, r.publisher, http.MethodPost, path+":publish", map[string]string{"If-Match": etag},
		map[string]any{"change_note": note}, nil); err != nil {
		return 0, err
	}
	return 1, nil
}

func login(ctx context.Context, hc *http.Client, base, user, pw string) (string, error) {
	var out struct {
		AccessToken string `json:"access_token"`
	}
	body := map[string]any{"username": user, "password": pw, "device_id": uuid.NewString(), "locale": "vi-VN"}
	if _, err := do(ctx, hc, base, "", http.MethodPost, "/auth/portal/login", nil, body, &out); err != nil {
		return "", fmt.Errorf("portal login %s: %w", user, err)
	}
	if out.AccessToken == "" {
		return "", fmt.Errorf("portal login %s: no access token", user)
	}
	return out.AccessToken, nil
}

func tenantID(ctx context.Context, hc *http.Client, base, token, code string) (string, error) {
	var p struct {
		Data []map[string]any `json:"data"`
	}
	if _, err := do(ctx, hc, base, token, http.MethodGet, "/admin/tenants?limit=100&q="+url.QueryEscape(code), nil, nil, &p); err != nil {
		return "", err
	}
	for _, t := range p.Data {
		if t["code"] == code && t["status"] == "active" {
			s, _ := t["tenant_id"].(string)
			return s, nil
		}
	}
	return "", fmt.Errorf("tenant %s not found or not active: run make seed-identity first", code)
}

// do sends one request (a fresh Idempotency-Key on every write) and decodes the JSON answer; it returns the ETag.
func do(ctx context.Context, hc *http.Client, base, token, method, path string, h map[string]string, body, out any) (string, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return "", err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(base, "/")+path, rd)
	if err != nil {
		return "", err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())
	}
	for k, v := range h {
		req.Header.Set(k, v)
	}
	res, err := hc.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return "", err
	}
	if res.StatusCode >= 300 {
		var p struct {
			Code   string `json:"code"`
			Detail string `json:"detail"`
		}
		_ = json.Unmarshal(raw, &p)
		return "", fmt.Errorf("%s %s: %d %s %s", method, path, res.StatusCode, p.Code, p.Detail)
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return "", fmt.Errorf("%s %s: %w", method, path, err)
		}
	}
	return res.Header.Get("ETag"), nil
}

// learningRefsFile maps the placeholder learning ids of the seed files to learning codes (subjects, objectives of one
// curriculum).
const learningRefsFile = "learning_refs.json"

// learningRefs resolves learningRefsFile of dir through the public CMS API of module learning (every page): placeholder id
// → id of the running stack. No file = nothing to resolve; a code that is not seeded is an error (run make seed-learning and
// make seed-content first).
func learningRefs(ctx context.Context, hc *http.Client, base, token, dir string) (map[string]string, error) {
	b, err := os.ReadFile(filepath.Join(dir, learningRefsFile)) //nolint:gosec // seed file of the repository
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		CurriculumCode    string            `json:"curriculum_code"`
		Subjects          map[string]string `json:"subjects"`
		Objectives        map[string]string `json:"objectives"`
		Activities        map[string]string `json:"activities"`         // placeholder → title.vi
		LearningMaterials map[string]string `json:"learning_materials"` // placeholder → title.vi
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", learningRefsFile, err)
	}
	byCode := func(path, idField string) (map[string]string, error) {
		items, err := listAll(ctx, hc, base, token, path)
		if err != nil {
			return nil, err
		}
		out := map[string]string{}
		for _, it := range items {
			code, _ := it["code"].(string)
			id, _ := it[idField].(string)
			out[code] = id
		}
		return out, nil
	}
	curricula, err := listAll(ctx, hc, base, token, "/cms/learning/curricula")
	if err != nil {
		return nil, err
	}
	version := ""
	for _, c := range curricula {
		if cur, ok := c["current_version"].(map[string]any); ok && c["code"] == f.CurriculumCode {
			version, _ = cur["curriculum_version_id"].(string)
		}
	}
	if version == "" {
		return nil, fmt.Errorf("curriculum %s has no published version: run make seed-learning first", f.CurriculumCode)
	}
	subjects, err := byCode("/cms/learning/subjects", "subject_id")
	if err != nil {
		return nil, err
	}
	objectives, err := byCode("/cms/learning/objectives?curriculum_version_id="+url.QueryEscape(version), "objective_id")
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for placeholder, code := range f.Subjects {
		if out[placeholder] = subjects[code]; out[placeholder] == "" {
			return nil, fmt.Errorf("subject %s not found: run make seed-learning first", code)
		}
	}
	for placeholder, code := range f.Objectives {
		if out[placeholder] = objectives[code]; out[placeholder] == "" {
			return nil, fmt.Errorf("objective %s not found in %s: run make seed-learning first", code, f.CurriculumCode)
		}
	}
	// Activities and learning materials of the learning seed are found by their (unique, [DEV]) title among the platform
	// content: their ids differ on every stack.
	byTitle := func(path, idField string, titles map[string]string, what string) error {
		if len(titles) == 0 {
			return nil
		}
		items, err := listAll(ctx, hc, base, token, path)
		if err != nil {
			return err
		}
		for placeholder, title := range titles {
			for _, it := range items {
				t, _ := it["title"].(map[string]any)
				owner, _ := it["owner_scope"].(string)
				if id, _ := it[idField].(string); t["vi"] == title && (owner == "" || owner == "platform") && id != "" {
					out[placeholder] = id
				}
			}
			if out[placeholder] == "" {
				return fmt.Errorf("%s %q not found: run make seed-content first", what, title)
			}
		}
		return nil
	}
	if err := byTitle("/cms/learning/activities", "activity_id", f.Activities, "platform activity"); err != nil {
		return nil, err
	}
	if err := byTitle("/cms/learning/learning-materials", "content_id", f.LearningMaterials, "platform learning material"); err != nil {
		return nil, err
	}
	return out, nil
}

// tenantRefs reads the "tenants" of learningRefsFile of dir: placeholder id → tenant code (resolved with the System
// Admin API, tenantID). No file or no tenants = none.
func tenantRefs(dir string) (map[string]string, error) {
	b, err := os.ReadFile(filepath.Join(dir, learningRefsFile)) //nolint:gosec // seed file of the repository
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Tenants map[string]string `json:"tenants"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", learningRefsFile, err)
	}
	if f.Tenants == nil {
		return map[string]string{}, nil
	}
	return f.Tenants, nil
}

// listAll reads every page of a list endpoint (page.next_cursor).
func listAll(ctx context.Context, hc *http.Client, base, token, path string) ([]map[string]any, error) {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	var out []map[string]any
	cursor := ""
	for range 100 {
		q := path + sep + "limit=100"
		if cursor != "" {
			q += "&cursor=" + url.QueryEscape(cursor)
		}
		var p struct {
			Data []map[string]any `json:"data"`
			Page struct {
				NextCursor *string `json:"next_cursor"`
				HasMore    bool    `json:"has_more"`
			} `json:"page"`
		}
		if _, err := do(ctx, hc, base, token, http.MethodGet, q, nil, nil, &p); err != nil {
			return nil, err
		}
		out = append(out, p.Data...)
		if !p.Page.HasMore || p.Page.NextCursor == nil || *p.Page.NextCursor == "" {
			return out, nil
		}
		cursor = *p.Page.NextCursor
	}
	return nil, fmt.Errorf("%s: too many pages", path)
}

// replaceIDs returns v with every string equal to a key of ids replaced by its value (JSON values of a seed payload).
func replaceIDs(v any, ids map[string]string) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = replaceIDs(e, ids)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = replaceIDs(e, ids)
		}
		return out
	case string:
		if r, ok := ids[x]; ok {
			return r
		}
	}
	return v
}
