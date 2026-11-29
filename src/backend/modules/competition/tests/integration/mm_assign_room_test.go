//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/valkey-io/valkey-go"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/battlehost"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/cache"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/persistence"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/natscmd"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
	rt "github.com/tanguyen2020/eduworld-platform/src/backend/pkg/realtime"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

const msgMatchAssigned = "matchmaking.match.assigned"

// assignProbe is a TEST DOUBLE of port.PartyRealtime (R17): it records every push like pushRec and, the moment
// matchmaking.match.assigned is pushed, sends battle.state.request for each recipient through the NATS handler of the
// gateway route — what the game client does on that message (F109 T048) — and records the reply.
type assignProbe struct {
	rec  *pushRec
	host *battlehost.Host

	mu      sync.Mutex
	kids    map[uuid.UUID]kid
	replies map[uuid.UUID][]rt.Reply // per student
}

func (p *assignProbe) add(ks ...kid) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, k := range ks {
		p.kids[k.id] = k
	}
}

func (p *assignProbe) Send(ctx context.Context, to []uuid.UUID, typ string, payload any) error {
	if err := p.rec.Send(ctx, to, typ, payload); err != nil || typ != msgMatchAssigned {
		return err
	}
	b, _ := json.Marshal(payload)
	var m struct {
		MatchID string `json:"match_id"`
	}
	_ = json.Unmarshal(b, &m)
	for _, id := range to {
		p.mu.Lock()
		k := p.kids[id]
		p.mu.Unlock()
		r := natscmd.BattleState(p.host, nil)(context.Background(), caller(k, uuid.New()), json.RawMessage(fmt.Sprintf(`{"match_id":%q}`, m.MatchID)))
		p.mu.Lock()
		p.replies[id] = append(p.replies[id], r)
		p.mu.Unlock()
	}
	return nil
}

// enteredAtOnce fails unless every student got matchmaking.match.assigned once and its immediate battle.state.request
// was accepted (snapshot + room output) — never MATCH_NOT_ACTIVE.
func (p *assignProbe) enteredAtOnce(t *testing.T, match string, ks ...kid) {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, k := range ks {
		rs := p.replies[k.id]
		if len(rs) != 1 {
			t.Fatalf("%s: %d state requests on match.assigned", k.nickname, len(rs))
		}
		if !rs[0].OK || len(rs[0].Subscribe) != 1 || rs[0].Subscribe[0] != rt.RoomOutChannel(match) {
			t.Fatalf("%s: battle.state.request right after match.assigned refused: %+v %+v", k.nickname, rs[0], rs[0].Problem)
		}
	}
}

// aenv is the matchmaking environment with a real room host of the battle engine (one core-api replica: Valkey leases
// and checkpoints, NATS) wired as Matchmaking.Rooms, the learning facade faked (fakePlans).
type aenv struct {
	*menv
	probe *assignProbe
	host  *battlehost.Host
	plans *fakePlans
}

func setupAssign(t *testing.T) *aenv {
	t.Helper()
	a := &aenv{plans: &fakePlans{}, probe: &assignProbe{kids: map[uuid.UUID]kid{}, replies: map[uuid.UUID][]rt.Reply{}}}
	_, url := testkit.StartNATS(context.Background(), t)
	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	a.menv = setupMM(t, mmOpts{
		realtime: func(e *penv) port.PartyRealtime {
			a.probe.rec = e.push
			return a.probe
		},
		rooms: func(e *penv, vk valkey.Client) port.MatchRooms {
			w, err := outbox.NewWriter("competition", "core", nil)
			if err != nil {
				t.Fatal(err)
			}
			battles := command.Battles{UoW: e.uow, Repo: persistence.Battle{}, Plans: a.plans, Cards: persistence.PartyDirectory{},
				Events: persistence.Publisher{W: w}, Audit: persistence.Auditor{R: e.rec}, Metrics: observability.Battle{}, Now: e.clock.Now,
				Instance: "core-api-test"}
			a.host = battlehost.New(battlehost.Config{InstanceID: "core-api-test", TickHz: 20, LeaseTTL: 10 * time.Second, LeaseEvery: 300 * time.Millisecond,
				WatchEvery: 300 * time.Millisecond, CheckpointEvery: time.Second, OpTimeout: 3 * time.Second}, nc, cache.BattleStore{C: vk}, &recOut{},
				battles, e.clock.Now)
			a.probe.host = a.host
			return a.host
		},
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = a.host.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
	})
	time.Sleep(100 * time.Millisecond) // subscriptions in place
	return a
}

// T048 (F105/F109, owner "chốt hết" 2026-11-29) — the room of a match opens before matchmaking.match.assigned is
// pushed: a client that sends battle.state.request the moment it hears of the match (proposal accepted by both, bot
// match, friend duel, grade challenge room) is let in, never MATCH_NOT_ACTIVE. The consumer competition.battle_open
// that opens the room again on match.created changes nothing (one question plan, the room hosted once).
func TestMatchAssignedAfterRoomOpen(t *testing.T) {
	a := setupAssign(t)

	// Proposal (battle_1v1): both accept; the second accept creates the match.
	an := a.kid(a.tenantA, a.schoolA, 3)
	binh := a.kid(a.tenantA, a.schoolA, 3)
	a.probe.add(an, binh)
	a.ticket(an, http.StatusCreated, nil)
	a.clock.Add(time.Second)
	a.ticket(binh, http.StatusCreated, nil)
	a.clock.Add(time.Second)
	if n := a.tick(); n != 1 {
		t.Fatalf("one proposal expected, %d", n)
	}
	pid := a.mustProposal(an)
	a.acceptProposal(an, pid, http.StatusNoContent)
	a.acceptProposal(binh, pid, http.StatusNoContent)
	a.probe.enteredAtOnce(t, pid, an, binh)
	// The consumer competition.battle_open (match.created) opens it again: nothing changes.
	if err := a.host.Open(context.Background(), uuid.MustParse(pid), a.tenantA); err != nil {
		t.Fatalf("second open: %v", err)
	}
	a.plans.mu.Lock()
	creates := len(a.plans.creates)
	a.plans.mu.Unlock()
	if creates != 1 || len(a.host.Hosted()) != 1 {
		t.Fatalf("second open: %d plans, %d rooms", creates, len(a.host.Hosted()))
	}

	// Bot match: past mm_bot_after the solo ticket starts a bot match.
	chi := a.kid(a.tenantA, a.schoolA, 3)
	a.probe.add(chi)
	a.setOnline(chi)
	ta := a.ticket(chi, http.StatusCreated, nil).str("ticket_id")
	a.clock.Add(91 * time.Second)
	a.sweep()
	bot := a.call(chi, http.MethodPost, "/competition/matchmaking/tickets/"+ta+":bot-match", key(), nil)
	if bot.status != http.StatusCreated {
		t.Fatalf("bot match %d %s", bot.status, bot.raw)
	}
	a.probe.enteredAtOnce(t, bot.str("match_id"), chi)

	// Friend duel: the opponent accepts.
	dung := a.kid(a.tenantA, a.schoolA, 3)
	em := a.kid(a.tenantA, a.schoolA, 3)
	a.probe.add(dung, em)
	a.setOnline(dung, em)
	a.friends(dung, em)
	d := a.call(dung, http.MethodPost, "/competition/duels", key(), map[string]any{"opponent_id": em.id, "subject_id": a.subject})
	if d.status != http.StatusCreated {
		t.Fatalf("duel %d %s", d.status, d.raw)
	}
	acc := a.call(em, http.MethodPost, "/competition/duels/"+d.str("duel_id")+":accept", key(), nil)
	if acc.status != http.StatusOK {
		t.Fatalf("duel accept %d %s", acc.status, acc.raw)
	}
	a.probe.enteredAtOnce(t, acc.str("match_id"), dung, em)

	// Grade challenge room (F107): the Timed Quiz match created in the transaction of the challenge.
	g1 := a.kid(a.tenantA, a.schoolA, 3)
	g2 := a.kid(a.tenantA, a.schoolA, 3)
	a.probe.add(g1, g2)
	sc, err := authz.EventScope(a.tenantA)
	if err != nil {
		t.Fatal(err)
	}
	room := uuid.New()
	if err := a.uow.InTenantTx(jobCtx(), sc, func(ctx context.Context) error {
		return a.mm.CreateChallengeMatch(ctx, command.ChallengeMatchInput{MatchID: room, Tenant: a.tenantA, School: a.schoolA,
			SubjectID: a.subject, Grade: 3, Students: []uuid.UUID{g1.id, g2.id}})
	}); err != nil {
		t.Fatalf("challenge match: %v", err)
	}
	a.probe.enteredAtOnce(t, room.String(), g1, g2)
}
