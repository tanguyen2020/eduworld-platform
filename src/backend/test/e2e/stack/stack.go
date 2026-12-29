//go:build e2e

// Package stack is the harness of `make test-e2e` (LOCAL_DEVELOPMENT §7, TEST_STRATEGY §3): it builds core-api, realtime,
// worker and migrate from the working tree, starts PostgreSQL, Valkey, NATS and the object storage as the separate compose project
// `eduworld-e2e` (deploy/compose/docker-compose.e2e.yml: own network and volumes, random ports on 127.0.0.1, never the stack
// of `make up`), migrates the five databases with cmd/migrate and runs the binaries as processes: one core-api, two
// realtime nodes and one worker (profile all).
//
// TEST DOUBLES (R17), the only ones: Keycloak (pkg/testkit/keycloaktest) and the OIDC issuer that signs every token of the
// run (httpxtest.IDP, a key made for the run). No credential of any environment is read. The tests talk to the binaries;
// Gateway starts the public APISIX of the repository in front of core-api for the routes that need no token (it verifies
// tokens against the real Keycloak, which is not here).
package stack

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx"
	"github.com/valkey-io/valkey-go"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
	rt "github.com/tanguyen2020/eduworld-platform/src/backend/pkg/realtime"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit/keycloaktest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit/wiringtest"
)

const (
	project  = "eduworld-e2e"
	password = "change-me-local" // default of deploy/postgres/init/02-roles.sh, throwaway cluster
)

// services are the infrastructure containers of the run and the port each one publishes.
var services = map[string]string{"postgres": "5432", "valkey": "6379", "nats": "4222", "floci": "4566"}

// Stack is the running system. Tests share one stack: each test makes its own students and never changes what another one
// reads.
type Stack struct {
	IDP *httpxtest.IDP
	KC  *keycloaktest.Server
	// Core is the base URL of core-api (…/api/v1).
	Core string
	// Realtime are the WebSocket URLs of the two gateway nodes.
	Realtime [2]string
	// Common is the common tenant and its school.
	Common, CommonSchool uuid.UUID

	root, tmp, logs string
	apisixRoutes    string // routes file of the gateway
	core            string // host:port of core-api
	ports           map[string]string
	env             map[string]string
	dbs             sync.Map // module → *sql.DB
	adminSub        string
	content         content
}

// tb lets the test doubles start from TestMain, where there is no *testing.T: cleanups run at the end of the run and a
// fatal error is a panic that Main turns into a failed run.
type tb struct {
	testing.TB
	cleanups []func()
}

func (m *tb) Helper()                           {}
func (m *tb) Cleanup(f func())                  { m.cleanups = append(m.cleanups, f) }
func (m *tb) Fatal(args ...any)                 { panic(fmt.Sprint(args...)) }
func (m *tb) Fatalf(format string, args ...any) { panic(fmt.Sprintf(format, args...)) }
func (m *tb) Logf(format string, args ...any)   { fmt.Fprintf(os.Stderr, "e2e: "+format+"\n", args...) }

// Main is the body of TestMain: it starts the stack, stores it in *s, runs the tests and removes everything. The logs of
// the binaries stay in EW_E2E_LOG_DIR (default: <temp>/eduworld-e2e-logs).
func Main(m *testing.M, s **Stack) (code int) {
	t := &tb{}
	defer func() {
		if p := recover(); p != nil {
			fmt.Fprintln(os.Stderr, "e2e: stack:", p)
			code = 1
		}
		for i := len(t.cleanups) - 1; i >= 0; i-- {
			t.cleanups[i]()
		}
	}()
	began := time.Now()
	*s = start(t)
	t.Logf("stack ready in %s (logs: %s)", time.Since(began).Round(time.Second), (*s).logs)
	return m.Run()
}

func start(t *tb) *Stack {
	s := &Stack{root: repoRoot(), ports: map[string]string{}, adminSub: "kc-e2e-system-admin"}
	var err error
	if s.tmp, err = os.MkdirTemp("", "eduworld-e2e-"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(s.tmp) })
	if s.logs = os.Getenv("EW_E2E_LOG_DIR"); s.logs == "" {
		s.logs = filepath.Join(os.TempDir(), "eduworld-e2e-logs")
	}
	if err := os.MkdirAll(s.logs, 0o750); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	step := func(what string) {
		t.Logf("%s: %s", what, time.Since(began).Round(time.Second))
		began = time.Now()
	}
	s.build(t)
	step("build")

	s.compose(t, "down", "-v", "--remove-orphans") // a killed run leaves its containers behind
	t.Cleanup(func() { s.compose(t, "down", "-v", "--remove-orphans") })
	names := make([]string, 0, len(services))
	for n := range services {
		names = append(names, n)
	}
	s.compose(t, append([]string{"up", "-d", "--wait"}, names...)...)
	for n, p := range services {
		_, port, err := net.SplitHostPort(strings.TrimSpace(s.compose(t, "port", n, p)))
		if err != nil {
			t.Fatalf("published port of %s: %v", n, err)
		}
		s.ports[n] = port
	}

	s.compose(t, "run", "--rm", "--no-deps", "s3-init") // the buckets
	step("containers")

	s.IDP = httpxtest.NewIDP(t)
	s.KC = keycloaktest.New(t, func(client, sub, sid string) string { return s.IDP.TokenSID(sub, client, sid, time.Now()) })
	t.Cleanup(s.KC.Close)
	s.env = s.config()
	s.migrate(t)
	s.seed(t)
	step("migrations and seed")

	s.core = s.process(t, "core-api", "core-api", nil).http
	s.Core = "http://" + s.core + "/api/v1"
	for i := range s.Realtime {
		id := fmt.Sprintf("e2e-rt-%d", i+1)
		s.Realtime[i] = "ws://" + s.process(t, "realtime", id, map[string]string{"EW_NODE_ID": id}).http + "/realtime/v1"
	}
	s.process(t, "worker", "worker", nil, "--profile=all")
	step("binaries")
	return s
}

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "..", ".."))
}

// build compiles the binaries of the working tree.
func (s *Stack) build(t *tb) {
	cmd := exec.CommandContext(context.Background(), "go", "build", "-ldflags=-s -w", "-o", s.tmp+string(filepath.Separator), "./cmd/core-api", "./cmd/realtime", "./cmd/worker", "./cmd/migrate")
	cmd.Dir = filepath.Join(s.root, "src", "backend")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
}

func (s *Stack) bin(name string) string {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(s.tmp, name)
}

// compose runs docker compose on the project of the harness. The variables of docker-compose.yml are given here, so
// neither the shell nor a .env file changes the throwaway cluster.
func (s *Stack) compose(t *tb, args ...string) string {
	dir := filepath.Join(s.root, "deploy", "compose")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", append([]string{"compose", "-p", project, "--env-file", os.DevNull,
		"-f", filepath.Join(dir, "docker-compose.yml"), "-f", filepath.Join(dir, "docker-compose.e2e.yml")}, args...)...)
	cmd.Env = append(os.Environ(), "POSTGRES_PASSWORD="+password, "EW_DB_ROLE_PASSWORD="+password, "KEYCLOAK_DB_PASSWORD="+password,
		"EW_E2E_APISIX_ROUTES="+s.apisixRoutes)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("docker compose %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return stdout.String()
}

func (s *Stack) dsn(role, module string) string {
	return fmt.Sprintf("postgres://%s:%s@localhost:%s/eduworld_%s?sslmode=disable", role, password, s.ports["postgres"], module)
}

// config is the environment of the binaries: the complete test configuration of wiringtest pointed at the stack.
func (s *Stack) config() map[string]string {
	env := wiringtest.Env(wiringtest.Options{RepoRoot: s.root, Issuer: s.IDP.Issuer(), SecretsDir: s.tmp,
		DSN:        func(module, role string) string { return s.dsn(module+"_"+role, module) },
		ValkeyAddr: "127.0.0.1:" + s.ports["valkey"], NATSURL: "nats://127.0.0.1:" + s.ports["nats"]})
	env["EW_KC_ADMIN_BASE_URL"] = s.KC.AdminBaseURL()
	env["EW_S3_ENDPOINT"] = "http://127.0.0.1:" + s.ports["floci"]
	env["EW_REALTIME_PUBLIC_URL"] = "ws://e2e.invalid/realtime/v1" // each test picks its node: no sticky session
	// TEST FIXTURE keys.
	env["EW_IDENTITY_DEVICE_HASH_KEY"] = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32))
	env["EW_IDENTITY_PII_KEY"] = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))
	// The platform curfew is a one-minute window twelve hours away, so a run never depends on its hour.
	far := time.Now().In(time.FixedZone("ICT", 7*3600)).Add(12 * time.Hour)
	env["EW_PLATFORM_CURFEW"] = fmt.Sprintf("%s-%s", far.Format("15:04"), far.Add(time.Minute).Format("15:04"))
	return env
}

// environ is the environment of a process: the configuration and what the OS needs, nothing else of the shell.
func (s *Stack) environ(extra map[string]string) []string {
	var out []string
	for _, k := range []string{"PATH", "SystemRoot", "SYSTEMROOT", "TEMP", "TMP", "TMPDIR", "HOME", "USERPROFILE"} {
		if v, ok := os.LookupEnv(k); ok {
			out = append(out, k+"="+v)
		}
	}
	for k, v := range s.env {
		if _, ok := extra[k]; !ok {
			out = append(out, k+"="+v)
		}
	}
	for k, v := range extra {
		out = append(out, k+"="+v)
	}
	return out
}

// migrate applies the migrations of every module and the identity catalogs with cmd/migrate, like `make migrate`.
func (s *Stack) migrate(t *tb) {
	db := s.DB("chat")
	if !Until(time.Minute, 500*time.Millisecond, func() bool { return db.PingContext(context.Background()) == nil }) { // last database of the init scripts
		t.Fatal("postgres is not reachable on its published port")
	}
	extra := map[string]string{"ATLAS_NETWORK": project + "_default", "ATLAS_HOST_PORT": s.ports["postgres"]}
	for _, m := range wiringtest.Modules {
		extra["EW_DB_"+strings.ToUpper(m)+"_MIGRATOR_DSN"] = s.dsn(m+"_migrator", m)
	}
	backend := filepath.Join(s.root, "src", "backend")
	cmd := exec.CommandContext(context.Background(), s.bin("migrate"), "--all", "--root="+backend,
		"--atlas=bash "+filepath.ToSlash(filepath.Join(s.root, "scripts", "dev", "atlas.sh")))
	cmd.Dir, cmd.Env = backend, append(s.environ(extra), dockerEnv()...)
	if out, err := cmd.CombinedOutput(); err != nil {
		if len(out) > 8<<10 {
			out = out[len(out)-8<<10:]
		}
		t.Fatalf("migrate: %v\n%s", err, out)
	}
}

// dockerEnv is what the docker CLI needs from the shell (engine address, context).
func dockerEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "DOCKER_") {
			out = append(out, kv)
		}
	}
	return out
}

// Process is one running binary.
type Process struct {
	http string
	cmd  *exec.Cmd
	done chan struct{}
}

// Stop kills the process.
func (p *Process) Stop() {
	_ = p.cmd.Process.Kill()
	<-p.done
}

// process starts a binary on free ports and waits for /readyz.
func (s *Stack) process(t testing.TB, binary, name string, extra map[string]string, args ...string) *Process {
	t.Helper()
	p := &Process{http: freeAddr(t), done: make(chan struct{})}
	admin := freeAddr(t)
	env := map[string]string{"EW_HTTP_ADDR": p.http, "EW_ADMIN_ADDR": admin}
	for k, v := range extra {
		env[k] = v
	}
	log, err := os.Create(filepath.Join(s.logs, name+".log")) // #nosec G304 -- log directory of the run
	if err != nil {
		t.Fatal(err)
	}
	p.cmd = exec.CommandContext(context.Background(), s.bin(binary), args...) // #nosec G204 -- binary built by the harness
	p.cmd.Dir, p.cmd.Env, p.cmd.Stdout, p.cmd.Stderr = s.tmp, s.environ(env), log, log
	if err := p.cmd.Start(); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	go func() { _ = p.cmd.Wait(); _ = log.Close(); close(p.done) }()
	t.Cleanup(p.Stop)
	client := http.Client{Timeout: 5 * time.Second}
	last := "no answer"
	ok := Until(2*time.Minute, 200*time.Millisecond, func() bool {
		select {
		case <-p.done:
			t.Fatalf("%s exited, see %s", name, log.Name())
		default:
		}
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+admin+"/readyz", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req) // #nosec G704 -- loopback address of a process of the harness
		if err != nil {
			return false
		}
		defer func() { _ = resp.Body.Close() }()
		last = resp.Status
		return resp.StatusCode == http.StatusOK
	})
	if !ok {
		t.Fatalf("%s is not ready (%s), see %s", name, last, log.Name())
	}
	return p
}

func freeAddr(t testing.TB) string {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

// RealtimeNode starts one more gateway node with its own configuration, stopped at the end of the test, and returns its
// WebSocket URL.
func (s *Stack) RealtimeNode(t *testing.T, id string, env map[string]string) string {
	t.Helper()
	e := map[string]string{"EW_NODE_ID": id}
	for k, v := range env {
		e[k] = v
	}
	return "ws://" + s.process(t, "realtime", id, e).http + "/realtime/v1"
}

// Gateway starts the public gateway (APISIX with the committed standalone routes and plugins) in front of core-api and
// returns its base URL. Only the address of the upstream differs from the file of the repository.
func (s *Stack) Gateway(t *testing.T) string {
	t.Helper()
	routes, err := os.ReadFile(filepath.Join(s.root, "deploy", "apisix", "standalone", "public", "apisix.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	_, port, err := net.SplitHostPort(s.core)
	if err != nil {
		t.Fatal(err)
	}
	const upstream = "- host: core-api\n        port: 8100\n"
	if !bytes.Contains(routes, []byte(upstream)) {
		t.Fatalf("no upstream core-api in the public routes")
	}
	routes = bytes.ReplaceAll(routes, []byte(upstream), []byte("- host: host.docker.internal\n        port: "+port+"\n"))
	file := filepath.Join(s.tmp, "apisix.yaml")
	if err := os.WriteFile(file, routes, 0o644); err != nil { // #nosec G306 -- read by the user of the container
		t.Fatal(err)
	}
	h := &tb{}
	s.apisixRoutes = filepath.ToSlash(file)
	s.compose(h, "up", "-d", "--wait", "apisix")
	_, port, err = net.SplitHostPort(strings.TrimSpace(s.compose(h, "port", "apisix", "9080")))
	if err != nil {
		t.Fatal(err)
	}
	return "http://localhost:" + port // EW_PORTAL_HOST of the committed routes
}

// RunJob runs a scheduled job once with the worker binary (`worker --job=<name> --once`).
func (s *Stack) RunJob(t *testing.T, name string) {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), s.bin("worker"), "--job="+name, "--once") // #nosec G204 -- binary built by the harness
	cmd.Dir, cmd.Env = s.tmp, s.environ(nil)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("job %s: %v\n%s", name, err, out)
	}
	t.Logf("%s", bytes.TrimSpace(out))
}

// DB is the superuser connection to the database of a module: to read what the binaries stored and to seed what no API
// makes (the first System Admin, a last login in the past). It bypasses RLS and is never a path of the product.
func (s *Stack) DB(module string) *sql.DB {
	if db, ok := s.dbs.Load(module); ok {
		return db.(*sql.DB)
	}
	db, err := sql.Open("pgx", s.dsn("postgres", module))
	if err != nil {
		panic(err)
	}
	if prev, loaded := s.dbs.LoadOrStore(module, db); loaded {
		_ = db.Close()
		return prev.(*sql.DB)
	}
	return db
}

// Publish sends a realtime envelope on the channel of a user as a module does: to replay a message that arrives late.
func (s *Stack) Publish(t *testing.T, user uuid.UUID, typ string, payload map[string]any) {
	t.Helper()
	vk, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{s.env["EW_VALKEY_ADDR"]}, DisableCache: true})
	if err != nil {
		t.Fatal(err)
	}
	defer vk.Close()
	m, err := rt.NewMessage(typ, payload, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := (rt.Publisher{C: vk}).Publish(context.Background(), rt.UserChannel(user), m); err != nil {
		t.Fatal(err)
	}
}

// Until polls cond every step until it holds or d elapses.
func Until(d, step time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(step)
	}
	return true
}
