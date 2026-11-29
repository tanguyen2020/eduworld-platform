// Command devtool holds the developer commands of module chat for the quickstarts on a local compose stack (F115
// quickstart §1, T038). It refuses to run unless EW_ENV=local and is built into no image.
//
//	devtool open-channel --type=party --tenant=common --members=lb.chat.001,lb.chat.002
//	devtool open-channel --type=party --tenant=common --members-file=bots.json --party-size=4 > parties.json
//	devtool close-channel --tenant=common --opened-file=parties.json
//
// open-channel opens one dev party (or one per --party-size students of --members-file, the bots.json of the loadbot
// tools) through the gameplay channel use case of F117 (devtool.Party) and prints the parties as JSON; close-channel
// disbands them (read-only channels, purged after the gameplay retention). Members are user ids or usernames;
// usernames and tenant codes are resolved through the System Admin API (EW_SEED_API_URL, EW_SEED_INTERNAL_API_URL,
// password in EW_SEED_PASSWORD, never a flag, never logged). Connections: EW_DB_CHAT_DSN (chat_app),
// EW_DB_CHAT_PLATFORM_DSN (chat_platform), EW_VALKEY_ADDR (cached channel facts dropped after each change).
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib" // database/sql driver "pgx"
	"github.com/valkey-io/valkey-go"

	_ "github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/ent/runtime" // mixin hooks, interceptors (R27)
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/service"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/cache"
	chatconfig "github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/config"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/persistence"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/presentation/devtool"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/config"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "devtool:", err)
		if errors.Is(err, devtool.ErrNotLocal) {
			os.Exit(3)
		}
		os.Exit(1)
	}
}

// args of a command.
type args struct {
	cmd         string
	typ         string
	tenant      string
	members     []string
	membersFile string
	partySize   int
	partyIDs    []string
	openedFile  string
	school      string
	admin       string
}

const usage = "usage: devtool open-channel --type=party --tenant=<code|id> (--members=a,b | --members-file=bots.json [--party-size=n]) | " +
	"devtool close-channel --tenant=<code|id> (--party-id=a,b | --opened-file=parties.json)"

func parse(argv []string) (args, error) {
	if len(argv) == 0 || (argv[0] != "open-channel" && argv[0] != "close-channel") {
		return args{}, errors.New(usage)
	}
	a := args{cmd: argv[0]}
	fs := flag.NewFlagSet("devtool "+a.cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var members, parties string
	fs.StringVar(&a.typ, "type", "party", "channel type (only party: the always-on gameplay channel of F117)")
	fs.StringVar(&a.tenant, "tenant", "", "tenant code or id")
	fs.StringVar(&members, "members", "", "comma-separated usernames or user ids (first = party leader)")
	fs.StringVar(&a.membersFile, "members-file", "", "bots.json of the loadbot tools (user_id or username per entry)")
	fs.IntVar(&a.partySize, "party-size", 0, "students per party with --members-file (0 = one party)")
	fs.StringVar(&parties, "party-id", "", "open: id of the party (default new); close: comma-separated party ids")
	fs.StringVar(&a.openedFile, "opened-file", "", "close: the JSON printed by open-channel")
	fs.StringVar(&a.school, "school", "", "open: school id of the party (default none: a party across schools)")
	fs.StringVar(&a.admin, "admin", "sa.admin", "System Admin username for the lookups (password in EW_SEED_PASSWORD)")
	if err := fs.Parse(argv[1:]); err != nil {
		return a, fmt.Errorf("%w\n%s", err, usage)
	}
	a.members, a.partyIDs = split(members), split(parties)
	switch {
	case a.tenant == "":
		return a, errors.New("--tenant is required")
	case a.cmd == "open-channel" && a.typ != "party":
		return a, fmt.Errorf("--type=%s: only party is supported (other channel types are opened by their own use cases)", a.typ)
	case a.cmd == "open-channel" && (len(a.members) == 0) == (a.membersFile == ""):
		return a, errors.New("open-channel needs exactly one of --members, --members-file")
	case a.cmd == "open-channel" && len(a.partyIDs) > 1:
		return a, errors.New("open-channel takes at most one --party-id")
	case a.cmd == "close-channel" && (len(a.partyIDs) == 0) == (a.openedFile == ""):
		return a, errors.New("close-channel needs exactly one of --party-id, --opened-file")
	}
	return a, nil
}

func split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// membersOf reads the user_id (else the username) of each entry of a bots.json file.
func membersOf(path string) ([]string, error) {
	b, err := os.ReadFile(path) //nolint:gosec // operator-chosen input file
	if err != nil {
		return nil, err
	}
	var bots []struct {
		UserID   string `json:"user_id"`
		Username string `json:"username"`
	}
	if err := json.Unmarshal(b, &bots); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	out := make([]string, 0, len(bots))
	for _, x := range bots {
		if x.UserID != "" {
			out = append(out, x.UserID)
		} else if x.Username != "" {
			out = append(out, x.Username)
		}
	}
	return out, nil
}

// partiesOf reads the party ids of the JSON printed by open-channel.
func partiesOf(path string) ([]string, error) {
	b, err := os.ReadFile(path) //nolint:gosec // operator-chosen input file
	if err != nil {
		return nil, err
	}
	var opened []devtool.Opened
	if err := json.Unmarshal(b, &opened); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	out := make([]string, 0, len(opened))
	for _, o := range opened {
		out = append(out, o.PartyID.String())
	}
	return out, nil
}

// needsAdmin: a tenant code or a username has to be looked up.
func needsAdmin(tenant string, refs []string) bool {
	if _, err := uuid.Parse(tenant); err != nil {
		return true
	}
	for _, r := range refs {
		if _, err := uuid.Parse(r); err != nil {
			return true
		}
	}
	return false
}

func run(ctx context.Context, argv []string, getenv func(string) string, stdout io.Writer) error {
	if err := devtool.Guard(getenv("EW_ENV")); err != nil {
		return err
	}
	a, err := parse(argv)
	if err != nil {
		return err
	}
	refs := a.members
	if a.membersFile != "" {
		if refs, err = membersOf(a.membersFile); err != nil {
			return err
		}
	}
	if a.openedFile != "" {
		if a.partyIDs, err = partiesOf(a.openedFile); err != nil {
			return err
		}
	}
	admin := &devtool.Admin{HTTP: &http.Client{Timeout: 30 * time.Second}, PublicURL: getenv("EW_SEED_API_URL"), InternalURL: getenv("EW_SEED_INTERNAL_API_URL")}
	if needsAdmin(a.tenant, refs) {
		pw := getenv("EW_SEED_PASSWORD")
		if pw == "" || admin.PublicURL == "" || admin.InternalURL == "" {
			return errors.New("looking up a tenant code or a username needs EW_SEED_API_URL, EW_SEED_INTERNAL_API_URL and EW_SEED_PASSWORD")
		}
		if err := admin.PortalLogin(ctx, a.admin, pw); err != nil {
			return err
		}
	}
	tenant, err := admin.Tenant(ctx, a.tenant)
	if err != nil {
		return err
	}
	p, closeAll, err := wire(getenv)
	if err != nil {
		return err
	}
	defer closeAll()
	if a.cmd == "close-channel" {
		for _, s := range a.partyIDs {
			id, err := uuid.Parse(s)
			if err != nil {
				return fmt.Errorf("--party-id %q: %w", s, err)
			}
			if err := p.Close(ctx, tenant, id); err != nil {
				return err
			}
		}
		slog.InfoContext(ctx, "devtool: parties closed", "count", len(a.partyIDs))
		return nil
	}
	ids, err := admin.Students(ctx, tenant, refs)
	if err != nil {
		return err
	}
	var school *uuid.UUID
	if a.school != "" {
		s, err := uuid.Parse(a.school)
		if err != nil {
			return fmt.Errorf("--school: %w", err)
		}
		school = &s
	}
	groups := devtool.Groups(devtool.Distinct(ids), a.partySize)
	if len(groups) == 0 {
		return errors.New("a party needs at least two distinct students")
	}
	out := make([]devtool.Opened, 0, len(groups))
	var openErr error
	for i, g := range groups {
		party := uuid.Must(uuid.NewV7())
		if i == 0 && len(a.partyIDs) == 1 {
			if party, err = uuid.Parse(a.partyIDs[0]); err != nil {
				return fmt.Errorf("--party-id: %w", err)
			}
		}
		o, err := p.Open(ctx, tenant, school, party, g)
		if o.PartyID != uuid.Nil {
			out = append(out, o)
		}
		if err != nil {
			openErr = errors.Join(openErr, err)
			if !errors.Is(err, devtool.ErrMissingMembers) {
				break
			}
		}
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		return err
	}
	slog.InfoContext(ctx, "devtool: parties opened", "count", len(out))
	return openErr
}

func open(getenv func(string) string, key string) (*sql.DB, error) {
	d := strings.TrimSpace(getenv(key))
	if d == "" {
		return nil, fmt.Errorf("set %s", key)
	}
	return sql.Open("pgx", d)
}

// wire builds the gameplay channel use case on the chat database (chat_app, chat_platform), its outbox and Valkey.
func wire(getenv func(string) string) (devtool.Party, func(), error) {
	app, err := open(getenv, "EW_DB_CHAT_DSN")
	if err != nil {
		return devtool.Party{}, nil, err
	}
	platform, err := open(getenv, "EW_DB_CHAT_PLATFORM_DSN")
	if err != nil {
		_ = app.Close()
		return devtool.Party{}, nil, err
	}
	addr := strings.TrimSpace(getenv("EW_VALKEY_ADDR"))
	if addr == "" {
		_, _ = app.Close(), platform.Close()
		return devtool.Party{}, nil, errors.New("set EW_VALKEY_ADDR")
	}
	vk, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{addr}, DisableCache: true})
	if err != nil {
		_, _ = app.Close(), platform.Close()
		return devtool.Party{}, nil, fmt.Errorf("valkey: %w", err)
	}
	closeAll := func() { vk.Close(); _, _ = app.Close(), platform.Close() }
	purge, err := chatconfig.PurgeFrom(config.Load())
	if err != nil {
		closeAll()
		return devtool.Party{}, nil, err
	}
	w, err := outbox.NewWriter("chat", "core", nil)
	if err != nil {
		closeAll()
		return devtool.Party{}, nil, err
	}
	rec := outbox.NewAuditRecorder(w, app)
	tenancy.Configure(tenancy.Hooks{Recorder: rec})
	uow, err := entx.NewUnitOfWork(entx.Options{Module: "chat", DBs: entx.DBs{App: app, Platform: platform}, Events: w, Audit: rec})
	if err != nil {
		closeAll()
		return devtool.Party{}, nil, err
	}
	facts := service.Facts{Cache: cache.Facts{C: vk}}
	h := command.Gameplay{Channels: command.Channels{UoW: uow, AfterCommit: entx.AfterCommit, Repo: persistence.Channels{},
		Audit: persistence.Auditor{R: rec}, Facts: facts}, Gameplay: persistence.Gameplay{}, Events: persistence.Publisher{W: w},
		Metrics: observability.Gameplay{}, Seq: cache.Seq{C: vk}, Config: command.GameplayConfig{DefaultRetentionDays: purge.GameplayRetentionDays}}
	return devtool.Party{H: h}, closeAll, nil
}
