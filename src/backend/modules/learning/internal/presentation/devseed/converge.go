package devseed

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
)

// Convergence of an item that already exists (seed/README.md, LOCAL_DEVELOPMENT §5): the seed never edits a published
// version (R11, ADR-0015); when the item differs from the seed file it opens version n+1 from the current version through
// the same CMS API as Content Studio (create*Version with the seed mark as note → update the draft to the seed body →
// submit_review → approve → publish), so the release pointer moves (CONTENT_MODEL §5, ADR-0043) while attempts, lesson
// sessions and assignments already pinned keep their version (CONTENT_MODEL §5.2). A parent pins the version ids of its
// children in its body (quiz → question versions, question set → items), so a new child version changes the hash of the
// parent and the parent gets its own new version in the same run.
//
// Detection: the hash of the seed request body (ContentHash) is stored as the change_note of the versions the seed
// creates ("dev seed sha256:<hex>", ContentVersionSummary.change_note, maxLength 500 — no schema change). A version
// without the mark (version 1 — create has no note for every type —, a version made before the mark existed, a
// correction) is compared field by field: the authored fields of the seed must all be in the version (covers; keys the
// server adds are ignored).

// seedMarkPrefix starts the change_note of a version made by the seed.
const seedMarkPrefix = "dev seed sha256:"

var seedMarkRE = regexp.MustCompile(`^` + regexp.QuoteMeta(seedMarkPrefix) + `([0-9a-f]{64})$`)

// ContentHash is the SHA-256 (hex) of the canonical JSON of a seed request body (encoding/json sorts map keys).
func ContentHash(body map[string]any) (string, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// seedMark is the change_note of a version made from a seed body of hash h.
func seedMark(h string) string { return seedMarkPrefix + h }

// markOf returns the hash of a seed mark ("" when note is not one).
func markOf(note string) string {
	if m := seedMarkRE.FindStringSubmatch(note); m != nil {
		return m[1]
	}
	return ""
}

// normalizeJSON returns v as encoding/json decodes it (numbers float64, slices []any, maps map[string]any).
func normalizeJSON(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		return v
	}
	return out
}

// covers reports whether every value of want is in have: maps by key (keys only in have are ignored), arrays element by
// element with the same length, other values equal. Both are normalized JSON values.
func covers(have, want any) bool {
	switch w := want.(type) {
	case map[string]any:
		h, ok := have.(map[string]any)
		if !ok {
			return false
		}
		for k, wv := range w {
			hv, ok := h[k]
			if !ok && wv != nil {
				return false
			}
			if !covers(hv, wv) {
				return false
			}
		}
		return true
	case []any:
		h, ok := have.([]any)
		if !ok || len(h) != len(w) {
			return false
		}
		for i := range w {
			if !covers(h[i], w[i]) {
				return false
			}
		}
		return true
	default:
		return have == want
	}
}

// withoutSVG drops the svg of each math_assets item: the server stores it once as svg_asset (ADR-0055).
func withoutSVG(m map[string]any) {
	items, _ := m["math_assets"].([]any)
	for _, it := range items {
		if a, ok := it.(map[string]any); ok {
			delete(a, "svg")
		}
	}
}

// authoredQuestion is the legacy view of a question: its authored body (QuestionSeed.Body, placeholders resolved)
// without the SVG of the formulas.
func authoredQuestion(body map[string]any) map[string]any {
	m, _ := normalizeJSON(body).(map[string]any)
	if m == nil {
		m = map[string]any{}
	}
	withoutSVG(m)
	return m
}

// docMetaKeys are the request keys of a composed item stored as metadata columns, not in the version document of
// getContentVersion (title, summary and the body keys of the type).
var docMetaKeys = []string{"owner_scope", "tenant_id", "subject_id", "curriculum_version_id", "grade_level", "grade_levels", "topic_id",
	"topic_ids", "objective_ids", "content_language", "audio_exempt_reason", "activity_type", "change_note"}

// authoredDoc is the legacy view of a lesson, learning material, question set, blueprint or activity: its authored
// fields as the version document has them (description of an activity is its summary).
func authoredDoc(body map[string]any) map[string]any {
	m, _ := normalizeJSON(body).(map[string]any)
	if m == nil {
		m = map[string]any{}
	}
	for _, k := range docMetaKeys {
		delete(m, k)
	}
	if d, ok := m["description"]; ok {
		delete(m, "description")
		m["summary"] = d
	}
	withoutSVG(m)
	return m
}

// questionOptional are the optional authored fields of a question cleared on a new version when the seed has none
// (updateQuestionDraft takes null for them; min_response_ms null is refused, so a dropped one stays).
var questionOptional = []string{"explanation", "hints", "worked_example_ref", "math_assets"}

// versionInfo is a ContentVersionSummary of listContentVersions.
type versionInfo struct {
	Version    int    `json:"version"`
	ID         string `json:"content_version_id"`
	Status     string `json:"status"`
	IsCurrent  bool   `json:"is_current"`
	ChangeNote string `json:"change_note"`
}

type step int

const (
	stepKeep        step = iota + 1 // the current version is the seed: nothing to write
	stepPublishOpen                 // run the rest of the workflow of an open version (an interrupted run)
	stepNewVersion                  // open version n+1 from the current version, set the seed body, publish
)

// decision is what converge does: step on version (the open version, the kept one, or the source of the new one).
type decision struct {
	step      step
	version   int
	versionID string
	status    string
}

// openStatuses are the statuses of a version that is still in the workflow.
var openStatuses = []string{"draft", "in_review", "approved", "rejected"}

// plan decides from the version history of an item what a run does for the seed body of hash want; legacySame compares
// a version without seed mark with the seed (called only then).
func plan(vs []versionInfo, want string, legacySame func(version int) (bool, error)) (decision, error) {
	if len(vs) == 0 {
		return decision{}, fmt.Errorf("devseed: the item has no version")
	}
	vs = slices.Clone(vs)
	slices.SortFunc(vs, func(a, b versionInfo) int { return b.Version - a.Version })
	latest := vs[0]
	if slices.Contains(openStatuses, latest.Status) {
		if latest.Version == 1 || markOf(latest.ChangeNote) == want {
			return decision{step: stepPublishOpen, version: latest.Version, versionID: latest.ID, status: latest.Status}, nil
		}
		return decision{}, fmt.Errorf("devseed: version %d is %s and was not made from this seed file: finish or reject it in Content Studio",
			latest.Version, latest.Status)
	}
	i := slices.IndexFunc(vs, func(v versionInfo) bool { return v.IsCurrent })
	if i < 0 {
		i = slices.IndexFunc(vs, func(v versionInfo) bool { return v.Status == "published" })
	}
	if i < 0 {
		return decision{}, fmt.Errorf("devseed: the item has no published version (newest %d is %s)", latest.Version, latest.Status)
	}
	cur := vs[i]
	keep := decision{step: stepKeep, version: cur.Version, versionID: cur.ID, status: cur.Status}
	if m := markOf(cur.ChangeNote); m != "" {
		if m == want {
			return keep, nil
		}
		return decision{step: stepNewVersion, version: cur.Version, versionID: cur.ID, status: cur.Status}, nil
	}
	ok, err := legacySame(cur.Version)
	if err != nil {
		return decision{}, err
	}
	if ok {
		return keep, nil
	}
	return decision{step: stepNewVersion, version: cur.Version, versionID: cur.ID, status: cur.Status}, nil
}

// cmsPaths are the authoring endpoints of each content type (create, versions, drafts).
var cmsPaths = map[string]string{"question": "/cms/learning/questions", "activity": "/cms/learning/activities",
	"lesson": "/cms/learning/lessons", "question_set": "/cms/learning/question-sets", "learning_material": "/cms/learning/learning-materials",
	"assessment_blueprint": "/cms/learning/assessment-blueprints"}

// target is an existing item and the seed request body it must match (legacy = its authored view).
type target struct {
	ctype  string
	id     string
	body   map[string]any
	legacy map[string]any
}

// history lists the versions of an item (listContentVersions).
func (c Client) history(ctx context.Context, ctype, id string) ([]versionInfo, error) {
	var h struct {
		Data []versionInfo `json:"data"`
	}
	if err := c.get(ctx, c.Author, fmt.Sprintf("/cms/learning/content/%s/%s/versions?limit=100", ctype, id), &h); err != nil {
		return nil, err
	}
	return h.Data, nil
}

// reviewerOf is the token that reads answer data of a type (getContentVersion strips it without learning_content.review).
func (c Client) reviewerOf(ctype string) string {
	if ctype == "activity" && c.ActivityReviewer != "" {
		return c.ActivityReviewer
	}
	return c.Reviewer
}

// sameAsSeed compares version n of an item without seed mark with the authored view of the seed.
func (c Client) sameAsSeed(ctx context.Context, t target, n int) (bool, error) {
	var have any
	if t.ctype == "question" {
		if err := c.get(ctx, c.Author, fmt.Sprintf("/cms/learning/questions/%s/versions/%d", t.id, n), &have); err != nil {
			return false, err
		}
	} else {
		var v struct {
			Content any `json:"content"`
		}
		if err := c.get(ctx, c.reviewerOf(t.ctype), fmt.Sprintf("/cms/learning/content/%s/%s/versions/%d", t.ctype, t.id, n), &v); err != nil {
			return false, err
		}
		have = v.Content
	}
	return covers(have, t.legacy), nil
}

// converge brings an existing item to the seed body (see the package comment above) and returns the id of its current
// published version and the number of publishes done (0 when nothing changed).
func (c Client) converge(ctx context.Context, t target) (string, int, error) {
	want, err := ContentHash(t.body)
	if err != nil {
		return "", 0, err
	}
	vs, err := c.history(ctx, t.ctype, t.id)
	if err != nil {
		return "", 0, err
	}
	d, err := plan(vs, want, func(n int) (bool, error) { return c.sameAsSeed(ctx, t, n) })
	if err != nil {
		return "", 0, fmt.Errorf("%s %s: %w", t.ctype, t.id, err)
	}
	n := d.version
	switch d.step {
	case stepKeep:
		return d.versionID, 0, nil
	case stepPublishOpen:
		switch {
		case n == 1 && t.ctype == "activity":
			if err := c.refreshDraft(ctx, cmsPaths["activity"], t.id, t.body); err != nil {
				return "", 0, err
			}
		case n > 1 && d.status == "draft":
			// A run stopped between createVersion and the update: the draft may still hold the source content.
			if err := c.updateDraft(ctx, t, n, ""); err != nil {
				return "", 0, err
			}
		}
	case stepNewVersion:
		var created struct {
			Version int `json:"version"`
		}
		etag, err := c.call(ctx, c.Author, http.MethodPost, cmsPaths[t.ctype]+"/"+t.id+"/versions", nil,
			map[string]any{"from_version": d.version, "note": seedMark(want)}, &created)
		if err != nil {
			return "", 0, err
		}
		if created.Version < 2 {
			return "", 0, fmt.Errorf("%s %s: new version without number", t.ctype, t.id)
		}
		n = created.Version
		if err := c.updateDraft(ctx, t, n, etag); err != nil {
			return "", 0, err
		}
	}
	v, published, err := c.publish(ctx, t.ctype, t.id, n)
	if err != nil {
		return "", published, err
	}
	return str(v, "content_version_id"), published, nil
}

// updateDraft sets draft version n to the seed body (etag = its ETag, "" = read it): an activity through
// updateCmsActivityDraft (the newest version), any other type through the merge patch of its version; a question also
// clears the optional authored fields the seed does not have.
func (c Client) updateDraft(ctx context.Context, t target, n int, etag string) error {
	body := map[string]any{}
	for k, v := range t.body {
		if k != "owner_scope" && k != "tenant_id" {
			body[k] = v
		}
	}
	base := cmsPaths[t.ctype] + "/" + t.id
	if t.ctype == "activity" {
		if etag == "" {
			var err error
			if etag, err = c.getETag(ctx, c.Author, base, nil); err != nil {
				return err
			}
		}
		return c.send(ctx, c.Author, http.MethodPatch, base, map[string]string{"If-Match": etag}, body, nil)
	}
	if t.ctype == "question" {
		for _, k := range questionOptional {
			if _, ok := body[k]; !ok {
				body[k] = nil
			}
		}
	}
	if etag == "" {
		var err error
		if etag, err = c.getETag(ctx, c.Author, fmt.Sprintf("/cms/learning/content/%s/%s/versions/%d", t.ctype, t.id, n), nil); err != nil {
			return err
		}
	}
	return c.send(ctx, c.Author, http.MethodPatch, base+"/versions/"+strconv.Itoa(n),
		map[string]string{"If-Match": etag, "Content-Type": "application/merge-patch+json"}, body, nil)
}
