//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/natsx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// F108 T034 + F078 T040 (learning side, OQ F054-3): getContentUsages of a question set lists the game quest whose
// released version references it (content_refs[] of game content.published) and the competition config
// (competition_config.published): publish, a newer version without the reference, rollback, unpublish, a stale event
// replayed; cursor pages; tenant B does not see the tenant A item (404).
func TestExternalUsagesProjection(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	js := jetStream(ctx, t)
	for _, s := range []string{"game", "competition"} {
		if err := natsx.EnsureStreams(ctx, js, s, natsx.StreamOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	proj := command.ProjectExternalUsages{Store: write.RefRepo{}}
	for _, o := range []outbox.ConsumerOptions{
		consumer.ExternalUsagesGameOptions(consumer.ExternalUsagesGame{Project: proj}, c.uow, c.app, js),
		consumer.ExternalUsagesCompetitionOptions(consumer.ExternalUsagesCompetition{Project: proj}, c.uow, c.app, js),
	} {
		o.BackOff, o.MaxDeliver = []time.Duration{200 * time.Millisecond}, 3
		cons, err := outbox.NewConsumer(ctx, o)
		if err != nil {
			t.Fatal(err)
		}
		runCtx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() { defer close(done); _ = cons.Run(runCtx) }()
		t.Cleanup(func() { cancel(); <-done })
	}
	send := func(producer, consumerName, typ string, payload map[string]any, at time.Time) {
		t.Helper()
		w, err := outbox.NewWriter(producer, "test", nil)
		if err != nil {
			t.Fatal(err)
		}
		env, err := w.Envelope(ctx, outbox.Message{Type: typ, Subject: outbox.Subject{Type: "config", ID: uuid.NewString()}, Platform: true,
			OccurredAt: at, Payload: payload})
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(env)
		if _, err := js.Publish(ctx, natsx.EventSubject(producer, typ), raw); err != nil {
			t.Fatal(err)
		}
		waitFor(t, 15*time.Second, "processed "+typ, func() bool {
			return count(ctx, t, c.migrator, `SELECT count(*) FROM infra.processed_events WHERE consumer = $1 AND event_id = $2`,
				consumerName, env.EventID) == 1
		})
	}
	const gameC, compC = "learning.external_usages_game", "learning.external_usages_competition"

	qc := c.qbSetup(ctx, t)
	qid := c.approved(ctx, t, qlcmA, qc, nil)
	must(t, c.publishV(ctx, t, qlcmA, "question", qid, 1, nil, nil), http.StatusOK, "question v1")
	set := must(t, c.do(t, http.MethodPost, "/cms/learning/question-sets", qlcmA, idem(), setBody(qc, staticDef(c.versionID(ctx, t, qid, 1)))),
		http.StatusCreated, "set")
	setID := set.str("content_id")
	base := "/cms/learning/content/question_set/" + setID + "/usages"
	usages := func(q string) map[string]any {
		t.Helper()
		r := must(t, c.do(t, http.MethodGet, base+q, qlcmA, nil, nil), http.StatusOK, "usages")
		var out map[string]any
		if err := json.Unmarshal([]byte(r.raw), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	rows := func(m map[string]any) []any { return m["data"].([]any) }

	quest, qv1, qv2 := uuid.New(), uuid.New(), uuid.New()
	t0 := time.Now().UTC().Truncate(time.Second)
	gamePub := func(vid uuid.UUID, no int, refs []any, at time.Time) map[string]any {
		return map[string]any{"item_type": "quest", "item_id": quest, "from_version_id": nil, "to_version_id": vid, "to_version": no,
			"release_id": uuid.New(), "owner_scope": "platform", "tenant_id": nil, "scheduled": false, "published_by": uuid.New(),
			"released_at": at, "config_id": quest, "catalog": map[string]any{"title": map[string]any{"vi": "Nhiệm vụ đếm sao"}, "grade_levels": []int{2}},
			"content_refs": refs}
	}
	setRef := []any{map[string]any{"content_type": "question_set", "content_id": setID, "version": 1}}
	send("game", gameC, "content.published", gamePub(qv1, 1, setRef, t0), t0)
	cfg, cv := uuid.New(), uuid.New()
	send("competition", compC, "competition_config.published", map[string]any{"config_type": "tournament-templates", "config_id": cfg,
		"code": "giai-mua-xuan", "config_version_id": cv, "version": 1, "previous_version_id": nil, "action": "publish",
		"effective_from": t0.Add(time.Hour), "release_id": uuid.New(), "released_by": uuid.New(), "reason": nil,
		"content_refs": []any{map[string]any{"content_type": "question_set", "content_id": setID, "version": nil}}}, t0)
	all := rows(usages(""))
	if len(all) != 2 {
		t.Fatalf("usages after publish: %v", all)
	}
	byType := map[string]map[string]any{}
	for _, u := range all {
		m := u.(map[string]any)
		byType[m["ref_type"].(string)] = m
	}
	q, comp := byType["quest"], byType["competition"]
	if q == nil || q["ref_id"] != quest.String() || q["ref_version"] != float64(1) || q["ref_version_id"] != qv1.String() ||
		q["used_version"] != float64(1) || q["title"] != "Nhiệm vụ đếm sao" {
		t.Fatalf("quest usage: %v", q)
	}
	if comp == nil || comp["ref_id"] != cfg.String() || comp["title"] != "giai-mua-xuan" || comp["used_version"] != nil {
		t.Fatalf("competition usage: %v", comp)
	}
	// API_DESIGN §5: cursor pages of one row.
	p1 := usages("?limit=1")
	page1 := p1["page"].(map[string]any)
	if len(rows(p1)) != 1 || page1["has_more"] != true {
		t.Fatalf("page 1: %v", p1)
	}
	p2 := usages("?limit=1&cursor=" + url.QueryEscape(page1["next_cursor"].(string)))
	if len(rows(p2)) != 1 || p2["page"].(map[string]any)["has_more"] != false ||
		rows(p2)[0].(map[string]any)["ref_type"] == rows(p1)[0].(map[string]any)["ref_type"] {
		t.Fatalf("page 2: %v", p2)
	}
	// Tenant isolation: the tenant A item is not found for tenant B.
	if r := c.do(t, http.MethodGet, base, qlcmB, nil, nil); r.status != http.StatusNotFound {
		t.Fatalf("usages tenant B: %d", r.status)
	}
	// v2 of the quest drops the reference; the competition config is unpublished → no usage.
	send("game", gameC, "content.published", gamePub(qv2, 2, nil, t0.Add(time.Minute)), t0.Add(time.Minute))
	send("competition", compC, "competition_config.published", map[string]any{"config_type": "tournament-templates", "config_id": cfg,
		"code": "giai-mua-xuan", "config_version_id": nil, "version": nil, "previous_version_id": cv, "action": "unpublish",
		"effective_from": t0.Add(time.Minute), "release_id": uuid.New(), "released_by": uuid.New(), "reason": "Gỡ", "content_refs": []any{}},
		t0.Add(time.Minute))
	if all := rows(usages("")); len(all) != 0 {
		t.Fatalf("usages after v2 and unpublish: %v", all)
	}
	// Rollback to v1 (no content_refs in the event): the stored v1 references are listed again.
	send("game", gameC, "content.rolled_back", map[string]any{"item_type": "quest", "item_id": quest, "release_id": uuid.New(),
		"owner_scope": "platform", "tenant_id": nil, "from_version_id": qv2, "to_version_id": qv1, "to_version": 1, "reason": "Sửa lỗi",
		"released_by": uuid.New(), "released_at": t0.Add(2 * time.Minute)}, t0.Add(2*time.Minute))
	if all := rows(usages("")); len(all) != 1 || all[0].(map[string]any)["ref_version_id"] != qv1.String() {
		t.Fatalf("usages after rollback: %v", all)
	}
	// A stale event (v2 published at t0+1m) delivered again does not move the head back.
	send("game", gameC, "content.published", gamePub(qv2, 2, nil, t0.Add(time.Minute)), t0.Add(time.Minute))
	if all := rows(usages("")); len(all) != 1 {
		t.Fatalf("stale event moved the head: %v", all)
	}
	if n := count(ctx, t, c.migrator, `SELECT count(*) FROM content.external_usages WHERE ref_id = $1`, quest); n != 1 {
		t.Fatalf("stored quest references: %d", n)
	}
	// Unpublish of the quest → no usage.
	send("game", gameC, "content.unpublished", map[string]any{"item_type": "quest", "item_id": quest, "release_id": uuid.New(),
		"owner_scope": "platform", "tenant_id": nil, "from_version_id": qv1, "to_version_id": nil, "reason": "Gỡ",
		"released_by": uuid.New(), "released_at": t0.Add(3 * time.Minute)}, t0.Add(3*time.Minute))
	if all := rows(usages("")); len(all) != 0 {
		t.Fatalf("usages after quest unpublish: %v", all)
	}
	// learning_app reads the projection but never writes it.
	if _, err := c.app.ExecContext(ctx, `UPDATE content.external_usage_heads SET title = 'x'`); err == nil {
		t.Fatal("learning_app updated content.external_usage_heads")
	}
}
