package cli

import (
	"net/http"
	"strings"
	"testing"

	"github.com/SomeoneWithOptions/n8n-cli/internal/n8n"
)

// cliEnvChanges250 is an n8n 2.50 whole-instance Apply preview: a team
// project the package does not hold is deleted, which the check reports as a
// project-deletion conflict, and the environment is named.
const cliEnvChanges250 = `{
  "commitSha":"` + cliSelectionSHA + `",
  "source":{"environmentId":"` + cliEnvironmentID + `","branchName":"main"},
  "environment":{"name":"prod","providerType":"gitlab"},
  "resources":[
    {"key":"project:p1","type":"project","id":"p1","name":"Ops","parentKey":null,"change":"modified","selectable":false,"revision":{"before":"a","after":"b"}},
    {"key":"project:p7","type":"project","id":"p7","name":"Legacy","parentKey":null,"change":"deleted","selectable":false,"revision":{"before":"c","after":null}},
    {"key":"workflow:w1","type":"workflow","id":"w1","name":"Invoice","parentKey":"project:p1","change":"added","selectable":false,"revision":{"before":null,"after":"d"}}
  ],
  "dependencies":[],
  "check":{"missingProjects":[],"missingBindings":[],"accessRequirements":[],"warnings":[],
    "conflicts":[{"kind":"project","code":"project-deletion","project":{"id":"p7","name":"Legacy"}}],
    "movedWorkflows":[],"movedFolders":[]},
  "revision":"` + cliPreview249Revision + `"
}`

const cliProjectPreviewChanged = `{"status":"preview-changed","environmentId":"env-1"}`

func TestPromotionEnvironmentChanges(t *testing.T) {
	f := promotionFixture(t, cliEnvChanges250)
	got := f.run("promotion", "environment", "changes", cliEnvironmentID)
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	req := f.lastRequest()
	if req.Method != http.MethodGet || req.URL.Path != n8n.BasePath+"/promotions/environments/"+cliEnvironmentID+"/changes" {
		t.Errorf("request = %s %s", req.Method, req.URL.Path)
	}
	for _, want := range []string{"Environment name:", "prod (gitlab)", "Preview revision:", cliPreview249Revision, "project:p7", "deleted", "workflow:w1", "project-deletion"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout missing %q:\n%s", want, got.stdout)
		}
	}
	for _, want := range []string{"would be blocked", "--confirm-destructive-changes"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, got.stderr)
		}
	}
	got = f.run("promotion", "environment", "changes", cliEnvironmentID, "--output", "json")
	if got.code != ExitSuccess || !sameJSON(t, got.stdout, cliEnvChanges250) {
		t.Errorf("json = %+v", got)
	}

	before := f.requestCount()
	if got = f.run("promotion", "environment", "changes", "not-a-uuid"); got.code == ExitSuccess || f.requestCount() != before {
		t.Errorf("invalid ID = %+v", got)
	}
	f.respond(http.StatusNotFound, `{"message":"Cannot GET /api/v1/promotions/environments/x/changes"}`)
	if got = f.run("promotion", "environment", "changes", cliEnvironmentID); got.code == ExitSuccess || !strings.Contains(got.stderr, "predates n8n 2.50") {
		t.Errorf("404 = %+v", got)
	}
	f.respond(http.StatusLocked, `{"message":"The resource is locked by another operation."}`)
	if got = f.run("promotion", "environment", "changes", cliEnvironmentID); got.code == ExitSuccess || !strings.Contains(got.stderr, "(423)") {
		t.Errorf("423 = %+v", got)
	}
	f.respond(http.StatusForbidden, `{"message":"Forbidden"}`)
	if got = f.run("promotion", "environment", "changes", cliEnvironmentID); got.code == ExitSuccess || !strings.Contains(got.stderr, "promotions:apply") {
		t.Errorf("403 = %+v", got)
	}
}

func TestPromotionEnvironmentChangeDetails(t *testing.T) {
	f := promotionFixture(t, cliChangeDetails)
	path := writePromotionInput(t, f, "env-changes.json", cliEnvChanges250)
	got := f.run("promotion", "environment", "change-details", cliEnvironmentID, "--from", path)
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	req := f.lastRequest()
	if req.Method != http.MethodPost || req.URL.Path != n8n.BasePath+"/promotions/environments/"+cliEnvironmentID+"/changes/details" {
		t.Errorf("request = %s %s", req.Method, req.URL.Path)
	}
	want := `{"commitSha":"` + cliSelectionSHA + `","keys":["project:p1","project:p7","workflow:w1"]}`
	if f.lastBody() != want {
		t.Errorf("body = %s, want %s", f.lastBody(), want)
	}
	if !strings.Contains(got.stdout, "Environment:") || strings.Contains(got.stdout, "Direction:") {
		t.Errorf("stdout = %s", got.stdout)
	}
	got = f.run("promotion", "environment", "change-details", cliEnvironmentID, "--commit-sha", cliSelectionSHA, "--key", "workflow:w1", "--output", "json")
	if got.code != ExitSuccess || !sameJSON(t, got.stdout, cliChangeDetails) {
		t.Errorf("json = %+v", got)
	}

	before := f.requestCount()
	for _, args := range [][]string{
		{"promotion", "environment", "change-details", cliEnvironmentID},
		{"promotion", "environment", "change-details", "env-1", "--commit-sha", cliSelectionSHA, "--key", "k"},
		{"promotion", "environment", "change-details", cliEnvironmentID, "--commit-sha", cliSelectionSHA},
	} {
		if got := f.run(args...); got.code == ExitSuccess || f.requestCount() != before {
			t.Errorf("%v accepted: %+v", args, got)
		}
	}
	if got = f.run("promotion", "environment", "change-details", cliEnvironmentID); !strings.Contains(got.stderr, "n8n promotion environment changes "+cliEnvironmentID) {
		t.Errorf("missing source hint = %+v", got)
	}
	f.respond(http.StatusNotFound, `{"message":"Cannot POST /api/v1/promotions/environments/x/changes/details"}`)
	if got = f.run("promotion", "environment", "change-details", cliEnvironmentID, "--from", path); got.code == ExitSuccess || !strings.Contains(got.stderr, "predates n8n 2.50") {
		t.Errorf("404 = %+v", got)
	}
}

func TestPromotionEnvironmentApplyPreviewRevision(t *testing.T) {
	f := promotionFixture(t, cliEnvAppliedBody)
	path := writePromotionInput(t, f, "env-changes.json", cliEnvChanges250)
	got := f.run("promotion", "environment", "apply", cliEnvironmentID, "--expected-from", path, "--yes")
	if got.code != ExitSuccess {
		t.Fatalf("apply = %+v", got)
	}
	want := `{"expectedSource":` + cliEnvSource + `,"expectedPreviewRevision":"` + cliPreview249Revision + `"}`
	if f.lastBody() != want {
		t.Errorf("body = %s, want %s", f.lastBody(), want)
	}
	if !strings.Contains(got.stderr, "Using the preview revision") {
		t.Errorf("stderr = %s", got.stderr)
	}

	args := append([]string{"promotion", "environment", "apply-continue", cliEnvironmentID}, envExpectedFlags()...)
	got = f.run(append(args, "--expected-preview-revision", cliPreview249Revision, "--confirm-destructive-changes", "--yes")...)
	want = `{"expectedSource":` + cliEnvSource + `,"expectedPreviewRevision":"` + cliPreview249Revision + `","confirmDestructiveChanges":true}`
	if got.code != ExitSuccess || f.lastBody() != want {
		t.Errorf("continue = %+v body %s", got, f.lastBody())
	}

	f.body = `{"environmentId":"` + cliEnvironmentID + `","git":{"commitSha":"` + cliSelectionSHA + `","branchName":"main"},"status":"preview-changed"}`
	got = f.run("promotion", "environment", "apply", cliEnvironmentID, "--expected-preview-revision", cliPreview249Revision, "--yes")
	if got.code != ExitPromotionSourceChanged || !strings.Contains(got.stderr, "instance changed since the Apply preview") {
		t.Errorf("preview-changed = %+v", got)
	}

	before := f.requestCount()
	if got = f.run("promotion", "environment", "apply", cliEnvironmentID, "--expected-preview-revision", "ABC", "--yes"); got.code == ExitSuccess || f.requestCount() != before {
		t.Errorf("bad revision = %+v", got)
	}
}

func TestPromotionProjectPromotePreviewRevision(t *testing.T) {
	f := promotionFixture(t, cliProjectPreviewChanged)
	got := f.run("promotion", "project", "promote", "p1", "--workflow-id", "w1", "--expected-preview-revision", cliPreview249Revision, "--yes")
	if got.code != ExitPromotionSourceChanged {
		t.Fatalf("exit = %d, want %d; stderr: %s", got.code, ExitPromotionSourceChanged, got.stderr)
	}
	if body := f.lastBody(); body != `{"workflowIds":["w1"],"expectedPreviewRevision":"`+cliPreview249Revision+`"}` {
		t.Errorf("body = %s", body)
	}
	if !strings.Contains(got.stdout, "Not promoted:") || !strings.Contains(got.stdout, "preview-changed") || strings.Contains(got.stdout, "ENTITY") {
		t.Errorf("stdout = %s", got.stdout)
	}
	for _, want := range []string{"Nothing was pushed", "n8n promotion project changes p1 promote", "nothing was pushed"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, got.stderr)
		}
	}
	got = f.run("promotion", "project", "promote", "p1", "--workflow-id", "w1", "--yes", "--output", "json")
	if got.code != ExitPromotionSourceChanged || !sameJSON(t, got.stdout, cliProjectPreviewChanged) {
		t.Errorf("json = %+v", got)
	}

	f.body = `{"status":"promoted","environmentId":"env-1","counts":{"workflows":1,"folders":0,"credentials":0,"dataTables":0,"variables":0,"tags":0},"git":{"commitSha":"deadbeef","branchName":"main"}}`
	got = f.run("promotion", "project", "promote", "p1", "--workflow-id", "w1", "--yes")
	if got.code != ExitSuccess || !strings.Contains(got.stdout, "Promoted:") || !strings.Contains(got.stdout, "deadbeef") {
		t.Errorf("promoted = %+v", got)
	}
	f.body = `{"status":"queued","environmentId":"env-1"}`
	if got = f.run("promotion", "project", "promote", "p1", "--workflow-id", "w1", "--yes"); got.code != ExitError || !strings.Contains(got.stderr, "unknown status") {
		t.Errorf("unknown = %+v", got)
	}

	before := f.requestCount()
	if got = f.run("promotion", "project", "promote", "p1", "--expected-preview-revision", "nope", "--yes"); got.code == ExitSuccess || f.requestCount() != before {
		t.Errorf("bad revision = %+v", got)
	}
	input := writePromotionInput(t, f, "promote.json", `{"workflowIds":["w1"]}`)
	if got = f.run("promotion", "project", "promote", "p1", "--input", input, "--expected-preview-revision", cliPreview249Revision, "--yes"); got.code == ExitSuccess || f.requestCount() != before {
		t.Errorf("input with flag = %+v", got)
	}
}

func TestPromotionProjectChangesEnvironment(t *testing.T) {
	f := promotionFixture(t, `{"commitSha":null,"source":{"environmentId":"env-1","branchName":"main"},"environment":{"name":"staging","providerType":"git","createBranchOnPromotion":true},"resources":[],"dependencies":[],"revision":"`+cliPreview249Revision+`"}`)
	got := f.run("promotion", "project", "changes", "p1", "promote")
	for _, want := range []string{"staging (git)", "New branch on promote:", "yes", "Preview revision:"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout missing %q:\n%s", want, got.stdout)
		}
	}
}
