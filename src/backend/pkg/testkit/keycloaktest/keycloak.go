// Package keycloaktest is a TEST DOUBLE of Keycloak (R17) for the tests that run the binaries end to end (cmd/worker,
// test/e2e): the Admin REST API calls and the token endpoint used by module identity, in memory. It checks no password,
// signs tokens with the issuer of the test and is never a production path.
package keycloaktest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// Logger is the part of testing.TB used to report the calls the double does not know.
type Logger interface {
	Logf(format string, args ...any)
}

// Server is the double: users, Organizations and user sessions in memory.
type Server struct {
	srv      *httptest.Server
	issue    func(client, sub, sid string) string
	mu       sync.Mutex
	users    map[string]map[string]any // id → user representation
	orgs     map[string]map[string]any // id → organization representation
	sessions map[string]string         // sid → user id, until the session is deleted or the user logged out
}

const (
	realm         = "/realms/eduworld/protocol/openid-connect"
	admin         = "/admin/realms/eduworld"
	refreshPrefix = "test-double-refresh-"
)

// New starts the double; issue signs the access token of a grant (client = client_id of the request, sub = Keycloak id, sid =
// user session).
func New(l Logger, issue func(client, sub, sid string) string) *Server {
	k := &Server{issue: issue, users: map[string]map[string]any{}, orgs: map[string]map[string]any{}, sessions: map[string]string{}}
	mux := http.NewServeMux()
	mux.HandleFunc(realm+"/token", k.token)
	mux.HandleFunc(realm+"/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.ParseForm() == nil {
			k.mu.Lock()
			delete(k.sessions, strings.TrimPrefix(r.PostForm.Get("refresh_token"), refreshPrefix))
			k.mu.Unlock()
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc(admin+"/users", k.usersCollection)
	mux.HandleFunc(admin+"/users/", k.user)
	mux.HandleFunc(admin+"/sessions/", func(w http.ResponseWriter, r *http.Request) {
		sid := strings.TrimPrefix(r.URL.Path, admin+"/sessions/")
		k.mu.Lock()
		_, ok := k.sessions[sid]
		delete(k.sessions, sid)
		k.mu.Unlock()
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc(admin+"/roles/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, admin+"/roles/")
		writeJSON(w, http.StatusOK, map[string]any{"id": "role-" + name, "name": name})
	})
	mux.HandleFunc(admin+"/organizations", k.organizations)
	mux.HandleFunc(admin+"/organizations/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet { // members of an Organization, Organizations of a member: none kept
			writeJSON(w, http.StatusOK, []any{})
			return
		}
		w.WriteHeader(http.StatusCreated)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		l.Logf("fake Keycloak: unhandled %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	})
	k.srv = httptest.NewServer(mux)
	return k
}

// Close stops the double.
func (k *Server) Close() { k.srv.Close() }

// AdminBaseURL is EW_KC_ADMIN_BASE_URL.
func (k *Server) AdminBaseURL() string { return k.srv.URL + admin }

// AddUser adds an account that no Admin API call creates (the first System Admin): id is its Keycloak id.
func (k *Server) AddUser(id, username string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.users[id] = map[string]any{"id": id, "username": username, "enabled": true}
}

// Enabled reports the enabled flag of username (false when the user is unknown).
func (k *Server) Enabled(username string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	u := k.users[k.idOf(username)]
	return u != nil && u["enabled"] != false
}

// Sessions is the number of open user sessions of username.
func (k *Server) Sessions(username string) int {
	k.mu.Lock()
	defer k.mu.Unlock()
	id, n := k.idOf(username), 0
	for _, u := range k.sessions {
		if id != "" && u == id {
			n++
		}
	}
	return n
}

// token answers client_credentials, password (the password of a known user is accepted as is, the double keeps none) and
// refresh_token (single node, no rotation check: the rotation under test is the one of module identity).
func (k *Server) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	switch r.PostForm.Get("grant_type") {
	case "client_credentials":
		writeJSON(w, http.StatusOK, map[string]any{"access_token": "test-double-admin-token", "expires_in": 300})
	case "password":
		id := k.idOf(r.PostForm.Get("username"))
		if id == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid_grant", "error_description": "Invalid user credentials"})
			return
		}
		if k.users[id]["enabled"] == false {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_grant", "error_description": "Account disabled"})
			return
		}
		sid := "sid-" + uuid.NewString()
		k.sessions[sid] = id
		k.tokens(w, r.PostForm.Get("client_id"), id, sid)
	case "refresh_token":
		sid := strings.TrimPrefix(r.PostForm.Get("refresh_token"), refreshPrefix)
		id, ok := k.sessions[sid]
		if !ok || k.users[id]["enabled"] == false {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_grant", "error_description": "Session not active"})
			return
		}
		k.tokens(w, r.PostForm.Get("client_id"), id, sid)
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "unsupported_grant_type"})
	}
}

func (k *Server) tokens(w http.ResponseWriter, client, id, sid string) {
	writeJSON(w, http.StatusOK, map[string]any{"access_token": k.issue(client, id, sid), "refresh_token": refreshPrefix + sid,
		"expires_in": 300, "refresh_expires_in": 1800, "session_state": sid, "token_type": "Bearer"})
}

func (k *Server) usersCollection(w http.ResponseWriter, r *http.Request) {
	k.mu.Lock()
	defer k.mu.Unlock()
	switch r.Method {
	case http.MethodPost:
		var u map[string]any
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for _, o := range k.users {
			if o["username"] == u["username"] {
				w.WriteHeader(http.StatusConflict)
				return
			}
		}
		delete(u, "credentials") // the password is accepted and never kept
		id := uuid.NewString()
		u["id"] = id
		k.users[id] = u
		w.Header().Set("Location", "http://"+r.Host+admin+"/users/"+id)
		w.WriteHeader(http.StatusCreated)
	case http.MethodGet:
		q := r.URL.Query()
		out := []any{}
		for _, u := range k.users {
			switch {
			case q.Get("username") != "":
				if u["username"] == q.Get("username") {
					out = append(out, u)
				}
			case q.Get("q") != "":
				name, value, _ := strings.Cut(q.Get("q"), ":")
				if attrs, ok := u["attributes"].(map[string]any); ok {
					if v, ok := attrs[name].([]any); ok && len(v) > 0 && v[0] == value {
						out = append(out, u)
					}
				}
			}
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func (k *Server) user(w http.ResponseWriter, r *http.Request) {
	k.mu.Lock()
	defer k.mu.Unlock()
	id, sub, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, admin+"/users/"), "/")
	u, ok := k.users[id]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	switch {
	case sub == "" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, u)
	case sub == "" && r.Method == http.MethodPut:
		var nu map[string]any
		if err := json.NewDecoder(r.Body).Decode(&nu); err == nil {
			nu["id"] = id
			k.users[id] = nu
		}
		w.WriteHeader(http.StatusNoContent)
	case sub == "logout":
		for sid, owner := range k.sessions {
			if owner == id {
				delete(k.sessions, sid)
			}
		}
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodGet: // role-mappings/realm: none kept
		writeJSON(w, http.StatusOK, []any{})
	default: // reset-password, role-mappings/realm, execute-actions-email
		w.WriteHeader(http.StatusNoContent)
	}
}

func (k *Server) organizations(w http.ResponseWriter, r *http.Request) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if r.Method == http.MethodPost {
		var o map[string]any
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		id := uuid.NewString()
		o["id"] = id
		k.orgs[id] = o
		w.Header().Set("Location", "http://"+r.Host+admin+"/organizations/"+id)
		w.WriteHeader(http.StatusCreated)
		return
	}
	out := []any{}
	for _, o := range k.orgs {
		out = append(out, o)
	}
	writeJSON(w, http.StatusOK, out)
}

// idOf returns the id of username, "" when unknown (k.mu held).
func (k *Server) idOf(username string) string {
	for id, u := range k.users {
		if u["username"] == username {
			return id
		}
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
