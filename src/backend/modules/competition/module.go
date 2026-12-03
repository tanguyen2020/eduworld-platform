// Package competition is the composition entry of module competition (ADR-0074 §1).
// cmd/<binary> may only call Register, Facade and Wire; everything else lives in internal/.
package competition

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/battlehost"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/cache"
	hubconfig "github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/config"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/configschema"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/modules"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/persistence"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/realtime"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/roomhost"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/facade"
	competitionhttp "github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/http"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/job"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/natscmd"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/subscriber"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/migrations"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/health"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/module"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
	rt "github.com/tanguyen2020/eduworld-platform/src/backend/pkg/realtime"

	_ "github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/ent/runtime" // ent mixin hooks and interceptors (R27)
)

// Name is the module name used for its database (eduworld_competition), env prefix and checks.
const Name = "competition"

// Imports are the facades module competition calls: moderateDisplayText of module chat (party names, F100-AC-05) and
// the party activities of module game (quest/boss sessions, F101 research R1). Chat nil (module chat implements it with
// F116): every typed name falls back to the generated default name. Game nil (module game implements it with F103):
// quest and boss are not offered and answer 503 UNAVAILABLE; explore needs no facade.
type Imports struct {
	Chat modules.ChatModeration
	Game modules.GameActivities
	// Learning is the question plans of module learning for the battle engine (F105): nil → every new match aborts
	// with plan_failure (no question can be served).
	Learning modules.LearningPlans
	// ChatScreen is screenText of module chat (F107: names of grade challenges and school tournaments, R15): nil → every
	// challenge creation answers 503 UNAVAILABLE (never fail-open).
	ChatScreen modules.ChatScreening
	// GameCompensation is getMatchVoidCompensation of module game (F142: the compensation shown by getMatchVoid): nil →
	// game_compensation unavailable, the rest of the void still renders.
	GameCompensation modules.GameCompensations
}

// Facade is the part of the competition facade (api.StrictServerInterface, specs/openapi/modules/competition.internal.v1.yaml)
// implemented in this release: the student lifecycle and user merge operations of the identity sagas (F100 T042, OQ
// F016-2, F045-3), the template assignments (F107) and the trash of the templates (listTrash, restoreTrashItem — F057).
// Clone (executeTenantCloneStep) is not implemented: the identity gateway answers 503 UNAVAILABLE for it, never a silent
// success.
type Facade interface {
	// listOutboxEventIds / listProcessedEventIds (worker reconcile, F134).
	ListOutboxEventIds(ctx context.Context, req api.ListOutboxEventIdsRequestObject) (api.ListOutboxEventIdsResponseObject, error)
	ListProcessedEventIds(ctx context.Context, req api.ListProcessedEventIdsRequestObject) (api.ListProcessedEventIdsResponseObject, error)
	CleanupStudentData(ctx context.Context, req api.CleanupStudentDataRequestObject) (api.CleanupStudentDataResponseObject, error)
	RestoreStudentData(ctx context.Context, req api.RestoreStudentDataRequestObject) (api.RestoreStudentDataResponseObject, error)
	AnonymizeUserData(ctx context.Context, req api.AnonymizeUserDataRequestObject) (api.AnonymizeUserDataResponseObject, error)
	MergeUserData(ctx context.Context, req api.MergeUserDataRequestObject) (api.MergeUserDataResponseObject, error)
	// GetHubPosition is called by module game (F071 T049) to check the interaction distance of a discovery.
	GetHubPosition(ctx context.Context, req api.GetHubPositionRequestObject) (api.GetHubPositionResponseObject, error)
	// ApplyTenantAssignments, RevokeTenantAssignments and ListResourceAssignments assign the tournament and challenge
	// templates to tenants (saga F045 of module identity, F107-AC-29).
	ApplyTenantAssignments(ctx context.Context, req api.ApplyTenantAssignmentsRequestObject) (api.ApplyTenantAssignmentsResponseObject, error)
	RevokeTenantAssignments(ctx context.Context, req api.RevokeTenantAssignmentsRequestObject) (api.RevokeTenantAssignmentsResponseObject, error)
	ListResourceAssignments(ctx context.Context, req api.ListResourceAssignmentsRequestObject) (api.ListResourceAssignmentsResponseObject, error)
	// ListTrash and RestoreTrashItem serve the trash of the tournament and challenge templates (module identity, ADR-0028).
	ListTrash(ctx context.Context, req api.ListTrashRequestObject) (api.ListTrashResponseObject, error)
	RestoreTrashItem(ctx context.Context, req api.RestoreTrashItemRequestObject) (api.RestoreTrashItemResponseObject, error)
}

// Module is the registered module.
type Module struct {
	moderator *modules.LateModerator
	screener  *modules.LateScreener
	game      *modules.LateGame
	gameComp  *modules.LateGameCompensation
	learning  *modules.LateLearning
	deadlines modules.LearningDeadlines
	facade    Facade
}

// Facade returns the in-process facade of module competition (nil in a binary that does not load its use cases).
func (m *Module) Facade() Facade { return m.facade }

// Wire connects the facades of other modules (in process, pkg/modcall).
func (m *Module) Wire(in Imports) {
	if m.moderator != nil {
		m.moderator.Set(in.Chat)
	}
	if m.screener != nil {
		m.screener.Set(in.ChatScreen)
	}
	if m.game != nil {
		m.game.Set(in.Game)
	}
	if m.gameComp != nil {
		m.gameComp.Set(in.GameCompensation)
	}
	if m.learning != nil {
		m.learning.Set(in.Learning, m.deadlines)
	}
}

// Register wires the module into the running binary: health checks everywhere; in core-api the room host of the hub
// instances, the NATS commands hub.instance.join / hub.player.emote of the realtime gateway (F091), the party routes and
// the party presence store (F100); in worker events the outbox relay and the consumers competition.projection_identity,
// competition.projection_game, competition.projection_social (relation events of module chat, F095),
// competition.hub_access_revoked, competition.party_safety_chat and competition.party_safety_identity (F100); in worker
// jobs close-idle-hub-instances and party-invitation-expiry.
func Register(r *module.Registry) (*Module, error) {
	db, err := r.Database(Name)
	if err != nil {
		return nil, fmt.Errorf("competition: open database: %w", err)
	}
	r.Health().Register("db:"+Name, health.Readiness, health.PostgresCheck(db))
	r.Health().Register("atlas:"+Name, health.Readiness, health.AtlasRevisionCheck(db, migrations.Latest()))
	m := &Module{moderator: &modules.LateModerator{}, screener: &modules.LateScreener{}, game: &modules.LateGame{}, gameComp: &modules.LateGameCompensation{}, learning: &modules.LateLearning{}}
	if !r.ServesHTTP() && !r.RunsEvents() && !r.RunsJobs() && !r.Reconciles() {
		return m, nil
	}
	core, err := r.Core(Name)
	if err != nil {
		return nil, fmt.Errorf("competition: %w", err)
	}
	vk, err := r.Valkey()
	if err != nil {
		return nil, fmt.Errorf("competition: %w", err)
	}
	cfg, err := hubconfig.HubFrom(r.Config())
	if err != nil {
		return nil, fmt.Errorf("competition: %w", err)
	}
	partyCfg, err := hubconfig.PartyFrom(r.Config())
	if err != nil {
		return nil, fmt.Errorf("competition: %w", err)
	}
	lobbyCfg, err := hubconfig.LobbyFrom(r.Config())
	if err != nil {
		return nil, fmt.Errorf("competition: %w", err)
	}
	observability.Register(r.Metrics())
	observability.RegisterParty(r.Metrics())
	observability.RegisterLobby(r.Metrics())
	observability.RegisterMatchmaking(r.Metrics())
	mmCfg, err := hubconfig.MatchmakingFrom(r.Config())
	if err != nil {
		return nil, fmt.Errorf("competition: %w", err)
	}
	reg := cache.HubRegistry{C: vk}
	pub := rt.Publisher{C: vk}
	host := roomhost.New(roomhost.Config{InstanceID: cfg.InstanceID, TickHz: cfg.TickHz, Grace: cfg.Grace, IdleClose: cfg.IdleClose,
		Silence: cfg.Silence, EmoteRate: cfg.EmoteRate, LeaseTTL: cfg.LeaseTTL, LeaseEvery: cfg.LeaseEvery, WatchEvery: cfg.WatchEvery,
		ClientOnly: !r.ServesHTTP()}, r.NATS(), reg, pub, nil, nil, nil)
	hub := command.Hub{UoW: core.UoW, Directory: persistence.Directory{}, Store: persistence.Store{}, Registry: reg, Rooms: host,
		Presence: realtime.Presence{P: pub}, Audit: persistence.Auditor{R: core.Recorder}, Metrics: observability.Hub{},
		Config:     command.HubConfig{Capacity: cfg.Capacity, TickHz: cfg.TickHz, Grace: cfg.Grace, IdleClose: cfg.IdleClose, EmoteRate: cfg.EmoteRate},
		PartyRooms: persistence.Activities{}}
	host.SetApp(hub, hub.LoadArea)

	presence := cache.PartyPresence{C: vk, TTL: partyCfg.PresenceTTL}
	lobbies := cache.LobbyStore{C: vk}
	parties := command.Parties{UoW: core.UoW, AfterCommit: entx.AfterCommit, Repo: persistence.Parties{}, Directory: persistence.PartyDirectory{},
		Events: persistence.Publisher{W: core.Writer}, Audit: persistence.Auditor{R: core.Recorder}, Moderator: m.moderator,
		Presence: presence, Realtime: realtime.PartyPublisher{P: pub}, Cache: cache.PartyState{C: vk}, Metrics: observability.Party{},
		Config: partyCfg.UseCase,
		Lobby:  lobbies, Activities: persistence.Activities{}, Areas: persistence.Areas{}, Game: m.game, Statuses: presence,
		LobbyMetrics: observability.Lobby{}, LobbyConfig: lobbyCfg, Sweeps: persistence.Sweeps{}, Locks: lobbies}

	// F104 — matchmaking (tickets and proposals in Valkey, matches and duels in PostgreSQL).
	mmStore := cache.MatchmakingStore{C: vk}
	matchmaking := command.Matchmaking{UoW: core.UoW, AfterCommit: entx.AfterCommit, Repo: persistence.Matchmaking{},
		Directory: persistence.PartyDirectory{}, Parties: persistence.Parties{}, Events: persistence.Publisher{W: core.Writer},
		Audit: persistence.Auditor{R: core.Recorder}, Store: mmStore, Realtime: realtime.PartyPublisher{P: pub}, Presence: presence,
		Metrics: observability.Matchmaking{}, Settings: mmCfg.Settings, Configs: command.NewConfigCache(mmCfg.Settings.ConfigTTL),
		Tracker: command.NewTicketTracker(), Ratings: persistence.RatingReader{}}

	// F106 — Game Ratings, Competition Points, leaderboards (ledgers in PostgreSQL, open periods in Valkey) and seasons.
	observability.RegisterRanking(r.Metrics())
	boardStore := cache.LeaderboardStore{C: vk}
	rankRepo := persistence.RankingStore{}
	ranks := command.Ranking{Repo: rankRepo, Boards: command.Boards{Store: boardStore, Repo: rankRepo, Metrics: observability.Ranking{}},
		Events: persistence.Publisher{W: core.Writer}, Push: realtime.PartyPublisher{P: pub}, Metrics: observability.Ranking{},
		AfterCommit: entx.AfterCommit, Voids: persistence.IntegrityStore{}}
	boards := command.Leaderboards{UoW: core.UoW, Repo: rankRepo, Ranking: rankRepo, Seasons: rankRepo, Store: boardStore,
		Events: persistence.Publisher{W: core.Writer}, Audit: persistence.Auditor{R: core.Recorder}, Metrics: observability.Ranking{}}
	seasons := command.Seasons{UoW: core.UoW, Repo: rankRepo, Ranking: rankRepo, Events: persistence.Publisher{W: core.Writer},
		Audit: persistence.Auditor{R: core.Recorder}}

	// F105 — battle engine: match rooms hosted by core-api (lease + checkpoint in Valkey), results in PostgreSQL.
	btCfg, err := hubconfig.BattleFrom(r.Config())
	if err != nil {
		return nil, fmt.Errorf("competition: %w", err)
	}
	observability.RegisterBattle(r.Metrics())
	m.deadlines = modules.LearningDeadlines{Plan: btCfg.PlanDeadline, Score: btCfg.ScoreDeadline}
	battles := command.Battles{UoW: core.UoW, Repo: persistence.Battle{}, Plans: m.learning, Cards: persistence.PartyDirectory{},
		Events: persistence.Publisher{W: core.Writer}, Audit: persistence.Auditor{R: core.Recorder}, Metrics: observability.Battle{},
		Instance: btCfg.InstanceID}
	// F142 — integrity review and void of match results (Game Operations Console, platform only), recompute of the rating
	// chains (consumer competition.match_void_effects, job rating-recompute-retry).
	observability.RegisterIntegrity(r.Metrics())
	integrityQueries := query.Integrity{Read: core.ReadSession, Reader: persistence.IntegrityRead{}, Rules: persistence.RankingRead{},
		Game: m.gameComp}
	integrityCmds := command.Integrity{UoW: core.UoW, Repo: persistence.IntegrityStore{}, Ranking: rankRepo,
		Boards: command.Boards{Store: boardStore, Repo: rankRepo, Metrics: observability.Ranking{}}, Events: persistence.Publisher{W: core.Writer},
		Audit: persistence.Auditor{R: core.Recorder}, Metrics: observability.Integrity{}, Present: integrityQueries, AfterCommit: entx.AfterCommit}
	recompute := command.Recompute{UoW: core.UoW, Repo: persistence.IntegrityStore{}, Ranking: rankRepo,
		Boards: command.Boards{Store: boardStore, Repo: rankRepo, Metrics: observability.Ranking{}}, Events: persistence.Publisher{W: core.Writer},
		Audit: persistence.Auditor{R: core.Recorder}, Push: realtime.PartyPublisher{P: pub}, Metrics: observability.Integrity{},
		AfterCommit: entx.AfterCommit}
	battles.Reviews = integrityCmds
	battleHost := battlehost.New(battlehost.Config{InstanceID: btCfg.InstanceID, TickHz: btCfg.TickHz, CheckpointEvery: btCfg.Checkpoint,
		ClientOnly: !r.ServesHTTP()}, r.NATS(), cache.BattleStore{C: vk}, realtime.BattleOutput{P: pub}, battles, nil)
	// The room of a new match opens before matchmaking.match.assigned (F105/F109 2026-11-29): here on core-api, through
	// NATS on the worker (matchmaker job); competition.battle_open stays the fallback on match.created.
	matchmaking.Rooms = battleHost

	// F107 — grade challenges, school tournaments and brackets (PostgreSQL), the template assignments of the identity saga.
	trnCfg, err := hubconfig.TournamentFrom(r.Config())
	if err != nil {
		return nil, fmt.Errorf("competition: %w", err)
	}
	observability.RegisterTournament(r.Metrics())
	tournaments := command.Tournaments{UoW: core.UoW, AfterCommit: entx.AfterCommit, Repo: persistence.TournamentStore{},
		Events: persistence.Publisher{W: core.Writer}, Audit: persistence.Auditor{R: core.Recorder}, Screener: m.screener, Matches: matchmaking,
		Ratings: persistence.RatingReader{}, Rules: rankRepo, Points: rankRepo, Push: realtime.PartyPublisher{P: pub},
		Cards: persistence.PartyDirectory{}, Metrics: observability.Tournament{}, Timers: trnCfg.Timers}
	assignments := command.TemplateAssignments{UoW: core.UoW, Repo: persistence.TournamentStore{}, Audit: persistence.Auditor{R: core.Recorder}}
	assignList := query.Assignments{Read: core.ReadSession, Reader: persistence.TournamentStore{}}

	// F108 — competition configurations of the Game Operations Console (/game-admin/*, platform only) and their apply.
	observability.RegisterGameConfig(r.Metrics())
	configs := command.GameConfigs{UoW: core.UoW, Store: persistence.GameConfigStore{}, Schemas: configschema.Validator{},
		Events: persistence.Publisher{W: core.Writer}, Audit: persistence.Auditor{R: core.Recorder}, Metrics: observability.GameConfig{}}
	configQueries := query.GameConfigs{Read: core.ReadSession, Reader: persistence.GameConfigStore{}}
	configApply := command.ConfigApply{UoW: core.UoW, Store: persistence.GameConfigStore{}, Boards: boards}

	if r.ServesHTTP() {
		h := competitionhttp.Handlers{Commands: parties, Queries: query.Parties{Read: core.ReadSession, Reader: persistence.Parties{},
			Presence: presence, Lobby: lobbies, LobbyReader: persistence.LobbyRead{}, Game: m.game, PrivateCapacity: lobbyCfg.PrivateCapacity},
			Matchmaking: matchmaking, MatchmakingQueries: query.Matchmaking{Read: core.ReadSession, Reader: persistence.Matchmaking{}, Store: mmStore},
			Battles:     query.Battles{Read: core.ReadSession, Reader: persistence.BattleRead{}, Plans: m.learning},
			Rankings:    query.Rankings{Read: core.ReadSession, Reader: persistence.RankingRead{}, Store: boardStore},
			Tournaments: tournaments, TournamentQueries: query.Tournaments{Read: core.ReadSession, Reader: persistence.TournamentRead{},
				Annotations: persistence.IntegrityRead{}}}
		admin := competitionhttp.GameAdminHandlers{Commands: configs, Queries: configQueries}
		integrityHTTP := competitionhttp.IntegrityHandlers{Commands: integrityCmds, Queries: integrityQueries}
		r.HTTP(Name, func(s *httpx.Server) error {
			if err := competitionhttp.Register(s, h); err != nil {
				return err
			}
			if err := competitionhttp.RegisterGameAdmin(s, admin); err != nil {
				return err
			}
			return competitionhttp.RegisterIntegrity(s, integrityHTTP)
		})
	}
	// Room host, realtime commands (F091 US1, US2) and the party presence store (F100): core-api.
	if nc := r.NATS(); nc != nil && r.ServesHTTP() {
		r.Go("competition.roomhost", host.Run)
		r.Go("competition.cmd.hub_instance_join", func(ctx context.Context) error {
			return rt.ServeCommand(ctx, nc, natscmd.Module, natscmd.TypeInstanceJoin, natscmd.InstanceJoin(hub), 0)
		})
		r.Go("competition.cmd.hub_player_emote", func(ctx context.Context) error {
			return rt.ServeCommand(ctx, nc, natscmd.Module, natscmd.TypePlayerEmote, natscmd.PlayerEmote(hub), 0)
		})
		r.Go("competition.party_presence", func(ctx context.Context) error { return subscriber.PartyPresence(ctx, nc, presence) })
		// Party Lobby (F101) and matchmaking (F104) commands of the realtime gateway: the same use cases as REST.
		for typ, h := range map[string]rt.CommandHandler{natscmd.TypeReadySet: natscmd.ReadySet(parties),
			natscmd.TypeActivitySelect: natscmd.ActivitySelect(parties), natscmd.TypeSessionStart: natscmd.SessionStart(parties),
			natscmd.TypeTicketCancel: natscmd.TicketCancel(matchmaking), natscmd.TypeProposalAccept: natscmd.ProposalAccept(matchmaking),
			natscmd.TypeProposalDecline: natscmd.ProposalDecline(matchmaking)} {
			r.Go("competition.cmd."+typ, func(ctx context.Context) error { return rt.ServeCommand(ctx, nc, natscmd.Module, typ, h, 0) })
		}
		// Match rooms (F105): the battle room host and the battle/co-op commands of the realtime gateway.
		r.Go("competition.battlehost", battleHost.Run)
		bm := observability.Battle{}
		for typ, h := range map[string]rt.CommandHandler{natscmd.TypeBattleAnswer: natscmd.BattleAnswer(battleHost, bm),
			natscmd.TypeBattleState: natscmd.BattleState(battleHost, bm), natscmd.TypeCoopAnswer: natscmd.CoopAnswer(battleHost, bm),
			natscmd.TypeCoopAction: natscmd.CoopAction(battleHost, bm)} {
			r.Go("competition.cmd."+typ, func(ctx context.Context) error { return rt.ServeCommand(ctx, nc, natscmd.Module, typ, h, 0) })
		}
	}

	// Outbox relay (worker events): EVT_COMPETITION (party.*, audit.recorded).
	if err := r.Relay(Name); err != nil {
		return nil, fmt.Errorf("competition: %w", err)
	}
	projection := command.Projection{Refs: persistence.Refs{}}
	r.Consumer("competition.projection_identity", func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.IdentityProjectionOptions(consumer.IdentityProjection{P: projection}, core.UoW, core.App, js)
	})
	r.Consumer("competition.projection_game", func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.GameProjectionOptions(consumer.GameProjection{P: projection, Hub: hub}, core.UoW, core.App, js)
	})
	// F091 T035: the world areas and unlocks of module game (ref.world_areas, ref.area_unlocks).
	r.Consumer(messaging.ProjectionWorldName, func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.WorldProjectionOptions(consumer.WorldProjection{P: command.WorldProjection{Refs: persistence.WorldRefs{}}}, core.UoW, core.App, js)
	})
	r.Consumer("competition.projection_social", func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.SocialProjectionOptions(consumer.SocialProjection{P: projection}, core.UoW, core.App, js)
	})
	r.Consumer("competition.hub_access_revoked", func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.HubAccessRevokedOptions(consumer.HubAccessRevoked{Hub: hub}, core.UoW, core.App, js)
	})
	m.facade = facade.Facade{Ops: r.ReconcileSource(Name), Lifecycle: command.PartyLifecycle{Parties: parties}, Hub: &query.HubPosition{Rooms: reg, Positions: reg},
		Assign: &assignments, AssignList: &assignList, Idempotency: core.Idempotency,
		TrashList: &query.Trash{Read: core.ReadSession, Reader: persistence.TrashStore{}},
		TrashRestore: &command.RestoreTrash{UoW: core.UoW, Store: persistence.TrashStore{}, Events: persistence.Publisher{W: core.Writer},
			Audit: persistence.Auditor{R: core.Recorder}}}
	safety := command.PartySafety{Parties: parties, Sanctions: persistence.Sanctions{}}
	r.Consumer("competition.party_safety_chat", func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.PartySafetyChatOptions(consumer.PartySafetyChat{S: safety}, core.UoW, core.App, js)
	})
	r.Consumer("competition.party_safety_identity", func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.PartySafetyIdentityOptions(consumer.PartySafetyIdentity{S: safety}, core.UoW, core.App, js)
	})
	r.Consumer("competition.party_activity_end", func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.PartyActivityEndOptions(consumer.PartyActivityEnd{H: parties}, core.UoW, core.App, js)
	})
	r.Job(Name, job.CloseIdleHubInstances, job.CloseIdleInterval, module.JobFunc(job.CloseIdleHubInstancesJob(hub)))
	expire := func(ctx context.Context, batch int) (int, error) {
		return parties.ExpireInvitations(ctx, persistence.Expiry{}, batch)
	}
	r.Job(Name, job.PartyInvitationExpiry, partyCfg.ExpiryInterval, module.JobFunc(job.PartyInvitationExpiryJob(expire)))
	r.Consumer("competition.matchmaking_party", func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.MatchmakingPartyOptions(consumer.MatchmakingParty{H: matchmaking}, core.UoW, core.App, js)
	})
	r.Consumer("competition.battle_open", func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.BattleOpenOptions(consumer.BattleOpen{R: battleHost}, core.UoW, core.App, js)
	})
	r.Job(Name, job.Matchmaker, mmCfg.Tick, module.JobFunc(job.MatchmakingJob(matchmaking.Tick)))
	r.Job(Name, job.MatchmakingTicketExpiry, mmCfg.Tick, module.JobFunc(job.MatchmakingJob(matchmaking.ExpireTickets)))
	expireDuels := func(ctx context.Context) (int, error) {
		return matchmaking.ExpireDuels(ctx, persistence.Matchmaking{}, 500)
	}
	r.Job(Name, job.DuelExpiry, job.DuelExpiryInterval, module.JobFunc(job.MatchmakingJob(expireDuels)))
	// F106 consumers (match.completed twice — ratings and points on durables of their own — and activity.graded) and jobs.
	r.Consumer(messaging.RankingMatchName, func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.RankingMatchOptions(consumer.MatchCompleted{H: ranks.ApplyMatchRating}, core.UoW, core.App, js)
	})
	r.Consumer(messaging.PointsMatchName, func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.PointsMatchOptions(consumer.MatchCompleted{H: ranks.AwardMatchPoints}, core.UoW, core.App, js)
	})
	r.Consumer(messaging.LeaderboardEffortName, func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.LeaderboardEffortOptions(consumer.LeaderboardEffort{H: ranks.RecordEffort}, core.UoW, core.App, js)
	})
	r.Consumer(messaging.LeaderboardXPName, func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.LeaderboardXPOptions(consumer.LeaderboardXP{H: ranks.RecordXP}, core.UoW, core.App, js)
	})
	// F142 consumer (match.voided → rating chains) and job (retry of the recomputes, gauge of the open reviews).
	r.Consumer(messaging.MatchVoidEffectsName, func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.MatchVoidEffectsOptions(consumer.MatchVoidEffects{H: recompute.Void}, core.UoW, core.App, js)
	})
	r.Job(Name, job.RatingRecomputeRetry, job.RatingRecomputeRetryInterval, module.JobFunc(job.IntegrityJob(recompute.Retry)))
	r.Job(Name, job.LeaderboardPeriodClose, job.PeriodCloseInterval, module.JobFunc(job.RankingJob(boards.ClosePeriods)))
	r.Job(Name, job.LeaderboardRebuild, job.RebuildInterval, module.JobFunc(job.RankingJob(boards.RebuildQueued)))
	r.Job(Name, job.LeaderboardReconcile, job.ReconcileInterval, module.JobFunc(job.RankingJob(boards.Reconcile)))
	r.Job(Name, job.SeasonScheduler, job.SeasonInterval, module.JobFunc(job.RankingJob(seasons.Tick)))
	r.Job(Name, job.RDInflation, job.RDInflationInterval, module.JobFunc(job.RankingJob(seasons.InflateRD)))
	// F107 consumer (match.completed / match.aborted of tournament matches) and job.
	r.Consumer(messaging.TournamentMatchName, func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.TournamentMatchOptions(consumer.TournamentMatch{H: tournaments}, core.UoW, core.App, js)
	})
	r.Job(Name, job.TournamentScheduler, trnCfg.Tick, module.JobFunc(job.TournamentJob(tournaments.Tick)))
	// F108 consumer (competition_config.published) and job: apply the seasons and leaderboard definitions in effect.
	r.Consumer(messaging.ConfigApplyName, func(js jetstream.JetStream) outbox.ConsumerOptions {
		return consumer.ConfigApplyOptions(consumer.ConfigApply{H: configApply}, core.UoW, core.App, js)
	})
	r.Job(Name, job.ConfigApply, job.ConfigApplyInterval, module.JobFunc(job.ConfigApplyJob(configApply.ApplyDue)))
	r.Job(Name, job.PartyPresenceSweeper, job.SweepInterval,
		module.JobFunc(job.PartyPresenceSweeperJob(command.NewSweeper(parties, job.SweepInterval))))
	return m, nil
}
