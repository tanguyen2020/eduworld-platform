//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/cache"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/persistence"
	competitionhttp "github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/http"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
)

// TestF142BracketAnnotation covers F142-AC-24 (a void of a semifinal of a rewarded tournament changes neither the
// bracket nodes, the results nor the rewards; it appends a note on the node; the recomputes are not_applicable) and
// F142-AC-25 (the note is shown to the organizer and System Admin through the portal, never in the student bracket).
func TestF142BracketAnnotation(t *testing.T) {
	e := setupTrnWith(t, func(e *tenv, p *penv, s *httpx.Server) {
		repo := persistence.RankingStore{}
		iq := query.Integrity{Read: p.read, Reader: persistence.IntegrityRead{}, Rules: persistence.RankingRead{}, Game: &fakeGameComp{}, Now: p.clock.Now}
		ic := command.Integrity{UoW: p.uow, Repo: persistence.IntegrityStore{}, Ranking: repo, Boards: command.Boards{Store: cache.LeaderboardStore{C: e.vk},
			Repo: repo, Metrics: observability.Ranking{}, Now: p.clock.Now}, Events: p.parties.Events, Audit: p.parties.Audit, Present: iq,
			AfterCommit: entx.AfterCommit, Now: p.clock.Now}
		if err := competitionhttp.RegisterIntegrity(s, competitionhttp.IntegrityHandlers{Commands: ic, Queries: iq}); err != nil {
			t.Fatal(err)
		}
	})
	e.assignTpl(e.tenantA, tplSingleElim)
	kids := e.kidsOf(4, 3)
	tid, by := e.started(kids)
	admin := e.adminOf(e.tenantA, e.schoolA)
	semis := e.inMatch(tid)
	for _, n := range semis {
		e.accept(*n.match, by[*n.a], by[*n.b])
		e.completed(*n.match, by[*n.a], by[*n.b], true)
	}
	for _, n := range e.nodes(tid) {
		if n.round == 1 {
			if r := e.staff(admin, e.tenantA, http.MethodPost, "/competition/tournaments/"+tid+"/nodes/"+n.id+":confirm", "", nil); r.status != 200 {
				t.Fatalf("confirm: %d %s", r.status, r.raw)
			}
		}
	}
	e.clock.Add(5 * time.Minute)
	e.tick()
	f := e.inMatch(tid)[0]
	e.accept(*f.match, by[*f.a], by[*f.b])
	e.completed(*f.match, by[*f.a], by[*f.b], true)
	e.clock.Add(10*time.Minute + time.Second)
	e.tick()
	if s := e.tstatus(tid); s != "rewarded" {
		t.Fatalf("tournament: %s", s)
	}
	// The semifinal has its verified result (the battle engine records it with the match row completed).
	semi := semis[0]
	match := uuid.MustParse(*semi.match)
	e.exec(`UPDATE competition.matches SET status = 'completed', ended_at = $2, end_reason = 'finished' WHERE match_id = $1`, match, e.clock.Now())
	e.exec(`INSERT INTO competition.match_results (match_id, status, end_reason, winner_team, rated, rule_version_id, summary, verified_at,
		recorded_by, tenant_ids, completed_event_id) VALUES ($1, 'completed', 'finished', 0, false, $2, '{}', $3, 'test', $4, $5)
		ON CONFLICT (match_id) DO NOTHING`, match, battleRulesetID, e.clock.Now(), "{"+e.tenantA.String()+"}", uuid.New())
	nodesBefore := nodeDump(e.nodes(tid))
	results := e.count(`SELECT count(*) FROM competition.tournament_results WHERE tournament_id = $1`, tid)
	rewards := e.count(`SELECT count(*) FROM competition.tournament_rewards WHERE tournament_id = $1`, tid)
	ledger := e.count(`SELECT count(*) FROM competition.competition_point_ledger WHERE source_type = 'tournament' AND source_id = $1`, tid)

	sa := func() string {
		sub := "kc-platform-" + uuid.NewString()
		e.res.Set(sub, authztest.Platform("system_admin").PrincipalData)
		return e.idp.Token(sub, httpxtest.PortalClient, time.Now())
	}
	sa1, sa2 := sa(), sa()
	h := func(idem string) map[string]string {
		return map[string]string{"X-Tenant-Id": e.tenantA.String(), "Idempotency-Key": idem}
	}
	cr := e.do(http.MethodPost, "/game-admin/match-voids", sa1, h(key()), voidBody(match), "")
	if cr.status != http.StatusAccepted || cr.str("tournament_node_id") != semi.id {
		t.Fatalf("propose: %d %s", cr.status, cr.raw)
	}
	ap := e.do(http.MethodPost, "/game-admin/match-voids/"+cr.str("void_id")+":approve", sa2, h(key()), nil, "")
	if ap.status != http.StatusOK {
		t.Fatalf("approve: %d %s", ap.status, ap.raw)
	}
	eff, _ := ap.body["effects"].(map[string]any)
	if eff == nil || eff["bracket_annotated"] != true {
		t.Fatalf("effects: %s", ap.raw)
	}
	if rc, _ := eff["rating_recomputes"].([]any); len(rc) != 2 || rc[0].(map[string]any)["status"] != "not_applicable" {
		t.Fatalf("recomputes of a tournament match: %v", eff["rating_recomputes"])
	}
	if nodeDump(e.nodes(tid)) != nodesBefore {
		t.Fatal("the void changed the bracket nodes")
	}
	if e.count(`SELECT count(*) FROM competition.tournament_results WHERE tournament_id = $1`, tid) != results ||
		e.count(`SELECT count(*) FROM competition.tournament_rewards WHERE tournament_id = $1`, tid) != rewards ||
		e.count(`SELECT count(*) FROM competition.competition_point_ledger WHERE source_type = 'tournament' AND source_id = $1`, tid) != ledger ||
		e.tstatus(tid) != "rewarded" {
		t.Fatal("the void changed the results or rewards of the tournament")
	}
	if n := e.count(`SELECT count(*) FROM competition.bracket_node_annotations WHERE node_id = $1`, semi.id); n != 1 {
		t.Fatalf("annotations: %d", n)
	}
	// Organizer view (portal): the note on the node; student view: no annotations at all.
	org := e.staff(admin, e.tenantA, http.MethodGet, "/competition/tournaments/"+tid+"/bracket", "", nil)
	found := false
	nodes, _ := org.body["nodes"].([]any)
	for _, n := range nodes {
		nm := n.(map[string]any)
		notes, ok := nm["annotations"].([]any)
		if !ok {
			t.Fatalf("organizer node without annotations[]: %v", nm)
		}
		if nm["node_id"] == semi.id {
			found = len(notes) == 1 && notes[0].(map[string]any)["kind"] == "match_voided" &&
				notes[0].(map[string]any)["reason_code"] == "answer_timing"
		}
	}
	if org.status != http.StatusOK || !found {
		t.Fatalf("organizer bracket: %d %s", org.status, org.raw)
	}
	stu := e.call(kids[0], http.MethodGet, "/competition/tournaments/"+tid+"/bracket", "", nil)
	if stu.status != http.StatusOK {
		t.Fatalf("student bracket: %d %s", stu.status, stu.raw)
	}
	snodes, _ := stu.body["nodes"].([]any)
	for _, n := range snodes {
		if _, ok := n.(map[string]any)["annotations"]; ok {
			t.Fatalf("annotations in the student bracket: %s", stu.raw)
		}
	}
}

// nodeDump renders the bracket nodes with the pointer fields dereferenced (fmt.Sprint would print addresses).
func nodeDump(ns []nodeRow) string {
	v := func(p *string) string {
		if p == nil {
			return "-"
		}
		return *p
	}
	out := ""
	for _, n := range ns {
		out += fmt.Sprintf("%s/%s/%s/%s/%s/%s/%d/%d/%s;", n.id, n.status, v(n.a), v(n.b), v(n.winner), v(n.match), n.round, n.position, n.bracket)
	}
	return out
}
