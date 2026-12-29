//go:build e2e

package stack

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
)

// staff are the accounts the content seeds sign in with (cmd/seed-content of learning and game) and their platform role.
var staff = map[string]string{"sa.admin": "system_admin", "cm.noidung": "content_admin", "cm.duyet": "content_reviewer",
	"gd.thietke": "game_designer", "lo.vanhanh": "liveops"}

// addStaff creates an active platform account with a role and its user in the Keycloak double: no API makes the first one.
func (s *Stack) addStaff(sub, username, role string) error {
	db, user := s.DB("identity"), ids.New()
	for _, x := range []struct {
		q    string
		args []any
	}{
		{`INSERT INTO identity.users (user_id, created_at, updated_at, provisioned_at, status, user_type, username, email, display_name)
			VALUES ($1, now(), now(), now(), 'active', 'staff', $2::varchar, $3::varchar, $2::varchar)`, []any{user, username, username + "@test.vn"}},
		{`INSERT INTO identity.external_identities (external_identity_id, created_at, updated_at, issuer, subject, user_id)
			VALUES ($1, now(), now(), $2, $3, $4)`, []any{ids.New(), s.IDP.Issuer(), sub, user}},
		{`INSERT INTO identity.user_roles (user_role_id, created_at, updated_at, user_id, role_id, scope_type, valid_from, granted_by, source)
			SELECT $1, now(), now(), $2, role_id, 'platform', now() - interval '1 day', $2, 'manual' FROM identity.roles
			WHERE code = $3 AND deleted_at IS NULL`, []any{ids.New(), user, role}},
	} {
		if _, err := db.ExecContext(context.Background(), x.q, x.args...); err != nil {
			return err
		}
	}
	s.KC.AddUser(sub, username)
	return nil
}

// content is the published content of the run, loaded by the first test that needs it.
type content struct {
	once    sync.Once
	ok      bool
	answers map[string]map[string]any // stem of a question → its correct response
}

// Content publishes the DEV content of the repository (Toán khối 3, world, quests, items, reward rules) and the test
// content of testdata/game with the seed commands of the modules — the publish use cases and the CMS and Game Operations
// Console workflows, never SQL — and assigns it to the common tenant. Only the first test pays for it.
func (s *Stack) Content(t *testing.T) {
	t.Helper()
	s.content.once.Do(func() {
		began := time.Now()
		for name, role := range staff {
			if err := s.addStaff("kc-e2e-"+name, name, role); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		backend := filepath.Join(s.root, "src", "backend")
		learning := s.learningContent(t, filepath.Join(backend, "modules", "learning", "seed", "content", "math_g3.dev.json"))
		// EW_SEED_PASSWORD: the Keycloak double accepts any password of a known user (R17).
		api := map[string]string{"EW_ENV": "local", "EW_SEED_API_URL": s.Core, "EW_SEED_INTERNAL_API_URL": s.Core, "EW_SEED_PASSWORD": "Test-double-1"}
		s.command(t, "./modules/learning/cmd/seed", nil)
		s.command(t, "./modules/learning/cmd/seed-content", api, "-file", learning, "-assignments", "", "-player", "")
		s.command(t, "./modules/game/cmd/seed", nil)
		s.command(t, "./modules/game/cmd/seed-content", api, "-dir", filepath.Join(backend, "test", "e2e", "testdata", "game"))
		s.content.ok = true
		t.Logf("content published in %s", time.Since(began).Round(time.Second))
	})
	if !s.content.ok {
		t.Fatal("the content of the run could not be published, see the first test that asked for it")
	}
}

// learningContent copies a content file of module learning for the common tenant only and keeps the correct responses.
func (s *Stack) learningContent(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path) // #nosec G304 -- seed file of the repository
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]any
	var questions struct {
		Questions []struct {
			Body struct {
				Stem      json.RawMessage `json:"stem"`
				AnswerKey map[string]any  `json:"answer_key"`
			} `json:"body"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &questions); err != nil {
		t.Fatal(err)
	}
	s.content.answers = map[string]map[string]any{}
	for _, q := range questions.Questions {
		response := map[string]any{"value": q.Body.AnswerKey["value"]}
		if o, ok := q.Body.AnswerKey["correct_option_id"]; ok {
			response = map[string]any{"option_id": o}
		}
		s.content.answers[stemText(t, q.Body.Stem)] = response
	}
	file["tenant_codes"] = []string{"common"}
	if raw, err = json.Marshal(file); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(s.tmp, "content.json")
	if err := os.WriteFile(out, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return out
}

func stemText(t *testing.T, stem json.RawMessage) string {
	t.Helper()
	var s struct {
		Blocks []struct {
			Text string `json:"text"`
		} `json:"blocks"`
	}
	if err := json.Unmarshal(stem, &s); err != nil || len(s.Blocks) == 0 || s.Blocks[0].Text == "" {
		t.Fatalf("stem without text: %s", stem)
	}
	return s.Blocks[0].Text
}

// CorrectResponse is the correct response to a rendered question of the DEV content, from the seed file: nothing the
// client receives tells it.
func (s *Stack) CorrectResponse(t *testing.T, render any) map[string]any {
	t.Helper()
	m, _ := render.(map[string]any)
	stem, err := json.Marshal(m["stem"])
	if err != nil {
		t.Fatal(err)
	}
	r, ok := s.content.answers[stemText(t, stem)]
	if !ok {
		t.Fatalf("not a question of the DEV content: %s", stem)
	}
	return r
}

// command runs a command of the backend to its end with the configuration of the stack.
func (s *Stack) command(t *testing.T, pkg string, env map[string]string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "go", append([]string{"run", pkg}, args...)...) // #nosec G204 -- packages of the repository
	cmd.Dir, cmd.Env = filepath.Join(s.root, "src", "backend"), append(os.Environ(), s.environ(env)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		if len(out) > 4<<10 {
			out = out[len(out)-4<<10:]
		}
		t.Fatalf("go run %s: %v\n%s", pkg, err, out)
	}
}

// Replay stores the last event of a type about a subject once more in the outbox of a module, under a new event id: a
// redelivery the deduplication of JetStream and of the consumers cannot catch. It returns when every consumer that
// processed the first one processed the second.
func (s *Stack) Replay(t *testing.T, module, typ, partitionKey string) {
	t.Helper()
	id := ids.New()
	var first uuid.UUID
	if err := s.DB(module).QueryRowContext(context.Background(), `INSERT INTO infra.outbox_events (event_id, event_type, subject, tenant_id, partition_key, envelope)
		SELECT $1::uuid, event_type, subject, tenant_id, partition_key, jsonb_set(envelope, '{event_id}', to_jsonb($1::uuid::text))
		FROM infra.outbox_events WHERE event_type = $2 AND partition_key = $3 ORDER BY created_at DESC LIMIT 1
		RETURNING (SELECT event_id FROM infra.outbox_events WHERE event_type = $2 AND partition_key = $3 ORDER BY created_at LIMIT 1)`,
		id, typ, partitionKey).Scan(&first); err != nil {
		t.Fatalf("replay %s: %v", typ, err)
	}
	const processed = `SELECT count(*) FROM infra.processed_events WHERE event_id = $1`
	want := s.Count(t, module, processed, first)
	if want == 0 {
		t.Fatalf("no consumer of module %s processed %s", module, typ)
	}
	if !Until(time.Minute, 100*time.Millisecond, func() bool { return s.Count(t, module, processed, id) == want }) {
		t.Fatalf("the replayed %s was processed by %d of %d consumers", typ, s.Count(t, module, processed, id), want)
	}
}

// ThinkTime is what a student waits before an answer: above rapid_guess_min_response_ms of grades 1–3 (LEARNING_ANALYTICS §3.1).
const ThinkTime = 7 * time.Second
