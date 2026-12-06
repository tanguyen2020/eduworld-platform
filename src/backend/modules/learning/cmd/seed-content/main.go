// Command seed-content loads the DEV-ONLY published learning content (Toán khối 3 over GDPT2018_SAMPLE,
// seed/content/*.dev.json) through the public CMS API of the running stack and assigns it, with the curriculum, to the
// demo tenants through the System Admin API (ADR-0029; sa.admin also reviews the activity, which needs
// learning_content.activity.review) — LOCAL_DEVELOPMENT §5, `make seed-content` after
// `make up-app && make seed-check`. Accounts: author cm.noidung, reviewer cm.duyet, System Admin sa.admin (demo users of
// the dev realm). Then, when -assignments names a file (default seed/assignments/demoa1_g3.dev.json, empty = skip), the
// school admin of that file (ad.truong.a) creates and publishes the DEV school assignments of that content for one grade of
// one school (F041 createAssignment/publishAssignment). Then, when -player names a file (default
// seed/content/player_g3.dev.json, empty = skip), the content of the live runs of the F063 activity player (formulas,
// 2 hint levels, per-option feedback, every auto-graded type but image_based/interactive) is published the same way and
// assigned to th-demo-a, and the school assignments of -player-assignments (default
// seed/assignments/demoa1_g3_player.dev.json, empty = skip) are created and published. Running it again converges on the
// seed files (seed/README.md): an unchanged item gets no write, an item that differs gets a new published version through
// the same workflow and accounts (a published version is never edited, R11); assignments are only created when missing.
//
// Configuration (no default URL in code, AGENTS R3): EW_SEED_API_URL (public gateway, …/api/v1),
// EW_SEED_INTERNAL_API_URL (internal gateway, …/api/v1), EW_SEED_PASSWORD (demo password, never logged), EW_ENV=local.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/presentation/devseed"
)

func main() {
	file := flag.String("file", filepath.Join("modules", "learning", "seed", "content", "math_g3.dev.json"), "seed content file")
	assignments := flag.String("assignments", filepath.Join("modules", "learning", "seed", "assignments", "demoa1_g3.dev.json"),
		"DEV school assignment seed file (empty = skip)")
	player := flag.String("player", filepath.Join("modules", "learning", "seed", "content", "player_g3.dev.json"),
		"DEV content of the F063 activity player (empty = skip)")
	playerAssignments := flag.String("player-assignments", filepath.Join("modules", "learning", "seed", "assignments", "demoa1_g3_player.dev.json"),
		"DEV school assignments of the -player content (empty = skip)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *file, *assignments, *player, *playerAssignments); err != nil {
		slog.Error("learning content seed failed", "error", err)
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

func run(ctx context.Context, path, assignmentsPath, playerPath, playerAssignmentsPath string) error {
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
	b, err := os.ReadFile(path) //nolint:gosec // seed file of the repository
	if err != nil {
		return err
	}
	var f devseed.File
	if err := json.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	var af devseed.AssignmentFile
	if assignmentsPath != "" {
		ab, err := os.ReadFile(assignmentsPath) //nolint:gosec // seed file of the repository
		if err != nil {
			return err
		}
		if err := json.Unmarshal(ab, &af); err != nil {
			return fmt.Errorf("%s: %w", assignmentsPath, err)
		}
		if err := af.Validate(); err != nil {
			return fmt.Errorf("%s: %w", assignmentsPath, err)
		}
	}
	var pf devseed.LessonFile
	var paf devseed.AssignmentFile
	if playerPath != "" {
		if err := devseed.LoadJSON(playerPath, &pf); err != nil {
			return err
		}
		if playerAssignmentsPath != "" {
			if err := devseed.LoadJSON(playerAssignmentsPath, &paf); err != nil {
				return err
			}
		}
	}
	hc := &http.Client{Timeout: 30 * time.Second}
	// A portal access token lives 5 minutes: each account signs in once and again only when its token is old (Logins).
	logins := &devseed.Logins{Login: func(ctx context.Context, u string) (string, error) { return devseed.PortalLogin(ctx, hc, api, u, pw) }}
	login := func(u string) (string, error) { return logins.Token(ctx, u) }
	author, err := login("cm.noidung")
	if err != nil {
		return err
	}
	reviewer, err := login("cm.duyet")
	if err != nil {
		return err
	}
	admin, err := login("sa.admin")
	if err != nil {
		return err
	}
	res, err := devseed.Run(ctx, devseed.Client{BaseURL: api, HTTP: hc, Author: author, Reviewer: reviewer, ActivityReviewer: admin},
		&devseed.AdminAssigner{HTTP: hc, BaseURL: internal, Token: admin, Codes: f.TenantCodes}, f)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "learning content seed done", "questions", len(res.Questions), "question_set", res.QuestionSet,
		"activity", res.Activity, "lesson", res.Lesson, "published_now", res.Published, "tenants", strings.Join(f.TenantCodes, ","))
	if assignmentsPath != "" {
		if err := assign(ctx, hc, api, internal, login, af, res); err != nil {
			return err
		}
	}
	if playerPath == "" {
		return nil
	}
	return seedPlayer(ctx, hc, api, internal, login, pf, playerAssignmentsPath != "", paf)
}

// seedPlayer publishes the content of the F063 activity player (a lesson file without media) and, with assignToo,
// its school assignments.
func seedPlayer(ctx context.Context, hc *http.Client, api, internal string, login func(string) (string, error), pf devseed.LessonFile,
	assignToo bool, paf devseed.AssignmentFile) error {
	tokens := map[string]string{}
	for _, u := range []string{"cm.noidung", "cm.duyet", "sa.admin"} {
		t, err := login(u)
		if err != nil {
			return err
		}
		tokens[u] = t
	}
	admin := tokens["sa.admin"]
	pr, err := devseed.RunLessons(ctx, devseed.Client{BaseURL: api, HTTP: hc, Author: tokens["cm.noidung"], Reviewer: tokens["cm.duyet"],
		ActivityReviewer: admin}, nil, &devseed.AdminAssigner{HTTP: hc, BaseURL: internal, Token: admin, Codes: pf.TenantCodes}, pf)
	if err != nil {
		return fmt.Errorf("player content: %w", err)
	}
	for k, id := range pr.Activities {
		slog.InfoContext(ctx, "player activity", "key", k, "activity_id", id)
	}
	slog.InfoContext(ctx, "player content seed done", "questions", len(pr.Questions), "published_now", pr.Published,
		"tenants", strings.Join(pf.TenantCodes, ","))
	if !assignToo {
		return nil
	}
	return assign(ctx, hc, api, internal, login, paf, devseed.Result{SubjectID: pr.SubjectID, Activities: pr.Activities})
}

// assign creates and publishes the school assignments of af over the content of res as the school admin of the file.
func assign(ctx context.Context, hc *http.Client, api, internal string, login func(string) (string, error), af devseed.AssignmentFile,
	res devseed.Result) error {
	admin, err := login("sa.admin")
	if err != nil {
		return err
	}
	schoolAdmin, err := login(af.Author)
	if err != nil {
		return err
	}
	ar, err := devseed.RunAssignments(ctx, devseed.AssignmentClient{BaseURL: api, HTTP: hc, Token: schoolAdmin},
		&devseed.AdminAssigner{HTTP: hc, BaseURL: internal, Token: admin, Codes: []string{af.TenantCode}}, af, res)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "learning assignment seed done", "tenant", af.TenantCode, "school", af.SchoolCode,
		"assignments", len(ar.Assignments), "created_now", ar.Created, "published_now", ar.Published)
	return nil
}
