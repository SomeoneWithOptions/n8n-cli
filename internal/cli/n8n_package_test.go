package cli

import (
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SomeoneWithOptions/n8n-cli/internal/n8n"
)

const cliPackageArchive = "fake-n8np-archive-bytes"

const cliPackageImportResult = `{
  "package":{"sourceN8nVersion":"1.0.0","sourceId":"pkg-1","exportedAt":"2026-09-17T00:00:00.000Z"},
  "workflows":[
    {"sourceWorkflowId":"wf-src","localId":"wf-local","name":"Example","projectId":"p1","parentFolderId":null,"activeVersionId":null,"isArchived":false,"publishing":{"state":"unpublished"},"status":"created"},
    {"sourceWorkflowId":"wf-old","localId":"wf-old","name":"Kept","projectId":"p1","parentFolderId":null,"activeVersionId":null,"isArchived":false,"publishing":{"state":"unchanged"},"status":"skipped"}
  ],
  "removedWorkflows":[],
  "removedFolders":[],
  "folders":[],
  "projects":[],
  "bindings":{"workflows":{"wf-src":"wf-local"},"credentials":{}},
  "credentials":{"matched":[],"stubbed":["cred-1"]},
  "dataTables":{"matched":0,"created":0},
  "variables":{"matched":[],"missing":["MISSING_VAR"],"created":[],"stubbed":[],"updated":[]},
  "tags":{"matched":[],"created":[],"renamed":[],"reconciled":[],"skipped":["Dropped"]}
}`

func packageFixture(t *testing.T, body string) *fixture {
	t.Helper()
	f := newFixture(t)
	f.login()
	f.body = body
	return f
}

func writePackageArchive(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test-package.n8np")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write package archive: %v", err)
	}
	return path
}

func writePackageInput(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write package input: %v", err)
	}
	return path
}

func parseCLIImportMultipart(t *testing.T, f *fixture) (map[string]string, string, string) {
	t.Helper()
	req := f.lastRequest()
	mediaType, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		t.Fatalf("Content-Type = %q, want multipart/form-data", req.Header.Get("Content-Type"))
	}
	mr := multipart.NewReader(strings.NewReader(f.lastBody()), params["boundary"])
	fields := map[string]string{}
	var fileBytes, filename string
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("next part: %v", err)
		}
		data, err := io.ReadAll(part)
		if err != nil {
			t.Fatalf("read part: %v", err)
		}
		if part.FormName() == "package" {
			fileBytes = string(data)
			filename = part.FileName()
		} else {
			fields[part.FormName()] = string(data)
		}
	}
	return fields, fileBytes, filename
}

func TestPackageExportWritesFileAndSummary(t *testing.T) {
	f := packageFixture(t, cliPackageArchive)
	out := filepath.Join(t.TempDir(), "workflows.n8np")

	got := f.run("package", "export", "--workflow-id", "abc", "--out", out)
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	req := f.lastRequest()
	if req.Method != http.MethodPost || req.URL.Path != n8n.BasePath+n8n.N8nPackageExportPath {
		t.Errorf("request = %s %s", req.Method, req.URL.Path)
	}
	var sent n8n.ExportPackageRequest
	if err := json.Unmarshal([]byte(f.lastBody()), &sent); err != nil {
		t.Fatalf("request body is not an export: %v\n%s", err, f.lastBody())
	}
	if len(sent.WorkflowIDs) != 1 || sent.WorkflowIDs[0] != "abc" {
		t.Errorf("request = %+v, want workflow abc", sent)
	}
	if sent.IncludeVariableValues != nil || sent.IncludeTags != nil {
		t.Errorf("request = %+v, want omitted bools when flags are unset", sent)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read archive: %v", err)
	}
	if string(data) != cliPackageArchive {
		t.Errorf("archive = %q, want the streamed bytes", data)
	}
	for _, want := range []string{"Exported:", "Bytes:", out} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout missing %q:\n%s", want, got.stdout)
		}
	}
}

func TestPackageExportJSONAndPolicies(t *testing.T) {
	f := packageFixture(t, cliPackageArchive)
	out := filepath.Join(t.TempDir(), "project.n8np")

	got := f.run("package", "export",
		"--project-id", "p1",
		"--dependency-policy", "include-in-package",
		"--version-policy", "latest",
		"--credential-export-policy", "no-values",
		"--include-archived",
		"--out", out, "--output", "json")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	var sent n8n.ExportPackageRequest
	if err := json.Unmarshal([]byte(f.lastBody()), &sent); err != nil {
		t.Fatalf("request body is not an export: %v", err)
	}
	if len(sent.ProjectIDs) != 1 || sent.DependencyPolicy != "include-in-package" ||
		sent.VersionPolicy != "latest" || sent.CredentialExportPolicy != "no-values" {
		t.Errorf("request = %+v, want the project selection and policies", sent)
	}
	if sent.IncludeArchived == nil || !*sent.IncludeArchived {
		t.Errorf("request = %+v, want explicit include-archived true", sent)
	}
	var summary struct {
		File   string `json:"file"`
		Result *struct {
			Bytes int64 `json:"bytes"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(got.stdout), &summary); err != nil || summary.File != out {
		t.Errorf("stdout = %q, want the JSON summary with the file (error: %v)", got.stdout, err)
	}
}

func TestPackageExportStdoutMovesSummaryToStderr(t *testing.T) {
	f := packageFixture(t, cliPackageArchive)

	got := f.run("package", "export", "--workflow-id", "abc", "--out", "-")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	if got.stdout != cliPackageArchive {
		t.Errorf("stdout = %q, want the raw archive bytes", got.stdout)
	}
	if !strings.Contains(got.stderr, "Exported:") {
		t.Errorf("stderr = %q, want the summary when stdout carries the archive", got.stderr)
	}
}

func TestPackageExportRejectsBadSelectionBeforeTransport(t *testing.T) {
	f := packageFixture(t, cliPackageArchive)
	before := f.requestCount()
	out := filepath.Join(t.TempDir(), "x.n8np")
	input := writePackageInput(t, "selection.json", `{"workflowIds":["a"]}`)

	cases := [][]string{
		{"package", "export", "--out", out},
		{"package", "export", "--workflow-id", "a", "--project-id", "p", "--out", out},
		{"package", "export", "--workflow-id", "a", "--dependency-policy", "sometimes", "--out", out},
		{"package", "export", "--workflow-id", "a", "--missing-workflow-dependency-policy", "sometimes", "--out", out},
		{"package", "export", "--workflow-id", "a", "--dependency-policy", "fail", "--missing-workflow-dependency-policy", "fail", "--out", out},
		{"package", "export", "--workflow-id", "a", "--version-policy", "latest", "--workflow-version-policy", "latest", "--out", out},
		{"package", "export", "--agent-id", "ag", "--project-id", "p", "--out", out},
		{"package", "export", "--workflow-id", "a", "--out", out, "--output", "yaml"},
		{"package", "export", "--workflow-id", "a", "--out", out, "--input", input},
		{"package", "export", "--workflow-id", "a"},
	}
	for _, args := range cases {
		got := f.run(args...)
		if got.code != ExitError {
			t.Errorf("%v exit = %d, want %d (stderr: %s)", args, got.code, ExitError, got.stderr)
		}
	}
	if f.requestCount() != before {
		t.Errorf("requests = %d, want %d before transport", f.requestCount(), before)
	}
}

func TestPackageExportInputDocument(t *testing.T) {
	f := packageFixture(t, cliPackageArchive)

	out := filepath.Join(t.TempDir(), "from-file.n8np")
	input := writePackageInput(t, "selection.json", `{"agentIds":["ag1"],"folderIds":["f1"],"dependencyPolicy":"reference-only","versionPolicy":"latest"}`)
	got := f.run("package", "export", "--input", input, "--out", out)
	if got.code != ExitSuccess {
		t.Fatalf("input exit = %d, stderr: %s", got.code, got.stderr)
	}
	var sent n8n.ExportPackageRequest
	if err := json.Unmarshal([]byte(f.lastBody()), &sent); err != nil || len(sent.FolderIDs) != 1 || len(sent.AgentIDs) != 1 ||
		sent.DependencyPolicy != "reference-only" || sent.VersionPolicy != "latest" {
		t.Errorf("request = %q (error %v), want the file document", f.lastBody(), err)
	}

	f.stdin = `{"workflowIds":["a"]}`
	got = f.run("package", "export", "--input", "-", "--out", filepath.Join(t.TempDir(), "from-stdin.n8np"))
	if got.code != ExitSuccess {
		t.Fatalf("stdin exit = %d, stderr: %s", got.code, got.stderr)
	}

	bad := writePackageInput(t, "bad.json", `{"workflowIds":["a"],"unknown":true}`)
	before := f.requestCount()
	got = f.run("package", "export", "--input", bad, "--out", filepath.Join(t.TempDir(), "bad.n8np"))
	if got.code != ExitError || f.requestCount() != before {
		t.Errorf("unknown-field result = %+v, requests = %d want %d", got, f.requestCount(), before)
	}
}

func TestPackageExportInputRejectsRenamedFields(t *testing.T) {
	f := packageFixture(t, cliPackageArchive)
	before := f.requestCount()

	for old, current := range map[string]string{
		"missingWorkflowDependencyPolicy": "dependencyPolicy",
		"workflowVersionPolicy":           "versionPolicy",
	} {
		input := writePackageInput(t, "old.json", `{"workflowIds":["a"],"`+old+`":"latest"}`)
		got := f.run("package", "export", "--input", input, "--out", filepath.Join(t.TempDir(), "old.n8np"))
		if got.code != ExitError || !strings.Contains(got.stderr, old) || !strings.Contains(got.stderr, current) {
			t.Errorf("%s: result = %+v, want an error naming %s", old, got, current)
		}
	}
	if f.requestCount() != before {
		t.Errorf("requests = %d, want %d before transport", f.requestCount(), before)
	}
}

func TestPackageExportDeprecatedPolicyFlags(t *testing.T) {
	f := packageFixture(t, cliPackageArchive)
	out := filepath.Join(t.TempDir(), "legacy.n8np")

	got := f.run("package", "export", "--workflow-id", "a",
		"--missing-workflow-dependency-policy", "reference-only",
		"--workflow-version-policy", "published-strict",
		"--out", out, "--output", "json")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(f.lastBody()), &sent); err != nil {
		t.Fatalf("request body is not JSON: %v", err)
	}
	if sent["dependencyPolicy"] != "reference-only" || sent["versionPolicy"] != "published-strict" {
		t.Errorf("request = %v, want the aliases sent under the current names", sent)
	}
	for _, old := range []string{"missingWorkflowDependencyPolicy", "workflowVersionPolicy"} {
		if _, present := sent[old]; present {
			t.Errorf("request = %v, want no %s", sent, old)
		}
	}
	for _, want := range []string{
		"Flag --missing-workflow-dependency-policy has been deprecated, use --dependency-policy",
		"Flag --workflow-version-policy has been deprecated, use --version-policy",
	} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr = %q, want %q", got.stderr, want)
		}
	}
	var summary map[string]any
	if err := json.Unmarshal([]byte(got.stdout), &summary); err != nil {
		t.Errorf("stdout = %q, want only the JSON summary (error: %v)", got.stdout, err)
	}

	help := run(t, "package", "export", "--help")
	if strings.Contains(help.stdout, "missing-workflow-dependency-policy") || strings.Contains(help.stdout, "workflow-version-policy") {
		t.Errorf("help lists deprecated flags:\n%s", help.stdout)
	}
}

func TestPackageExportStdoutStaysRawWithDeprecatedFlag(t *testing.T) {
	f := packageFixture(t, cliPackageArchive)

	got := f.run("package", "export", "--workflow-id", "a", "--workflow-version-policy", "latest", "--out", "-")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	if got.stdout != cliPackageArchive {
		t.Errorf("stdout = %q, want only the raw archive bytes", got.stdout)
	}
}

func TestPackageExportAgentsNeedAgentScope(t *testing.T) {
	f := packageFixture(t, cliPackageArchive)
	out := filepath.Join(t.TempDir(), "agents.n8np")

	got := f.run("package", "export", "--agent-id", "ag1", "--agent-id", "ag2", "--out", out)
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	var sent n8n.ExportPackageRequest
	if err := json.Unmarshal([]byte(f.lastBody()), &sent); err != nil || len(sent.AgentIDs) != 2 {
		t.Errorf("request = %q (error %v), want two agent IDs", f.lastBody(), err)
	}

	f.status = http.StatusForbidden
	got = f.run("package", "export", "--agent-id", "ag1", "--out", out)
	if got.code != ExitError || !strings.Contains(got.stderr, "agent:export") || strings.Contains(got.stderr, "project:export") {
		t.Errorf("403 result = %+v, want agent:export only", got)
	}
	got = f.run("package", "export", "--project-id", "p1", "--out", out)
	if got.code != ExitError || !strings.Contains(got.stderr, "project:export") || strings.Contains(got.stderr, "workflow:export") {
		t.Errorf("403 result = %+v, want project:export only", got)
	}
}

func TestPackageImportConfirmationPolicyAndBody(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	archive := writePackageArchive(t, cliPackageArchive)
	before := f.requestCount()
	f.stdin = "no\n"

	got := f.run("package", "import", "--file", archive, "--conflict-policy", "new-version")
	if got.code != ExitError || !strings.Contains(got.stderr, "aborted") || f.requestCount() != before {
		t.Errorf("declined result = %+v, requests = %d want %d", got, f.requestCount(), before)
	}
	for _, want := range []string{"new-version", "source", "stubs"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("prompt = %q, want %q", got.stderr, want)
		}
	}

	f.interactive = false
	got = f.run("package", "import", "--file", archive, "--conflict-policy", "new-version")
	if got.code != ExitError || !strings.Contains(got.stderr, "pass --yes") || f.requestCount() != before {
		t.Errorf("non-interactive result = %+v, requests = %d want %d", got, f.requestCount(), before)
	}

	got = f.run("package", "import", "--file", archive,
		"--conflict-policy", "new-version",
		"--project-id", "p1",
		"--tag-conflict-policy", "rename",
		"--yes", "--output", "json")
	if got.code != ExitSuccess {
		t.Fatalf("confirmed exit = %d, stderr: %s", got.code, got.stderr)
	}
	req := f.lastRequest()
	if req.Method != http.MethodPost || req.URL.Path != n8n.BasePath+n8n.N8nPackageImportPath {
		t.Errorf("request = %s %s", req.Method, req.URL.Path)
	}
	fields, fileBytes, filename := parseCLIImportMultipart(t, f)
	if fields["conflictPolicy"] != "new-version" || fields["idPolicy"] != "source" {
		t.Errorf("fields = %v, want conflict new-version and explicit id source", fields)
	}
	if fields["projectId"] != "p1" || fields["tagConflictPolicy"] != "rename" {
		t.Errorf("fields = %v, want project and tag policies", fields)
	}
	if fileBytes != cliPackageArchive || filename != "test-package.n8np" {
		t.Errorf("package = %q (%q), want the archive bytes and base name", fileBytes, filename)
	}
	var result n8n.ImportPackageResult
	if err := json.Unmarshal([]byte(got.stdout), &result); err != nil || len(result.Workflows) != 2 {
		t.Errorf("stdout = %q, want the import result (error: %v)", got.stdout, err)
	}
}

func TestPackageImportTextWarnsAboutDroppedItems(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	archive := writePackageArchive(t, cliPackageArchive)

	got := f.run("package", "import", "--file", archive, "--conflict-policy", "skip", "--yes")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	for _, want := range []string{"Imported:", "2 workflows", "1 skipped", "Credentials:", "stubbed", "1 missing", "1 skipped"} {
		if !strings.Contains(got.stdout, want) && !strings.Contains(got.stderr, want) {
			t.Errorf("output missing %q:\n--- stdout ---\n%s\n--- stderr ---\n%s", want, got.stdout, got.stderr)
		}
	}
}

func TestPackageImportReportsIncompleteCredentials(t *testing.T) {
	body := `{
  "package":{"sourceN8nVersion":"2.0.0","sourceId":"pkg-2","exportedAt":"2026-10-01T00:00:00.000Z"},
  "workflows":[],"removedWorkflows":[],"removedFolders":[],"folders":[],"projects":[],
  "bindings":{"workflows":{},"credentials":{"c-partial":"t-partial"}},
  "credentials":{"matched":["c-ok"],"stubbed":[],"seeded":["c-seeded"],"incomplete":["c-partial"]},
  "dataTables":{"matched":1,"created":0,"updated":2},
  "variables":{"matched":[],"missing":[],"created":[],"stubbed":[],"updated":[]},
  "tags":{"matched":[],"created":[],"renamed":[],"reconciled":[],"skipped":[]},
  "futureField":{"kept":true}
}`
	f := packageFixture(t, body)
	archive := writePackageArchive(t, cliPackageArchive)

	got := f.run("package", "import", "--file", archive, "--conflict-policy", "skip",
		"--credential-missing-mode", "create-with-values", "--data-table-schema-policy", "overwrite-non-destructive", "--yes")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	fields, _, _ := parseCLIImportMultipart(t, f)
	if fields["credentialMissingMode"] != "create-with-values" || fields["dataTableSchemaConflictPolicy"] != "overwrite-non-destructive" {
		t.Errorf("fields = %v, want the new modes sent", fields)
	}
	for _, want := range []string{"1 matched, 0 updated, 0 stubbed, 1 seeded, 1 incomplete", "1 matched, 0 created, 2 updated"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout missing %q:\n%s", want, got.stdout)
		}
	}
	for _, want := range []string{"1 credential(s)", "t-partial", "n8n credential update"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, got.stderr)
		}
	}

	got = f.run("package", "import", "--file", archive, "--conflict-policy", "skip", "--yes", "--output", "json")
	if got.code != ExitSuccess {
		t.Fatalf("json exit = %d, stderr: %s", got.code, got.stderr)
	}
	var decoded struct {
		Credentials struct {
			Seeded     []string `json:"seeded"`
			Incomplete []string `json:"incomplete"`
		} `json:"credentials"`
		DataTables struct {
			Updated int `json:"updated"`
		} `json:"dataTables"`
		FutureField map[string]bool `json:"futureField"`
	}
	if err := json.Unmarshal([]byte(got.stdout), &decoded); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, got.stdout)
	}
	if len(decoded.Credentials.Seeded) != 1 || len(decoded.Credentials.Incomplete) != 1 || decoded.DataTables.Updated != 2 || !decoded.FutureField["kept"] {
		t.Errorf("json = %s, want seeded, incomplete, updated, and the unknown field round-tripped", got.stdout)
	}
}

func TestPackageImportSchemaOverwriteWarns(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	archive := writePackageArchive(t, cliPackageArchive)
	before := f.requestCount()
	f.stdin = "no\n"

	got := f.run("package", "import", "--file", archive,
		"--conflict-policy", "new-version",
		"--data-table-schema-policy", "overwrite",
		"--credential-missing-mode", "create-with-values")
	if got.code != ExitError || f.requestCount() != before {
		t.Fatalf("declined result = %+v, requests = %d want %d", got, f.requestCount(), before)
	}
	for _, want := range []string{"permanently deletes the values", "every workflow", "created from the package's expression values"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("prompt = %q, want %q", got.stderr, want)
		}
	}
}

func TestPackageImportStdinRequiresYes(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	f.stdin = cliPackageArchive
	before := f.requestCount()

	got := f.run("package", "import", "--file", "-", "--conflict-policy", "skip")
	if got.code != ExitError || !strings.Contains(got.stderr, "--yes") || f.requestCount() != before {
		t.Errorf("stdin without --yes result = %+v, requests = %d want %d", got, f.requestCount(), before)
	}

	f.stdin = cliPackageArchive
	got = f.run("package", "import", "--file", "-", "--conflict-policy", "skip", "--yes", "--output", "json")
	if got.code != ExitSuccess {
		t.Fatalf("stdin exit = %d, stderr: %s", got.code, got.stderr)
	}
	_, fileBytes, filename := parseCLIImportMultipart(t, f)
	if fileBytes != cliPackageArchive || filename != n8n.DefaultImportPackageFilename {
		t.Errorf("package = %q (%q), want stdin bytes under the default name", fileBytes, filename)
	}
}

func TestPackageImportHardDeleteWarnsStronger(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	archive := writePackageArchive(t, cliPackageArchive)
	f.stdin = "no\n"

	got := f.run("package", "import", "--file", archive,
		"--conflict-policy", "new-version",
		"--folder-conflict-policy", "overwrite",
		"--overwrite-deletion-policy", "hard-delete")
	if got.code != ExitError {
		t.Fatalf("exit = %d, want a decline (stderr: %s)", got.code, got.stderr)
	}
	if !strings.Contains(got.stderr, "hard-delete") || !strings.Contains(got.stderr, "prefer archive") {
		t.Errorf("prompt = %q, want the hard-delete warning", got.stderr)
	}
}

func TestPackageImportRejectsBadPoliciesBeforeTransport(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	archive := writePackageArchive(t, cliPackageArchive)
	before := f.requestCount()

	cases := [][]string{
		{"package", "import", "--conflict-policy", "new-version", "--yes"},
		{"package", "import", "--file", archive, "--yes"},
		{"package", "import", "--file", archive, "--conflict-policy", "sometimes", "--yes"},
		{"package", "import", "--file", archive, "--conflict-policy", "new-version", "--id-policy", "sometimes", "--yes"},
		{"package", "import", "--file", archive, "--conflict-policy", "new-version", "--bindings", "not-json", "--yes"},
		{"package", "import", "--file", archive, "--conflict-policy", "new-version", "--variable-parent-policy", "sometimes", "--yes"},
		{"package", "import", "--file", archive, "--conflict-policy", "new-version", "--yes", "--output", "yaml"},
		{"package", "import", "--file", filepath.Join(t.TempDir(), "missing.n8np"), "--conflict-policy", "new-version", "--yes"},
	}
	for _, args := range cases {
		got := f.run(args...)
		if got.code != ExitError {
			t.Errorf("%v exit = %d, want %d (stderr: %s)", args, got.code, ExitError, got.stderr)
		}
	}
	if f.requestCount() != before {
		t.Errorf("requests = %d, want %d before transport", f.requestCount(), before)
	}
}

func TestPackageImportBlockedPointsAtPolicies(t *testing.T) {
	f := packageFixture(t, "")

	f.status = http.StatusConflict
	f.body = `{"message":"import blocked","issues":[{"type":"workflow-conflict","sourceWorkflowId":"a"}]}`
	archive := writePackageArchive(t, cliPackageArchive)
	got := f.run("package", "import", "--file", archive, "--conflict-policy", "fail", "--yes")
	if got.code != ExitError || !strings.Contains(got.stderr, "409") || !strings.Contains(got.stderr, "--conflict-policy") {
		t.Errorf("409 result = %+v, want the conflict remediation", got)
	}

	f.body = `{"message":"missing credentials","issues":[{"type":"credential-missing"}]}`
	f.status = http.StatusUnprocessableEntity
	got = f.run("package", "import", "--file", archive, "--conflict-policy", "skip", "--yes")
	if got.code != ExitError || !strings.Contains(got.stderr, "422") || !strings.Contains(got.stderr, "--credential-missing-mode") {
		t.Errorf("422 result = %+v, want the missing-reference remediation", got)
	}
}

func TestPackageDenialsAreReported(t *testing.T) {
	f := packageFixture(t, cliPackageArchive)
	out := filepath.Join(t.TempDir(), "denied.n8np")

	f.status = http.StatusUnauthorized
	got := f.run("package", "export", "--workflow-id", "a", "--out", out)
	if got.code != ExitError || !strings.Contains(got.stderr, "n8n auth login") {
		t.Errorf("401 result = %+v, want the credential hint", got)
	}

	archive := writePackageArchive(t, cliPackageArchive)
	f.status = http.StatusForbidden
	got = f.run("package", "import", "--file", archive, "--conflict-policy", "skip", "--yes")
	if got.code != ExitError || !strings.Contains(got.stderr, "workflow:import") || !strings.Contains(got.stderr, "n8n discover --resource n8npackage") {
		t.Errorf("403 result = %+v, want scope and discover hint", got)
	}

	f.status = http.StatusNotFound
	got = f.run("package", "export", "--workflow-id", "a", "--out", out)
	if got.code != ExitError || !strings.Contains(got.stderr, "Packages") || !strings.Contains(got.stderr, "n8n discover --resource n8npackage") {
		t.Errorf("404 result = %+v, want the availability hint", got)
	}

	f.status = http.StatusBadRequest
	got = f.run("package", "import", "--file", archive, "--conflict-policy", "skip", "--yes")
	if got.code != ExitError || !strings.Contains(got.stderr, "400") {
		t.Errorf("400 result = %+v, want the bad-request guidance", got)
	}
}

func TestPackageExportCleansPartialFile(t *testing.T) {
	f := packageFixture(t, "")
	f.status = http.StatusBadRequest
	out := filepath.Join(t.TempDir(), "partial.n8np")

	got := f.run("package", "export", "--workflow-id", "a", "--out", out)
	if got.code != ExitError {
		t.Fatalf("exit = %d, want %d", got.code, ExitError)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("partial file = %v, want it removed after a failed export", err)
	}
}

func TestPackageExportBetaIsVisible(t *testing.T) {
	got := run(t, "package", "export", "--help")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d", got.code)
	}
	for _, want := range []string{"Beta", "Packages", "--out"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("help missing %q:\n%s", want, got.stdout)
		}
	}
}

func TestPackageImportSelectionConfirmationAndBody(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	archive := writePackageArchive(t, cliPackageArchive)
	before := f.requestCount()
	f.stdin = "no\n"

	args := []string{"package", "import-selection", "--file", archive, "--project-id", "src-p",
		"--workflow-id", "wf-1", "--workflow-id", "wf-2", "--delete-workflow-id", "wf-9"}
	got := f.run(args...)
	if got.code != ExitError || !strings.Contains(got.stderr, "aborted") || f.requestCount() != before {
		t.Errorf("declined result = %+v, requests = %d want %d", got, f.requestCount(), before)
	}
	for _, want := range []string{"2 workflow(s)", `project "src-p"`, "created if missing", "new-version", `"source"`, "wf-9", "archived"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("prompt = %q, want %q", got.stderr, want)
		}
	}

	f.interactive = false
	got = f.run(args...)
	if got.code != ExitError || !strings.Contains(got.stderr, "pass --yes") || f.requestCount() != before {
		t.Errorf("non-interactive result = %+v, requests = %d want %d", got, f.requestCount(), before)
	}

	got = f.run(append(args, "--conflict-policy", "skip", "--yes", "--output", "json")...)
	if got.code != ExitSuccess {
		t.Fatalf("confirmed exit = %d, stderr: %s", got.code, got.stderr)
	}
	req := f.lastRequest()
	if req.Method != http.MethodPost || req.URL.Path != n8n.BasePath+n8n.N8nPackageImportSelectionPath {
		t.Errorf("request = %s %s", req.Method, req.URL.Path)
	}
	fields, fileBytes, filename := parseCLIImportMultipart(t, f)
	want := map[string]string{
		"selectedProjectId":   "src-p",
		"selectedWorkflowIds": `["wf-1","wf-2"]`,
		"deletedWorkflowIds":  `["wf-9"]`,
		"conflictPolicy":      "skip",
		"idPolicy":            "source",
	}
	for name, value := range want {
		if fields[name] != value {
			t.Errorf("field %s = %q, want %q (all: %v)", name, fields[name], value, fields)
		}
	}
	if len(fields) != len(want) {
		t.Errorf("fields = %v, want exactly %v", fields, want)
	}
	if fileBytes != cliPackageArchive || filename != "test-package.n8np" {
		t.Errorf("package = %q (%q), want the archive bytes and base name", fileBytes, filename)
	}
	var result n8n.ImportPackageResult
	if err := json.Unmarshal([]byte(got.stdout), &result); err != nil || len(result.Workflows) != 2 {
		t.Errorf("stdout = %q, want the import result (error: %v)", got.stdout, err)
	}
}

func TestPackageImportSelectionText(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	archive := writePackageArchive(t, cliPackageArchive)

	got := f.run("package", "import-selection", "--file", archive, "--project-id", "p1", "--workflow-id", "wf-src", "--yes")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	for _, want := range []string{"Imported:", "2 workflows", "1 created", "wf-local"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout missing %q:\n%s", want, got.stdout)
		}
	}
}

func TestPackageImportSelectionHardDeleteWarnsStronger(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	archive := writePackageArchive(t, cliPackageArchive)
	f.stdin = "no\n"

	got := f.run("package", "import-selection", "--file", archive, "--project-id", "p1",
		"--delete-workflow-id", "wf-old", "--overwrite-deletion-policy", "hard-delete")
	if got.code != ExitError {
		t.Fatalf("exit = %d, want a decline (stderr: %s)", got.code, got.stderr)
	}
	for _, want := range []string{"0 workflow(s)", "PERMANENTLY", "executions", "cannot be undone", "prefer archive", "wf-old"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("prompt = %q, want %q", got.stderr, want)
		}
	}
}

func TestPackageImportSelectionStdinRequiresYes(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	f.stdin = cliPackageArchive
	before := f.requestCount()

	got := f.run("package", "import-selection", "--file", "-", "--project-id", "p1", "--workflow-id", "a")
	if got.code != ExitError || !strings.Contains(got.stderr, "--yes") || f.requestCount() != before {
		t.Errorf("stdin without --yes result = %+v, requests = %d want %d", got, f.requestCount(), before)
	}

	f.stdin = cliPackageArchive
	got = f.run("package", "import-selection", "--file", "-", "--project-id", "p1", "--workflow-id", "a", "--yes", "--output", "json")
	if got.code != ExitSuccess {
		t.Fatalf("stdin exit = %d, stderr: %s", got.code, got.stderr)
	}
	_, fileBytes, filename := parseCLIImportMultipart(t, f)
	if fileBytes != cliPackageArchive || filename != n8n.DefaultImportPackageFilename {
		t.Errorf("package = %q (%q), want stdin bytes under the default name", fileBytes, filename)
	}
}

func TestPackageImportSelectionRejectsBadInputBeforeTransport(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	archive := writePackageArchive(t, cliPackageArchive)
	before := f.requestCount()

	cmd := func(extra ...string) []string {
		return append([]string{"package", "import-selection"}, append(extra, "--yes")...)
	}
	cases := []struct {
		args []string
		want string
	}{
		{cmd("--project-id", "p", "--workflow-id", "a"), "--file is required"},
		{cmd("--file", archive, "--workflow-id", "a"), "--project-id is required"},
		{cmd("--file", archive, "--project-id", "p"), "nothing to import or delete"},
		{cmd("--file", archive, "--project-id", "p", "--workflow-id", "a", "--workflow-id", "a"), "more than once"},
		{cmd("--file", archive, "--project-id", "p", "--delete-workflow-id", "b", "--delete-workflow-id", "b"), "more than once"},
		{cmd("--file", archive, "--project-id", "p", "--workflow-id", "a", "--delete-workflow-id", "a"), "both selected for import and listed for deletion"},
		{cmd("--file", archive, "--project-id", "p", "--workflow-id", ""), "must not be empty"},
		{cmd("--file", archive, "--project-id", "p", "--workflow-id", "a", "--conflict-policy", "sometimes"), "conflict policy"},
		{cmd("--file", archive, "--project-id", "p", "--workflow-id", "a", "--id-policy", "sometimes"), "ID policy"},
		{cmd("--file", archive, "--project-id", "p", "--delete-workflow-id", "b", "--overwrite-deletion-policy", "purge"), "overwrite-deletion policy"},
		{cmd("--file", archive, "--project-id", "p", "--workflow-id", "a", "--overwrite-deletion-policy", "archive"), "only applies to deleted workflow IDs"},
		{cmd("--file", archive, "--project-id", "p", "--workflow-id", "a", "--output", "yaml"), "yaml"},
		{cmd("--file", filepath.Join(t.TempDir(), "missing.n8np"), "--project-id", "p", "--workflow-id", "a"), "open package archive"},
	}
	for _, tc := range cases {
		got := f.run(tc.args...)
		if got.code != ExitError || !strings.Contains(got.stderr, tc.want) {
			t.Errorf("%v = exit %d, stderr %q; want exit %d naming %q", tc.args, got.code, got.stderr, ExitError, tc.want)
		}
	}
	if f.requestCount() != before {
		t.Errorf("requests = %d, want %d before transport", f.requestCount(), before)
	}
}

func TestPackageImportSelectionErrorsPointAtFix(t *testing.T) {
	f := packageFixture(t, "")
	archive := writePackageArchive(t, cliPackageArchive)
	args := []string{"package", "import-selection", "--file", archive, "--project-id", "p", "--workflow-id", "a", "--delete-workflow-id", "b", "--yes"}

	f.status = http.StatusConflict
	f.body = `{"message":"overlap","issues":[{"type":"workflow-removal-conflict","workflowId":"b"}]}`
	got := f.run(args...)
	if got.code != ExitError || !strings.Contains(got.stderr, "409") || !strings.Contains(got.stderr, "workflow-removal-conflict") || !strings.Contains(got.stderr, "--delete-workflow-id") {
		t.Errorf("409 result = %+v, want the removal-conflict remediation", got)
	}

	f.status = http.StatusUnprocessableEntity
	f.body = `{"message":"denied","issues":[{"type":"workflow-removal-forbidden","workflowId":"b"}]}`
	got = f.run(args...)
	if got.code != ExitError || !strings.Contains(got.stderr, "422") || !strings.Contains(got.stderr, "workflow:delete") {
		t.Errorf("422 result = %+v, want the delete-scope remediation", got)
	}

	f.status = http.StatusBadRequest
	f.body = `{"message":"not a project package"}`
	got = f.run(args...)
	if got.code != ExitError || !strings.Contains(got.stderr, "400") || !strings.Contains(got.stderr, "project package") || !strings.Contains(got.stderr, "n8n package export --project-id") {
		t.Errorf("400 result = %+v, want the project-package hint", got)
	}

	f.status = http.StatusForbidden
	f.body = `{"message":"denied"}`
	got = f.run(args...)
	if got.code != ExitError || !strings.Contains(got.stderr, "workflow:import") || !strings.Contains(got.stderr, "workflow:delete") || !strings.Contains(got.stderr, "n8n discover --resource n8npackage") {
		t.Errorf("403 result = %+v, want both scopes and the discover hint", got)
	}

	f.status = http.StatusNotFound
	got = f.run(args...)
	if got.code != ExitError || !strings.Contains(got.stderr, "Packages") || !strings.Contains(got.stderr, "n8n discover --resource n8npackage") {
		t.Errorf("404 result = %+v, want the availability hint", got)
	}
}

const cliPackageImportResultUpdated = `{
  "package":{"sourceN8nVersion":"2.46.4","sourceId":"pkg-3","exportedAt":"2026-11-01T00:00:00.000Z"},
  "workflows":[],"removedWorkflows":[],"removedFolders":[],"folders":[],"projects":[],
  "bindings":{"workflows":{},"credentials":{"c-up":"t-up"}},
  "credentials":{"matched":["c-ok"],"stubbed":[],"seeded":[],"incomplete":[],"updated":["c-up"]},
  "dataTables":{"matched":0,"created":0,"updated":0},
  "variables":{"matched":[],"missing":[],"created":[],"stubbed":[],"updated":[]},
  "tags":{"matched":[],"created":[],"renamed":[],"reconciled":[],"skipped":[]}
}`

func TestPackageImportCredentialConflictPolicy(t *testing.T) {
	f := packageFixture(t, cliPackageImportResultUpdated)
	archive := writePackageArchive(t, cliPackageArchive)
	before := f.requestCount()

	got := f.run("package", "import", "--file", archive, "--conflict-policy", "skip", "--credential-conflict-policy", "replace", "--yes")
	if got.code != ExitError || f.requestCount() != before {
		t.Fatalf("bad policy result = %+v, requests = %d want %d", got, f.requestCount(), before)
	}
	for _, want := range []string{`unknown credential-conflict policy "replace"`, "keep-existing, overwrite, fail"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr = %q, want %q", got.stderr, want)
		}
	}

	f.stdin = "no\n"
	got = f.run("package", "import", "--file", archive, "--conflict-policy", "skip", "--credential-conflict-policy", "overwrite")
	if got.code != ExitError || f.requestCount() != before || !strings.Contains(got.stderr, "Credential overwrite writes the package's names and expression values") {
		t.Errorf("declined overwrite result = %+v, want the overwrite warning in the prompt and no request", got)
	}

	got = f.run("package", "import", "--file", archive, "--conflict-policy", "skip", "--credential-conflict-policy", "overwrite", "--yes")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	fields, _, _ := parseCLIImportMultipart(t, f)
	if fields["credentialConflictPolicy"] != "overwrite" {
		t.Errorf("fields = %v, want credentialConflictPolicy overwrite", fields)
	}
	if !strings.Contains(got.stdout, "1 matched, 1 updated, 0 stubbed, 0 seeded, 0 incomplete") {
		t.Errorf("stdout missing the updated count:\n%s", got.stdout)
	}
	for _, want := range []string{"1 matched credential(s) overwritten", "t-up", "credentials.updated"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, got.stderr)
		}
	}
	if strings.Contains(got.stdout, "overwritten") {
		t.Errorf("stdout = %q, want the overwrite note on stderr only", got.stdout)
	}

	got = f.run("package", "import", "--file", archive, "--conflict-policy", "skip", "--yes")
	if got.code != ExitSuccess {
		t.Fatalf("unset exit = %d, stderr: %s", got.code, got.stderr)
	}
	fields, _, _ = parseCLIImportMultipart(t, f)
	if _, sent := fields["credentialConflictPolicy"]; sent {
		t.Errorf("fields = %v, want credentialConflictPolicy omitted when the flag is unset", fields)
	}

	got = f.run("package", "import", "--file", archive, "--conflict-policy", "skip", "--yes", "--output", "json")
	if got.code != ExitSuccess {
		t.Fatalf("json exit = %d, stderr: %s", got.code, got.stderr)
	}
	var decoded struct {
		Credentials struct {
			Updated []string `json:"updated"`
		} `json:"credentials"`
	}
	if err := json.Unmarshal([]byte(got.stdout), &decoded); err != nil || len(decoded.Credentials.Updated) != 1 || decoded.Credentials.Updated[0] != "c-up" {
		t.Errorf("json = %s (error %v), want credentials.updated kept", got.stdout, err)
	}
}

func TestPackageImportToleratesAbsentCredentialsUpdated(t *testing.T) {
	f := packageFixture(t, cliPackageImportResult)
	archive := writePackageArchive(t, cliPackageArchive)

	for _, args := range [][]string{
		{"package", "import", "--file", archive, "--conflict-policy", "skip", "--yes"},
		{"package", "import-selection", "--file", archive, "--project-id", "p1", "--workflow-id", "wf-src", "--yes"},
	} {
		got := f.run(args...)
		if got.code != ExitSuccess {
			t.Fatalf("%v exit = %d, stderr: %s", args, got.code, got.stderr)
		}
		if !strings.Contains(got.stdout, "0 matched, 0 updated, 1 stubbed") || strings.Contains(got.stderr, "overwritten") {
			t.Errorf("%v output:\n--- stdout ---\n%s\n--- stderr ---\n%s\nwant 0 updated and no overwrite note", args, got.stdout, got.stderr)
		}
	}
}

func TestPackageImportSelectionReportsCredentialsUpdated(t *testing.T) {
	f := packageFixture(t, cliPackageImportResultUpdated)
	archive := writePackageArchive(t, cliPackageArchive)

	got := f.run("package", "import-selection", "--file", archive, "--project-id", "p1", "--workflow-id", "wf-src", "--yes")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	if !strings.Contains(got.stdout, "1 updated") || !strings.Contains(got.stderr, "t-up") {
		t.Errorf("output:\n--- stdout ---\n%s\n--- stderr ---\n%s\nwant the updated credential", got.stdout, got.stderr)
	}
}

const cliPackageBlockedNewIssues = `{"message":"import blocked","issues":[
{"type":"agent-conflict","kind":"existing","sourceAgentId":"ag-1","projectId":"p1","targetIds":["ag-x"]},
{"type":"agent-invalid","sourceAgentId":"ag-2","path":"agents/ag-2.json","message":"missing model"},
{"type":"agent-dependency-unresolved","sourceAgentId":"ag-3","projectId":"p1","dependencyType":"credential","referenceId":"c-9","path":"tools[1]","reason":"missing"},
{"type":"agent-policy-violation","sourceAgentId":"ag-4","name":"Helper","violations":[{"kind":"block","checkId":"no-shell","message":"shell tool not allowed"}]},
{"type":"policy-violation","sourceWorkflowId":"wf-2","name":"Mailer","violations":[{"kind":"node-type-deprecated","checkId":"deprecation","message":"node deprecated","managedBy":"n8n"},{"kind":"node-type-unavailable","checkId":"node-allowlist","message":"node not allowed","scope":"project","managedBy":"admin","optInAvailable":true}]},
{"type":"workflow-folder-conflict","sourceWorkflowId":"wf-1","existingWorkflowId":"wf-9","existingParentFolderId":"f-old","targetFolderId":null,"name":"Flow"},
{"type":"credential-policy-violation","sourceId":"c-1","targetId":"t-1","name":"Slack","credentialType":"slackApi","usedBy":[],"violations":[{"kind":"deny","checkId":"no-update","message":"updates refused"}]},
{"type":"future-thing","detail":"kept"}]}`

func TestPackageImportBlockedListsIssues(t *testing.T) {
	archive := writePackageArchive(t, cliPackageArchive)
	wantLines := []string{
		"Blocking issues (8):",
		`  - agent-conflict (existing): agent "ag-1" in project "p1" matches existing agent(s) ag-x`,
		`  - agent-invalid: agent "ag-2" at agents/ag-2.json: missing model`,
		`  - agent-dependency-unresolved: agent "ag-3" in project "p1": credential "c-9" at tools[1] is missing`,
		`  - agent-policy-violation: agent "Helper" (ag-4) refused: no-shell: shell tool not allowed`,
		`  - policy-violation: workflow "Mailer" (wf-2) refused: deprecation: node deprecated (n8n policy); node-allowlist: node not allowed (admin policy, opt-in available)`,
		`  - workflow-folder-conflict: workflow "Flow" (wf-1) matches existing workflow "wf-9" in folder "f-old", but the import targets the project root`,
		`  - credential-policy-violation: credential "Slack" (c-1, type slackApi, update of target "t-1") refused: no-update: updates refused`,
		`  - future-thing: detail="kept"`,
	}
	for _, tc := range []struct {
		name   string
		status int
		args   []string
		want   string
	}{
		{"import 409", http.StatusConflict, []string{"package", "import", "--file", archive, "--conflict-policy", "fail", "--yes"}, "--credential-conflict-policy"},
		{"import 422", http.StatusUnprocessableEntity, []string{"package", "import", "--file", archive, "--conflict-policy", "fail", "--yes"}, "credential:update"},
		{"selection 409", http.StatusConflict, []string{"package", "import-selection", "--file", archive, "--project-id", "p1", "--workflow-id", "wf-1", "--yes"}, "409"},
		{"selection 422", http.StatusUnprocessableEntity, []string{"package", "import-selection", "--file", archive, "--project-id", "p1", "--workflow-id", "wf-1", "--yes"}, "422"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := packageFixture(t, "")
			f.route = func(*http.Request, int) (int, string) { return tc.status, cliPackageBlockedNewIssues }
			got := f.run(tc.args...)
			if got.code != ExitError {
				t.Fatalf("exit = %d, want %d (stderr: %s)", got.code, ExitError, got.stderr)
			}
			if got.stdout != "" {
				t.Errorf("stdout = %q, want empty: issues are diagnostics", got.stdout)
			}
			for _, want := range append(wantLines, tc.want) {
				if !strings.Contains(got.stderr, want) {
					t.Errorf("stderr missing %q:\n%s", want, got.stderr)
				}
			}
			if strings.Contains(got.stderr, "null") {
				t.Errorf("stderr = %q, want a null target folder rendered as the project root", got.stderr)
			}
		})
	}
}
