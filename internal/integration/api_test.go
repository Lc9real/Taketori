package integration

import (
	"encoding/json"
	"fmt"
	"github.com/Lc9real/Taketori/internal/auth"
	"github.com/Lc9real/Taketori/internal/session"
	"github.com/Lc9real/Taketori/internal/testutil"
	"github.com/Lc9real/Taketori/internal/user"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	d := testutil.DB(t)
	ur := user.NewRepository(d.DB)
	a := auth.NewHandler(auth.NewService(ur))
	u := user.NewHandler(user.NewService(ur))
	s := session.NewHandler(session.NewService(session.NewRepository(d.DB)))
	m := http.NewServeMux()
	m.HandleFunc("POST /api/login", a.Login)
	for path, h := range map[string]http.HandlerFunc{"POST /api/logout": a.Logout, "POST /api/users/create": u.CreateUser, "POST /api/users/current": u.GetCurrentUser, "GET /api/users": u.GetUsers, "POST /api/users/assign": u.AssignRoleToUser, "DELETE /api/users/role": u.RemoveRole, "POST /api/users/changePassword": u.ChangePassword, "POST /api/sessions/start": s.StartSession, "POST /api/sessions/trial": s.FinishTrialCreateNext, "POST /api/sessions/finish": s.FinishSession, "GET /api/sessions/{sessionId}": s.GetSession, "GET /api/users/{userId}/sessions": s.GetSessions} {
		m.Handle(path, auth.Middleware(ur)(h))
	}
	call := func(method, path, token, body string, want int) []byte {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w.Body.Bytes()
	}
	login := func(name, pass string) string {
		t.Helper()
		var v struct {
			Token string `json:"token"`
		}
		testutil.OK(t, json.Unmarshal(call("POST", "/api/login", "", fmt.Sprintf(`{"username":%q,"password":%q}`, name, pass), 200), &v))
		if v.Token == "" {
			t.Fatal("empty token")
		}
		return v.Token
	}
	call("POST", "/api/login", "", "{", 400)
	call("POST", "/api/login", "", `{"username":"Admin","password":"wrong"}`, 401)
	call("GET", "/api/users", "", "", 401)
	call("GET", "/api/users", "invalid", "", 401)
	admin := login("Admin", "AdminPassword123")
	var created user.UserCreationResponse
	testutil.OK(t, json.Unmarshal(call("POST", "/api/users/create", admin, `{"username":"alice","password":"hash"}`, 200), &created))
	client := login("alice", "hash")
	call("GET", "/api/users", client, "", 403)
	call("POST", "/api/users/create", client, `{"username":"bob","password":"hash"}`, 403)
	body := call("POST", "/api/users/current", client, "", 200)
	var current user.UserResponse
	testutil.OK(t, json.Unmarshal(body, &current))
	if current.Id != created.Id || strings.Contains(strings.ToLower(string(body)), "password") || strings.Contains(strings.ToLower(string(body)), "token") {
		t.Fatal(string(body))
	}
	call("GET", "/api/users", admin, "", 200)
	role := fmt.Sprintf(`{"id":%d,"role":"admin"}`, created.Id)
	call("POST", "/api/users/assign", admin, role, 204)
	call("GET", "/api/users", client, "", 200)
	call("DELETE", "/api/users/role", admin, role, 204)
	call("GET", "/api/users", client, "", 403)
	var start session.SessionCreationResponse
	testutil.OK(t, json.Unmarshal(call("POST", "/api/sessions/start", client, "", 200), &start))
	call("POST", "/api/sessions/trial", client, "{", 400)
	trial := func(n int) string {
		return fmt.Sprintf(`{"session_id":%d,"learning_time_ms":100,"recall_time_ms":200,"recalled_number":%d}`, start.SessionId, n)
	}
	var next session.FinishTrialResponse
	testutil.OK(t, json.Unmarshal(call("POST", "/api/sessions/trial", client, trial(start.Number), 200), &next))
	var done session.FinishSessionResponse
	testutil.OK(t, json.Unmarshal(call("POST", "/api/sessions/finish", client, trial(next.Number), 200), &done))
	if done.Status != "completed" {
		t.Fatal(done)
	}
	call("GET", fmt.Sprintf("/api/sessions/%d", start.SessionId), client, "", 200)
	call("GET", fmt.Sprintf("/api/users/%d/sessions", created.Id), admin, "", 200)
	call("POST", "/api/users/changePassword", client, `{"old_password":"hash","password":"new"}`, 204)
	call("POST", "/api/logout", client, "", 204)
	call("POST", "/api/users/current", client, "", 401)
	login("alice", "new")
}
