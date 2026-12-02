package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// promotionEnvChanges250JSON is an n8n 2.50 whole-instance Apply preview.
const promotionEnvChanges250JSON = `{
  "commitSha":"` + selectionSHA + `",
  "source":{"environmentId":"` + testEnvironmentID + `","branchName":"main"},
  "environment":{"name":"prod","providerType":"gitlab","future":true},
  "resources":[
    {"key":"project:p7","type":"project","id":"p7","name":"Legacy","parentKey":null,"change":"deleted","selectable":false,"revision":{"before":"c","after":null}}
  ],
  "dependencies":[],
  "check":{"missingProjects":[],"missingBindings":[],"accessRequirements":[],"warnings":[],
    "conflicts":[{"kind":"project","code":"project-deletion","project":{"id":"p7","name":"Legacy"}}],
    "movedWorkflows":[],"movedFolders":[]},
  "revision":"` + preview249Revision + `"
}`

func TestGetPromotionEnvironmentChanges(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, promotionEnvChanges250JSON))
	result, err := server.client(t).GetPromotionEnvironmentChanges(context.Background(), testEnvironmentID)
	if err != nil {
		t.Fatalf("GetPromotionEnvironmentChanges: %v", err)
	}
	req, body := server.last(t)
	if req.Method != http.MethodGet || req.URL.Path != BasePath+"/promotions/environments/"+testEnvironmentID+"/changes" || body != "" {
		t.Errorf("request = %s %s body %q", req.Method, req.URL.Path, body)
	}
	if result.Environment == nil || result.Environment.Name != "prod" || result.Environment.ProviderType != "gitlab" || result.Environment.CreateBranchOnPromotion != nil {
		t.Errorf("environment = %+v", result.Environment)
	}
	if result.Revision != preview249Revision || len(result.Changed()) != 1 || result.Check == nil || result.Check.Empty() {
		t.Errorf("result = %+v", result)
	}
	out, err := json.Marshal(result)
	if err != nil || !strings.Contains(string(out), `"future":true`) {
		t.Errorf("marshal = %s, %v; want the verbatim document", out, err)
	}

	if _, err := server.client(t).GetPromotionEnvironmentChanges(context.Background(), "env-1"); err == nil || len(server.requests) != 1 {
		t.Errorf("a non-UUID environment ID was sent: %v", err)
	}
}

func TestGetPromotionEnvironmentChangeDetails(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, `{"details":[{"key":"project:p7","type":"project","before":{"id":"p7","name":"Legacy"},"after":null,"revision":{"before":"c","after":null}}],"missingKeys":[]}`))
	sha := selectionSHA
	result, err := server.client(t).GetPromotionEnvironmentChangeDetails(context.Background(), testEnvironmentID, PromotionChangeDetailsRequest{CommitSHA: &sha, Keys: []string{"project:p7"}})
	if err != nil {
		t.Fatalf("GetPromotionEnvironmentChangeDetails: %v", err)
	}
	req, body := server.last(t)
	if req.Method != http.MethodPost || req.URL.Path != BasePath+"/promotions/environments/"+testEnvironmentID+"/changes/details" {
		t.Errorf("request = %s %s", req.Method, req.URL.Path)
	}
	if body != `{"commitSha":"`+selectionSHA+`","keys":["project:p7"]}` {
		t.Errorf("body = %s", body)
	}
	if len(result.Details) != 1 || result.Details[0].Change() != PromotionResourceDeleted || result.Details[0].Name() != "Legacy" {
		t.Errorf("details = %+v", result.Details)
	}

	client := server.client(t)
	for _, request := range []PromotionChangeDetailsRequest{{CommitSHA: &sha}, {CommitSHA: &sha, Keys: []string{"a", "a"}}} {
		if _, err := client.GetPromotionEnvironmentChangeDetails(context.Background(), testEnvironmentID, request); err == nil {
			t.Errorf("%+v accepted", request)
		}
	}
	if _, err := client.GetPromotionEnvironmentChangeDetails(context.Background(), "env-1", PromotionChangeDetailsRequest{CommitSHA: &sha, Keys: []string{"k"}}); err == nil {
		t.Error("a non-UUID environment ID was accepted")
	}
	if len(server.requests) != 1 {
		t.Errorf("validation sent %d extra requests", len(server.requests)-1)
	}
}

func TestPromotionPreviewRevisionBodies(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, `{"status":"applied","environmentId":"`+testEnvironmentID+`","counts":{}}`))
	client := server.client(t)
	ctx := context.Background()
	source := PromotionExpectedSource{EnvironmentID: testEnvironmentID, BranchName: "main", CommitSHA: selectionSHA}

	if _, err := client.ApplyPromotionEnvironment(ctx, testEnvironmentID, ApplyPromotionEnvironmentRequest{ExpectedPreviewRevision: preview249Revision}); err != nil {
		t.Fatalf("ApplyPromotionEnvironment: %v", err)
	}
	if _, body := server.last(t); body != `{"expectedPreviewRevision":"`+preview249Revision+`"}` {
		t.Errorf("apply body = %s", body)
	}
	if _, err := client.ApplyPromotionEnvironment(ctx, testEnvironmentID, ApplyPromotionEnvironmentRequest{}); err != nil {
		t.Fatalf("ApplyPromotionEnvironment: %v", err)
	}
	if _, body := server.last(t); body != `{}` {
		t.Errorf("apply body without revision = %s, want the field omitted for older instances", body)
	}
	if _, err := client.ContinueApplyPromotionEnvironment(ctx, testEnvironmentID, ContinueApplyPromotionEnvironmentRequest{ExpectedSource: source, ExpectedPreviewRevision: preview249Revision}); err != nil {
		t.Fatalf("ContinueApplyPromotionEnvironment: %v", err)
	}
	if _, body := server.last(t); !strings.Contains(body, `"expectedPreviewRevision":"`+preview249Revision+`"`) {
		t.Errorf("continue body = %s", body)
	}
	if _, err := client.PromoteProjectSelection(ctx, "p1", PromoteProjectSelectionRequest{WorkflowIDs: []string{"w1"}, ExpectedPreviewRevision: preview249Revision}); err != nil {
		t.Fatalf("PromoteProjectSelection: %v", err)
	}
	if _, body := server.last(t); body != `{"workflowIds":["w1"],"expectedPreviewRevision":"`+preview249Revision+`"}` {
		t.Errorf("promote body = %s", body)
	}

	sent := len(server.requests)
	if _, err := client.ApplyPromotionEnvironment(ctx, testEnvironmentID, ApplyPromotionEnvironmentRequest{ExpectedPreviewRevision: "ABC"}); err == nil {
		t.Error("apply accepted a malformed revision")
	}
	if _, err := client.ContinueApplyPromotionEnvironment(ctx, testEnvironmentID, ContinueApplyPromotionEnvironmentRequest{ExpectedSource: source, ExpectedPreviewRevision: "ABC"}); err == nil {
		t.Error("continue accepted a malformed revision")
	}
	if _, err := client.PromoteProjectSelection(ctx, "p1", PromoteProjectSelectionRequest{ExpectedPreviewRevision: "ABC"}); err == nil {
		t.Error("promote accepted a malformed revision")
	}
	if len(server.requests) != sent {
		t.Errorf("validation sent %d requests", len(server.requests)-sent)
	}
}

func TestPromotePromotionResultStatus(t *testing.T) {
	for _, tc := range []struct {
		body     string
		promoted bool
	}{
		{`{"status":"preview-changed","environmentId":"env-1"}`, false},
		{`{"status":"promoted","environmentId":"env-1","counts":{"workflows":1},"git":{"commitSha":"x","branchName":"main"}}`, true},
		{`{"environmentId":"env-1","counts":{"workflows":1},"git":{"commitSha":"x","branchName":"main"}}`, true},
		{`{"status":"queued","environmentId":"env-1"}`, false},
	} {
		var result PromotePromotionResult
		if err := json.Unmarshal([]byte(tc.body), &result); err != nil {
			t.Fatalf("decode %s: %v", tc.body, err)
		}
		if result.Promoted() != tc.promoted {
			t.Errorf("%s: Promoted() = %v, want %v", tc.body, result.Promoted(), tc.promoted)
		}
		out, _ := json.Marshal(result)
		if string(out) != tc.body {
			t.Errorf("marshal = %s, want the verbatim response", out)
		}
	}
}
