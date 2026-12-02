package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const (
	aiPreferenceID      = "6f1c2a3b-4d5e-4f60-8a7b-9c0d1e2f3a4b"
	aiPreferenceUserID  = "0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"
	aiPreferenceJSONDoc = `{"id":"` + aiPreferenceID + `","content":"Answer in Spanish","scope":"project","userId":null,"projectId":"p1","source":"api","createdAt":"2026-12-01T00:00:00.000Z","updatedAt":"2026-12-02T00:00:00.000Z","future":true}`
)

func TestListAIPreferences(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, `{"data":[`+aiPreferenceJSONDoc+`],"nextCursor":"next"}`))
	page, err := server.client(t).ListAIPreferences(context.Background(), AIPreferenceListOptions{
		ListOptions: ListOptions{Limit: 25, Cursor: "c1"}, Scope: AIPreferenceScopeProject, ProjectID: "p1",
	})
	if err != nil {
		t.Fatalf("ListAIPreferences: %v", err)
	}
	req, body := server.last(t)
	if req.Method != http.MethodGet || req.URL.Path != BasePath+AIPreferencesPath || body != "" {
		t.Errorf("request = %s %s body %q", req.Method, req.URL.Path, body)
	}
	q := req.URL.Query()
	if q.Get("limit") != "25" || q.Get("cursor") != "c1" || q.Get("scope") != "project" || q.Get("projectId") != "p1" {
		t.Errorf("query = %q", req.URL.RawQuery)
	}
	if len(page.Data) != 1 || page.NextCursor != "next" {
		t.Fatalf("page = %+v", page)
	}
	p := page.Data[0]
	if p.ID != aiPreferenceID || p.Scope != "project" || p.ProjectID == nil || *p.ProjectID != "p1" || p.UserID != nil || p.Source != "api" {
		t.Errorf("preference = %+v", p)
	}
	out, err := json.Marshal(p)
	if err != nil || !strings.Contains(string(out), `"future":true`) {
		t.Errorf("marshal = %s, %v; want the verbatim document", out, err)
	}
	if got := p.Request(); got.Content != "Answer in Spanish" || got.Scope != "project" || *got.ProjectID != "p1" || got.UserID != nil {
		t.Errorf("Request() = %+v", got)
	}
}

func TestListAIPreferencesValidatesBeforeTransport(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, `{}`))
	client := server.client(t)
	for _, opts := range []AIPreferenceListOptions{
		{ListOptions: ListOptions{Limit: 251}},
		{Scope: "team"},
		{ProjectID: " p1"},
		{ProjectID: strings.Repeat("p", 37)},
	} {
		if _, err := client.ListAIPreferences(context.Background(), opts); err == nil {
			t.Errorf("%+v accepted", opts)
		}
	}
	if len(server.requests) != 0 {
		t.Errorf("validation sent %d requests", len(server.requests))
	}
}

func TestAIPreferenceCRUD(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, aiPreferenceJSONDoc))
	client := server.client(t)
	ctx := context.Background()

	if _, err := client.GetAIPreference(ctx, aiPreferenceID); err != nil {
		t.Fatalf("GetAIPreference: %v", err)
	}
	if req, _ := server.last(t); req.Method != http.MethodGet || req.URL.Path != BasePath+"/ai-preferences/"+aiPreferenceID {
		t.Errorf("get = %s %s", req.Method, req.URL.Path)
	}

	project := "p1"
	create := AIPreferenceRequest{Content: "Answer in Spanish", Scope: AIPreferenceScopeProject, ProjectID: &project}
	if _, err := client.CreateAIPreference(ctx, create, IdempotencyKey("pref-key")); err != nil {
		t.Fatalf("CreateAIPreference: %v", err)
	}
	req, body := server.last(t)
	if req.Method != http.MethodPost || req.URL.Path != BasePath+AIPreferencesPath || body != `{"content":"Answer in Spanish","scope":"project","projectId":"p1"}` {
		t.Errorf("create = %s %s body %s", req.Method, req.URL.Path, body)
	}
	if req.Header.Get(IdempotencyKeyHeader) != "pref-key" {
		t.Errorf("idempotency header = %q", req.Header.Get(IdempotencyKeyHeader))
	}

	user := aiPreferenceUserID
	update := AIPreferenceRequest{Content: "Answer in French", Scope: AIPreferenceScopeUser, UserID: &user}
	if _, err := client.UpdateAIPreference(ctx, aiPreferenceID, update); err != nil {
		t.Fatalf("UpdateAIPreference: %v", err)
	}
	req, body = server.last(t)
	if req.Method != http.MethodPut || req.URL.Path != BasePath+"/ai-preferences/"+aiPreferenceID ||
		body != `{"content":"Answer in French","scope":"user","userId":"`+aiPreferenceUserID+`"}` {
		t.Errorf("update = %s %s body %s", req.Method, req.URL.Path, body)
	}
}

func TestDeleteAIPreference(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusNoContent, ""))
	if err := server.client(t).DeleteAIPreference(context.Background(), aiPreferenceID); err != nil {
		t.Fatalf("DeleteAIPreference: %v", err)
	}
	if req, _ := server.last(t); req.Method != http.MethodDelete || req.URL.Path != BasePath+"/ai-preferences/"+aiPreferenceID {
		t.Errorf("delete = %s %s", req.Method, req.URL.Path)
	}
}

func TestAIPreferenceValidatesBeforeTransport(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, aiPreferenceJSONDoc))
	client := server.client(t)
	ctx := context.Background()
	text := func(s string) *string { return &s }
	for _, id := range []string{"", "pref-1", " " + aiPreferenceID} {
		if _, err := client.GetAIPreference(ctx, id); err == nil {
			t.Errorf("GetAIPreference(%q) accepted", id)
		}
		if err := client.DeleteAIPreference(ctx, id); err == nil {
			t.Errorf("DeleteAIPreference(%q) accepted", id)
		}
		if _, err := client.UpdateAIPreference(ctx, id, AIPreferenceRequest{Content: "x", Scope: "instance"}); err == nil {
			t.Errorf("UpdateAIPreference(%q) accepted", id)
		}
	}
	for _, request := range []AIPreferenceRequest{
		{},
		{Content: "x"},
		{Content: " ", Scope: "user"},
		{Content: strings.Repeat("é", MaxAIPreferenceContent+1), Scope: "user"},
		{Content: "x", Scope: "team"},
		{Content: "x", Scope: "project"},
		{Content: "x", Scope: "project", ProjectID: text("p1"), UserID: text(aiPreferenceUserID)},
		{Content: "x", Scope: "project", ProjectID: text(strings.Repeat("p", 37))},
		{Content: "x", Scope: "user", ProjectID: text("p1")},
		{Content: "x", Scope: "user", UserID: text("not-a-uuid")},
		{Content: "x", Scope: "instance", UserID: text(aiPreferenceUserID)},
	} {
		if _, err := client.CreateAIPreference(ctx, request); err == nil {
			t.Errorf("%+v accepted", request)
		}
	}
	if len(server.requests) != 0 {
		t.Errorf("validation sent %d requests", len(server.requests))
	}
	if err := (AIPreferenceRequest{Content: strings.Repeat("é", MaxAIPreferenceContent), Scope: "instance"}).Validate(); err != nil {
		t.Errorf("2000 characters rejected: %v", err)
	}
}
