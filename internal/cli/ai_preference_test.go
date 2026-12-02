package cli

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SomeoneWithOptions/n8n-cli/internal/n8n"
)

const (
	cliAIPreferenceID   = "6f1c2a3b-4d5e-4f60-8a7b-9c0d1e2f3a4b"
	cliAIPreferenceUser = "0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"
	cliAIPreference     = `{"id":"` + cliAIPreferenceID + `","content":"Answer in Spanish","scope":"project","userId":null,"projectId":"p1","source":"api","createdAt":"2026-12-01T00:00:00.000Z","updatedAt":"2026-12-02T00:00:00.000Z"}`
)

func aiPreferenceFixture(t *testing.T, body string) *fixture {
	t.Helper()
	f := newFixture(t)
	f.login()
	f.body = body
	return f
}

func TestAIPreferenceList(t *testing.T) {
	long := `{"id":"` + cliAIPreferenceUser + `","content":"` + strings.Repeat("word ", 40) + `","scope":"user","userId":"u1","projectId":null,"source":"ui","createdAt":"x","updatedAt":"y"}`
	f := aiPreferenceFixture(t, `{"data":[`+cliAIPreference+`,`+long+`],"nextCursor":"next"}`)
	got := f.run("ai-preference", "list", "--scope", "project", "--project-id", "p1", "--limit", "10")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	for _, want := range []string{"ID", "SCOPE", "OWNER", cliAIPreferenceID, "project p1", "user u1", "Answer in Spanish", "...", "Next cursor:"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout missing %q:\n%s", want, got.stdout)
		}
	}
	req := f.lastRequest()
	q := req.URL.Query()
	if req.URL.Path != n8n.BasePath+n8n.AIPreferencesPath || q.Get("scope") != "project" || q.Get("projectId") != "p1" || q.Get("limit") != "10" {
		t.Errorf("request = %s", req.URL)
	}
	if got = f.run("ai-preference", "list", "--quiet"); got.code != ExitSuccess || strings.TrimSpace(got.stdout) != cliAIPreferenceID+"\n"+cliAIPreferenceUser {
		t.Errorf("quiet = %+v", got)
	}
	if got = f.run("ai-preference", "list", "--output", "json"); got.code != ExitSuccess || !strings.Contains(got.stdout, `"nextCursor": "next"`) {
		t.Errorf("json = %+v", got)
	}
	before := f.requestCount()
	for _, args := range [][]string{
		{"ai-preference", "list", "--scope", "team"},
		{"ai-preference", "list", "--limit", "251"},
		{"ai-preference", "list", "--project-id", strings.Repeat("p", 37)},
	} {
		if got := f.run(args...); got.code == ExitSuccess || f.requestCount() != before {
			t.Errorf("%v accepted: %+v", args, got)
		}
	}
	f.body = `{"data":[],"nextCursor":null}`
	if got = f.run("ai-preference", "list"); got.code != ExitSuccess || !strings.Contains(got.stderr, "No AI preferences") {
		t.Errorf("empty = %+v", got)
	}
}

func TestAIPreferenceGet(t *testing.T) {
	f := aiPreferenceFixture(t, cliAIPreference)
	got := f.run("ai-preference", "get", cliAIPreferenceID)
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	for _, want := range []string{"AI preference:", "Scope:", "project", "Project:", "p1", "Source:", "api", "Answer in Spanish"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout missing %q:\n%s", want, got.stdout)
		}
	}
	if path := f.lastRequest().URL.Path; path != n8n.BasePath+"/ai-preferences/"+cliAIPreferenceID {
		t.Errorf("path = %s", path)
	}
	if got = f.run("ai-preference", "get", cliAIPreferenceID, "--output", "json"); got.code != ExitSuccess || !sameJSON(t, got.stdout, cliAIPreference) {
		t.Errorf("json = %+v", got)
	}
	before := f.requestCount()
	if got = f.run("ai-preference", "get", "pref-1"); got.code == ExitSuccess || !strings.Contains(got.stderr, "UUID") || f.requestCount() != before {
		t.Errorf("bad id = %+v", got)
	}
}

func TestAIPreferenceCreate(t *testing.T) {
	f := aiPreferenceFixture(t, "")
	f.respond(http.StatusCreated, cliAIPreference)
	got := f.run("ai-preference", "create", "--scope", "project", "--project-id", "p1", "--content", "Answer in Spanish")
	if got.code != ExitSuccess || !strings.Contains(got.stdout, "Created:") {
		t.Fatalf("create = %+v", got)
	}
	req := f.lastRequest()
	if req.Method != http.MethodPost || req.URL.Path != n8n.BasePath+n8n.AIPreferencesPath {
		t.Errorf("request = %s %s", req.Method, req.URL.Path)
	}
	if body := f.lastBody(); body != `{"content":"Answer in Spanish","scope":"project","projectId":"p1"}` {
		t.Errorf("body = %s", body)
	}

	// A get response seeds a copy: read-only fields are dropped and reported,
	// flags override the document, and a scope change clears the project.
	path := filepath.Join(t.TempDir(), "preference.json")
	if err := os.WriteFile(path, []byte(cliAIPreference), 0o600); err != nil {
		t.Fatal(err)
	}
	got = f.run("ai-preference", "create", "--input", path, "--scope", "instance")
	if got.code != ExitSuccess {
		t.Fatalf("copy = %+v", got)
	}
	if body := f.lastBody(); body != `{"content":"Answer in Spanish","scope":"instance"}` {
		t.Errorf("copy body = %s", body)
	}
	for _, field := range n8n.AIPreferenceReadOnlyFields {
		if !strings.Contains(got.stderr, "Dropped read-only field "+field+".") {
			t.Errorf("stderr missing dropped %s:\n%s", field, got.stderr)
		}
	}
	if strings.Contains(got.stdout, "Dropped") {
		t.Errorf("diagnostics leaked to stdout: %s", got.stdout)
	}

	before := f.requestCount()
	for _, args := range [][]string{
		{"ai-preference", "create", "--content", "x"},
		{"ai-preference", "create", "--scope", "user"},
		{"ai-preference", "create", "--scope", "project", "--content", "x"},
		{"ai-preference", "create", "--scope", "user", "--content", "x", "--user-id", "u1"},
		{"ai-preference", "create", "--scope", "instance", "--content", "x", "--project-id", "p1"},
		{"ai-preference", "create", "--scope", "user", "--content", strings.Repeat("x", 2001)},
		{"ai-preference", "create", "--input", "-", "--scope", "user"},
		{"ai-preference", "create", "--scope", "user", "--content", "x", "--idempotency-key", "bad key"},
	} {
		if got := f.run(args...); got.code == ExitSuccess || f.requestCount() != before {
			t.Errorf("%v accepted: %+v", args, got)
		}
	}
	f.stdin = `{"content":"a","scope":"user","unknown":1}`
	if got := f.run("ai-preference", "create", "--input", "-", "--yes"); got.code == ExitSuccess || !strings.Contains(got.stderr, "writable fields") || f.requestCount() != before {
		t.Errorf("unknown field = %+v", got)
	}
	f.stdin = `{"content":"a","scope":"user","userId":"` + cliAIPreferenceUser + `"}`
	if got := f.run("ai-preference", "create", "--input", "-", "--yes"); got.code != ExitSuccess || f.lastBody() != `{"content":"a","scope":"user","userId":"`+cliAIPreferenceUser+`"}` {
		t.Errorf("stdin = %+v body %s", got, f.lastBody())
	}
}

func TestAIPreferenceUpdateOverlaysCurrent(t *testing.T) {
	f := aiPreferenceFixture(t, "")
	f.route = func(r *http.Request, _ int) (int, string) { return http.StatusOK, cliAIPreference }
	got := f.run("ai-preference", "update", cliAIPreferenceID, "--content", "Answer in French")
	if got.code != ExitSuccess || !strings.Contains(got.stdout, "Updated:") {
		t.Fatalf("update = %+v", got)
	}
	if !strings.Contains(got.stderr, "keep the current value") {
		t.Errorf("stderr = %s", got.stderr)
	}
	if first := f.request(f.requestCount() - 2); first.Method != http.MethodGet {
		t.Errorf("first request = %s, want the current preference read", first.Method)
	}
	req := f.lastRequest()
	if req.Method != http.MethodPut || req.URL.Path != n8n.BasePath+"/ai-preferences/"+cliAIPreferenceID {
		t.Errorf("request = %s %s", req.Method, req.URL.Path)
	}
	if body := f.lastBody(); body != `{"content":"Answer in French","scope":"project","projectId":"p1"}` {
		t.Errorf("body = %s", body)
	}

	// A scope move clears the project the new scope does not use.
	got = f.run("ai-preference", "update", cliAIPreferenceID, "--scope", "user", "--user-id", cliAIPreferenceUser)
	if got.code != ExitSuccess || f.lastBody() != `{"content":"Answer in Spanish","scope":"user","userId":"`+cliAIPreferenceUser+`"}` {
		t.Errorf("move = %+v body %s", got, f.lastBody())
	}

	// --input is the full body: no read first.
	path := filepath.Join(t.TempDir(), "preference.json")
	if err := os.WriteFile(path, []byte(cliAIPreference), 0o600); err != nil {
		t.Fatal(err)
	}
	before := f.requestCount()
	got = f.run("ai-preference", "update", cliAIPreferenceID, "--input", path, "--content", "Edited")
	if got.code != ExitSuccess || f.requestCount() != before+1 || f.lastBody() != `{"content":"Edited","scope":"project","projectId":"p1"}` {
		t.Errorf("input = %+v body %s", got, f.lastBody())
	}

	before = f.requestCount()
	for _, args := range [][]string{
		{"ai-preference", "update", cliAIPreferenceID},
		{"ai-preference", "update", "pref-1", "--content", "x"},
		{"ai-preference", "update", cliAIPreferenceID, "--scope", "team"},
		{"ai-preference", "update", cliAIPreferenceID, "--content", ""},
		{"ai-preference", "update", cliAIPreferenceID, "--user-id", "u1"},
		{"ai-preference", "update", cliAIPreferenceID, "--input", "-", "--content", "x"},
	} {
		if got := f.run(args...); got.code == ExitSuccess || f.requestCount() != before {
			t.Errorf("%v accepted: %+v", args, got)
		}
	}
	// A combination the overlay makes invalid stops after the read, before the write.
	if got := f.run("ai-preference", "update", cliAIPreferenceID, "--user-id", cliAIPreferenceUser); got.code == ExitSuccess || f.requestCount() != before+1 {
		t.Errorf("project with user = %+v", got)
	}
}

func TestAIPreferenceDelete(t *testing.T) {
	f := aiPreferenceFixture(t, "")
	f.respond(http.StatusNoContent, "")
	f.interactive = false
	before := f.requestCount()
	if got := f.run("ai-preference", "delete", cliAIPreferenceID); got.code == ExitSuccess || !strings.Contains(got.stderr, "--yes") || f.requestCount() != before {
		t.Fatalf("without --yes = %+v", got)
	}
	got := f.run("ai-preference", "delete", cliAIPreferenceID, "--yes", "--output", "json")
	if got.code != ExitSuccess || !sameJSON(t, got.stdout, `{"action":"deleted","id":"`+cliAIPreferenceID+`"}`) {
		t.Fatalf("delete = %+v", got)
	}
	if req := f.lastRequest(); req.Method != http.MethodDelete || req.URL.Path != n8n.BasePath+"/ai-preferences/"+cliAIPreferenceID {
		t.Errorf("request = %s %s", req.Method, req.URL.Path)
	}
}

func TestAIPreferenceErrors(t *testing.T) {
	f := aiPreferenceFixture(t, "")
	f.respond(http.StatusNotFound, `{"message":"Not Found"}`)
	if got := f.run("ai-preference", "list"); got.code == ExitSuccess || !strings.Contains(got.stderr, "n8n 2.50 or later") {
		t.Errorf("route 404 = %+v", got)
	}
	f.respond(http.StatusNotFound, `{"message":"AI preference not found","code":"NOT_FOUND"}`)
	if got := f.run("ai-preference", "get", cliAIPreferenceID); got.code == ExitSuccess || !strings.Contains(got.stderr, "n8n ai-preference list") {
		t.Errorf("preference 404 = %+v", got)
	}
	f.respond(http.StatusForbidden, `{"message":"Forbidden"}`)
	if got := f.run("ai-preference", "delete", cliAIPreferenceID, "--yes"); got.code == ExitSuccess || !strings.Contains(got.stderr, "aiPreference:delete") {
		t.Errorf("403 = %+v", got)
	}
	f.respond(http.StatusConflict, `{"message":"A preference with this content already exists"}`)
	if got := f.run("ai-preference", "create", "--scope", "instance", "--content", "x"); got.code == ExitSuccess || !strings.Contains(got.stderr, "same text") {
		t.Errorf("409 = %+v", got)
	}
}
