// Command localbots creates the synthetic bot students of a LOCAL loadbot run (T036): -count students
// <prefix><NNN> of grade -grade in the common tenant through createCommonTenantStudents (System Admin; existing ones are
// looked up, so a second run creates nothing), and writes bots.json (username, device_id, user_id, tenant_id — never a
// password) for loadbot -password-source=reset-local and for the chat devtool (open-channel --members-file). It refuses
// to run unless EW_ENV=local. With -nickname (default) every bot without a nickname gets one of suggestNicknames through
// the real API (one game login per such bot; bots that already have one are skipped), so the hub scenario can join
// (a student without nickname is refused with CONFLICT). The System Admin password is read from EW_SEED_PASSWORD; the
// gateways from EW_SEED_API_URL and EW_SEED_INTERNAL_API_URL (AGENTS R3).
//
//	EW_ENV=local EW_SEED_PASSWORD=… go -C src/backend run ./tools/loadbot/cmd/localbots -count 40 -out tmp/bots.json
package main

import (
	"context"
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

	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/login"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/loadbot/internal/localadmin"
)

// Bot is one entry of bots.json.
type Bot struct {
	Username string `json:"username"`
	DeviceID string `json:"device_id"`
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
}

type config struct {
	Count         int
	Prefix        string
	Grade         int
	Out           string
	Admin         string
	Nickname      bool
	ClientVersion string
}

func parse(argv []string) (config, error) {
	fs := flag.NewFlagSet("localbots", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var c config
	fs.IntVar(&c.Count, "count", 20, "number of bots (1–500)")
	fs.StringVar(&c.Prefix, "prefix", "lb.chat.", "username prefix of the bots (ends with a dot; loadbot resets only these)")
	fs.IntVar(&c.Grade, "grade", 3, "grade of the bots (1–5: password not temporary, ACCOUNT_PROVISIONING §3.4)")
	fs.StringVar(&c.Out, "out", "bots.json", "bots.json to write")
	fs.StringVar(&c.Admin, "admin", "sa.admin", "System Admin username (password in EW_SEED_PASSWORD)")
	fs.BoolVar(&c.Nickname, "nickname", true, "give each bot without a nickname one of suggestNicknames (hub joins need a nickname)")
	fs.StringVar(&c.ClientVersion, "client-version", "1.0.0", "client_version of the bot game logins of the nickname step")
	if err := fs.Parse(argv); err != nil {
		return c, err
	}
	switch {
	case c.Count < 1 || c.Count > 500:
		return c, errors.New("-count must be 1–500 (common_student_batch_max)")
	case c.Grade < 1 || c.Grade > 5:
		return c, errors.New("-grade must be 1–5: grades 6–9 get a temporary password the bots cannot change")
	case !localadmin.IsBot(c.Prefix+"x", c.Prefix):
		return c, errors.New("-prefix must be at least 3 characters and end with a dot")
	}
	return c, nil
}

// Students are the rows of the bots: <prefix>001…, display name "Bot tải NNN".
func Students(c config) []localadmin.Student {
	out := make([]localadmin.Student, 0, c.Count)
	for i := 1; i <= c.Count; i++ {
		out = append(out, localadmin.Student{Username: fmt.Sprintf("%s%03d", c.Prefix, i), DisplayName: fmt.Sprintf("Bot tải %03d", i), GradeLevel: c.Grade})
	}
	return out
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Getenv); err != nil {
		fmt.Fprintln(os.Stderr, "localbots:", err)
		if errors.Is(err, localadmin.ErrNotLocal) {
			os.Exit(3)
		}
		os.Exit(1)
	}
}

func run(ctx context.Context, argv []string, getenv func(string) string) error {
	if err := localadmin.Guard(getenv("EW_ENV")); err != nil {
		return err
	}
	c, err := parse(argv)
	if err != nil {
		return err
	}
	pw := getenv("EW_SEED_PASSWORD")
	cl := &localadmin.Client{HTTP: &http.Client{Timeout: 60 * time.Second}, PublicURL: getenv("EW_SEED_API_URL"), InternalURL: getenv("EW_SEED_INTERNAL_API_URL")}
	if pw == "" || cl.PublicURL == "" || cl.InternalURL == "" {
		return errors.New("set EW_SEED_API_URL, EW_SEED_INTERNAL_API_URL and EW_SEED_PASSWORD")
	}
	if err := cl.PortalLogin(ctx, c.Admin, pw); err != nil {
		return err
	}
	tenant, err := cl.CommonTenant(ctx)
	if err != nil {
		return err
	}
	students := Students(c)
	res, err := cl.CreateCommon(ctx, tenant, students)
	if err != nil {
		return err
	}
	byName := map[string]localadmin.Created{}
	for _, r := range res {
		byName[strings.ToLower(r.Username)] = r
	}
	bots := make([]Bot, 0, len(students))
	created := 0
	for _, s := range students {
		r := byName[strings.ToLower(s.Username)]
		id := r.UserID
		if id != "" {
			created++
		} else if id, err = cl.FindStudent(ctx, tenant, s.Username); err != nil {
			return err
		}
		if id == "" {
			return fmt.Errorf("%s: not created (%s) and not found", s.Username, r.ErrorCode)
		}
		bots = append(bots, Bot{Username: s.Username, DeviceID: ids.V4(), UserID: id, TenantID: tenant})
	}
	named := 0
	if c.Nickname {
		if named, err = nicknames(ctx, c, cl, tenant, bots); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(bots, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(c.Out, append(b, '\n'), 0o600); err != nil {
		return err
	}
	slog.InfoContext(ctx, "localbots: bots ready", "bots", len(bots), "created", created, "nicknamed", named, "out", c.Out)
	return nil
}

// nicknames gives every bot without a nickname one (hub joins of a student without nickname are refused with CONFLICT):
// the System Admin lists the current nicknames (bots with one are skipped, so a second run logs nobody in), then each
// remaining bot gets a fresh password (resetStudentPassword, prefix-checked, in memory only), signs in like the game
// (gameLogin → createGameSession, which creates its game profile) with its device of bots.json and picks a suggestion of
// suggestNicknames. One bot at a time: a few logins, never a login storm. Returns how many bots got a nickname.
func nicknames(ctx context.Context, c config, cl *localadmin.Client, tenant string, bots []Bot) (int, error) {
	userIDs := make([]string, 0, len(bots))
	for _, b := range bots {
		userIDs = append(userIDs, b.UserID)
	}
	has, err := cl.HasNickname(ctx, tenant, userIDs)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, b := range bots {
		if has[b.UserID] {
			continue
		}
		pw, err := cl.ResetPassword(ctx, tenant, b.UserID, b.Username, c.Prefix)
		if err != nil {
			return n, err
		}
		s, err := login.Login(ctx, cl.HTTP, login.Config{BaseURL: cl.PublicURL, ClientVersion: c.ClientVersion, MaxAttempts: 5},
			login.Credentials{Username: b.Username, Password: pw, DeviceID: b.DeviceID})
		if err != nil {
			return n, fmt.Errorf("%s: game login: %w", b.Username, err)
		}
		if _, err := localadmin.SetBotNickname(ctx, cl.HTTP, cl.PublicURL, s.TenantID, s.AccessToken, b.Username, c.Prefix); err != nil {
			return n, fmt.Errorf("%s: %w", b.Username, err)
		}
		n++
	}
	return n, nil
}
