package wiring

import (
	"context"
	"fmt"
	"net/http"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/module"
)

// Modules are the domain modules loaded by core-api and the worker profiles events/jobs/all (ADR-0074 §2).
var Modules = []string{identity.Name, learning.Name, game.Name, competition.Name, chat.Name}

// Composition is the result of Compose: the registered modules of the binary.
type Composition struct {
	Identity    *identity.Module
	Learning    *learning.Module
	Game        *game.Module
	Competition *competition.Module
	Chat        *chat.Module
	Server      *httpx.Server // core-api only
}

// Compose registers the five domain modules on r and wires their facades in process (BACKEND_DESIGN §3.3, OQ
// F010-2): learning, game and competition first, then identity, whose sagas and platform operations call them through their
// generated api packages (pkg/modcall). Each module declares its own routes, relay, consumers and jobs; the role
// of the binary decides which of them run. Competition calls the chat facade (moderateDisplayText, F116) for
// party names; chat calls the learning facade (listAssignmentRecipients, F123) for the notifications of bài giao.
func Compose(r *module.Registry) (*Composition, error) {
	ConfigureHooks(r)
	idm, err := identity.Register(r)
	if err != nil {
		return nil, err
	}
	lrn, err := learning.Register(r)
	if err != nil {
		return nil, err
	}
	gam, err := game.Register(r)
	if err != nil {
		return nil, err
	}
	cmp, err := competition.Register(r)
	if err != nil {
		return nil, err
	}
	cht, err := chat.Register(r)
	if err != nil {
		return nil, err
	}
	lrn.Wire(learning.Imports{})
	gin := game.Imports{}
	if f := cmp.Facade(); f != nil {
		gin.Competition = f // getHubPosition: interaction distance of a discovery (F071 T049)
	}
	if f := lrn.Facade(); f != nil {
		gin.Learning = f // createAttempt: learning steps of the quests (F072)
	}
	if f := cht.Facade(); f != nil {
		gin.Chat = f         // screenText: school event texts (F077)
		gin.ChatNickname = f // moderateDisplayText context nickname: typed nicknames (F136)
	}
	gam.Wire(gin)
	// Party and team names go through the chat moderation pipeline (moderateDisplayText, F116); without the chat facade
	// (a binary that does not load the pipeline) they fall back to the generated default name.
	cin := competition.Imports{}
	if f := cht.Facade(); f != nil {
		cin.Chat = f
		cin.ChatScreen = f // screenText: names of grade challenges and school tournaments (F107)
	}
	// The battle engine (F105) asks module learning for the question plans of the matches.
	if f := lrn.Facade(); f != nil {
		cin.Learning = f
	}
	// The Party Lobby asks module game for the party quests and bosses and starts them (F101 → F103 facade).
	if f := gam.Facade(); f != nil {
		cin.Game = f
		cin.GameCompensation = f // F142: getMatchVoidCompensation for getMatchVoid
	}
	cmp.Wire(cin)
	in := identity.Imports{}
	if f := lrn.Facade(); f != nil {
		in.Learning = f
	}
	if f := gam.Facade(); f != nil {
		in.Game = f
	}
	if f := cmp.Facade(); f != nil {
		in.Competition = f
	}
	if f := cht.Facade(); f != nil {
		in.Chat = f // F082 T040: sticker pack assignments
	}
	if err := idm.Wire(in); err != nil {
		return nil, err
	}
	// Typed nicknames are screened against the real name and school of the student by identity (screenNicknamePersonalData,
	// F136): the identity facade exists only after its Wire.
	if f := idm.Facade(); f != nil {
		gam.WireIdentity(f)
	}
	// The on-call rotation of module chat checks the moderator through resolvePrincipal of identity (F124-AC-12); the
	// in-game notifications of bài giao read their recipients from module learning (listAssignmentRecipients, F123).
	chi := chat.Imports{}
	if f := idm.Facade(); f != nil {
		chi.Identity = f
	}
	if f := lrn.Facade(); f != nil {
		chi.Learning = f
	}
	cht.Wire(chi)
	return &Composition{Identity: idm, Learning: lrn, Game: gam, Competition: cmp, Chat: cht}, nil
}

// ComposeCoreAPI is Compose plus the public HTTP server of core-api.
func ComposeCoreAPI(ctx context.Context, r *module.Registry) (*Composition, error) {
	c, err := Compose(r)
	if err != nil {
		return nil, err
	}
	f := c.Identity.Facade()
	if f == nil {
		return nil, fmt.Errorf("wiring: module identity has no facade in core-api")
	}
	extra := map[string]http.Handler{}
	if h := c.Identity.SisWebhook(); h != nil {
		extra[identity.SisWebhookPath] = h
	}
	s, err := NewPublicServer(ctx, r, PublicOptions{Identity: f, Toggles: c.Identity.FeatureGateSource(), Extra: extra})
	if err != nil {
		return nil, err
	}
	c.Server = s
	return c, nil
}
