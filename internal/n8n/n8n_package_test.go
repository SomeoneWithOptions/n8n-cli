package n8n

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

const packageArchiveBytes = "\x1f\x8b\x08\x00fake-gzip-package"

const packageImportResultJSON = `{
  "package":{"sourceN8nVersion":"1.0.0","sourceId":"pkg-1","exportedAt":"2026-09-17T00:00:00.000Z"},
  "workflows":[{"sourceWorkflowId":"wf-src","localId":"wf-local","name":"Example","projectId":"p1","parentFolderId":null,"activeVersionId":null,"isArchived":false,"publishing":{"state":"unpublished"},"status":"created"}],
  "removedWorkflows":[],
  "removedFolders":[],
  "folders":[],
  "projects":[],
  "bindings":{"workflows":{"wf-src":"wf-local"},"credentials":{}},
  "credentials":{"matched":[],"stubbed":["cred-1"]},
  "dataTables":{"matched":0,"created":0},
  "variables":{"matched":[],"missing":[],"created":[],"stubbed":[],"updated":[]},
  "tags":{"matched":[],"created":[],"renamed":[],"reconciled":[],"skipped":[]},
  "extraFieldAddedLater":"ignored"
}`

func exportGzipHandler(t *testing.T, counts, disposition string) func(http.ResponseWriter, *http.Request) {
	t.Helper()
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/gzip")
		if counts != "" {
			w.Header().Set(ExportCountsHeader, counts)
		}
		if disposition != "" {
			w.Header().Set("Content-Disposition", disposition)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(packageArchiveBytes))
	}
}

func TestExportPackageStreamsArchive(t *testing.T) {
	server := newCommunityPackageServer(t, exportGzipHandler(t, `{"workflows":1,"folders":0,"credentials":0,"dataTables":0,"variables":0}`, `attachment; filename="workflows.n8np"`))

	var out bytes.Buffer
	result, err := server.client(t).ExportPackage(context.Background(), ExportPackageRequest{
		WorkflowIDs: []string{"abc"},
	}, &out)
	if err != nil {
		t.Fatalf("ExportPackage: %v", err)
	}
	req, raw := server.last(t)
	if req.Method != http.MethodPost || req.URL.Path != BasePath+N8nPackageExportPath {
		t.Errorf("request = %s %s, want POST %s", req.Method, req.URL.Path, BasePath+N8nPackageExportPath)
	}
	if got := req.Header.Get(HeaderAPIKey); got != "community-secret" {
		t.Errorf("%s = %q, want API key", HeaderAPIKey, got)
	}
	if accept := req.Header.Get("Accept"); accept != "application/gzip" {
		t.Errorf("Accept = %q, want application/gzip", accept)
	}
	if ctype := req.Header.Get("Content-Type"); ctype != contentTypeJSON {
		t.Errorf("Content-Type = %q, want %q", ctype, contentTypeJSON)
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(raw), &sent); err != nil {
		t.Fatalf("request body is not JSON: %v\n%s", err, raw)
	}
	if ids, ok := sent["workflowIds"].([]any); !ok || len(ids) != 1 || ids[0] != "abc" {
		t.Errorf("workflowIds = %v, want [abc]", sent["workflowIds"])
	}
	if _, omitted := sent["includeVariableValues"]; omitted {
		t.Errorf("includeVariableValues = present, want omitted when unset")
	}
	if out.String() != packageArchiveBytes {
		t.Errorf("archive = %q, want the streamed gzip bytes", out.String())
	}
	if result.Bytes != int64(len(packageArchiveBytes)) {
		t.Errorf("bytes = %d, want %d", result.Bytes, len(packageArchiveBytes))
	}
	if result.Counts["workflows"] != 1 {
		t.Errorf("counts = %v, want workflows 1", result.Counts)
	}
	if result.Filename != "workflows.n8np" {
		t.Errorf("filename = %q, want workflows.n8np", result.Filename)
	}
}

func TestExportPackageOptionalBools(t *testing.T) {
	server := newCommunityPackageServer(t, exportGzipHandler(t, "", ""))

	var out bytes.Buffer
	_, err := server.client(t).ExportPackage(context.Background(), ExportPackageRequest{
		ProjectIDs:            []string{"p1"},
		IncludeVariableValues: Bool(false),
		IncludeTags:           Bool(true),
		IncludeArchived:       Bool(true),
	}, &out)
	if err != nil {
		t.Fatalf("ExportPackage: %v", err)
	}
	_, raw := server.last(t)
	var sent map[string]any
	if err := json.Unmarshal([]byte(raw), &sent); err != nil {
		t.Fatalf("request body is not JSON: %v\n%s", err, raw)
	}
	if sent["includeVariableValues"] != false || sent["includeTags"] != true || sent["includeArchived"] != true {
		t.Errorf("bools = %v, want explicit false/true/true", sent)
	}
}

func TestExportPackageSendsCurrentFieldNames(t *testing.T) {
	server := newCommunityPackageServer(t, exportGzipHandler(t, `{"agents":1,"workflows":1}`, ""))

	var out bytes.Buffer
	_, err := server.client(t).ExportPackage(context.Background(), ExportPackageRequest{
		AgentIDs:         []string{"ag1"},
		WorkflowIDs:      []string{"wf1"},
		DependencyPolicy: ExportDependencyIncludeInPackage,
		VersionPolicy:    ExportVersionPreferPublished,
	}, &out)
	if err != nil {
		t.Fatalf("ExportPackage: %v", err)
	}
	_, raw := server.last(t)
	var sent map[string]any
	if err := json.Unmarshal([]byte(raw), &sent); err != nil {
		t.Fatalf("request body is not JSON: %v\n%s", err, raw)
	}
	want := map[string]any{
		"agentIds":         []any{"ag1"},
		"workflowIds":      []any{"wf1"},
		"dependencyPolicy": "include-in-package",
		"versionPolicy":    "prefer-published",
	}
	if diff := cmp.Diff(want, sent); diff != "" {
		t.Errorf("export body mismatch (-want +got):\n%s", diff)
	}
}

func TestExportPackageAcceptsEveryPolicyValue(t *testing.T) {
	server := newCommunityPackageServer(t, exportGzipHandler(t, "", ""))
	client := server.client(t)
	var out bytes.Buffer
	for _, policy := range exportDependencyPolicies {
		if _, err := client.ExportPackage(context.Background(), ExportPackageRequest{ProjectIDs: []string{"p"}, DependencyPolicy: policy}, &out); err != nil {
			t.Errorf("dependency policy %q: %v", policy, err)
		}
	}
	for _, policy := range exportVersionPolicies {
		if _, err := client.ExportPackage(context.Background(), ExportPackageRequest{ProjectIDs: []string{"p"}, VersionPolicy: policy}, &out); err != nil {
			t.Errorf("version policy %q: %v", policy, err)
		}
	}
	many := make([]string, maxExportIDs)
	for i := range many {
		many[i] = "p"
	}
	if _, err := client.ExportPackage(context.Background(), ExportPackageRequest{ProjectIDs: many}, &out); err != nil {
		t.Errorf("300 project IDs: %v, want accepted", err)
	}
}

func TestExportPackageValidation(t *testing.T) {
	server := newCommunityPackageServer(t, exportGzipHandler(t, "", ""))
	client := server.client(t)
	var out bytes.Buffer

	cases := []ExportPackageRequest{
		{},
		{WorkflowIDs: []string{""}},
		{WorkflowIDs: []string{"  padded "}},
		{WorkflowIDs: []string{"a"}, ProjectIDs: []string{"p"}},
		{FolderIDs: []string{"f"}, ProjectIDs: []string{"p"}},
		{AgentIDs: []string{"ag"}, ProjectIDs: []string{"p"}},
		{AgentIDs: []string{" "}},
		{ProjectIDs: []string{"p", ""}},
		{WorkflowIDs: []string{"a"}, DependencyPolicy: "sometimes"},
		{WorkflowIDs: []string{"a"}, VersionPolicy: "sometimes"},
		{WorkflowIDs: []string{"a"}, CredentialExportPolicy: "sometimes"},
	}
	for i, request := range cases {
		if _, err := client.ExportPackage(context.Background(), request, &out); err == nil {
			t.Errorf("case %d: want a validation error", i)
		}
	}
	many := make([]string, maxExportIDs+1)
	for i := range many {
		many[i] = "w"
	}
	for name, request := range map[string]ExportPackageRequest{
		"agentIds":    {AgentIDs: many},
		"workflowIds": {WorkflowIDs: many},
		"folderIds":   {FolderIDs: many},
		"projectIds":  {ProjectIDs: many},
	} {
		if _, err := client.ExportPackage(context.Background(), request, &out); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("301 %s: error = %v, want a validation error naming the field", name, err)
		}
	}
	if len(server.requests) != 0 {
		t.Errorf("requests = %d, want 0 before transport", len(server.requests))
	}
	if _, err := client.ExportPackage(context.Background(), ExportPackageRequest{WorkflowIDs: []string{"a"}}, nil); err == nil {
		t.Error("nil writer: want an error")
	}
}

func TestExportPackageErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		check  func(error) bool
	}{
		{"bad request", http.StatusBadRequest, `{"message":"1 workflow(s) not found"}`, func(err error) bool { return IsStatus(err, http.StatusBadRequest) }},
		{"unauthorized", http.StatusUnauthorized, `{"message":"unauthorized"}`, IsUnauthorized},
		{"forbidden", http.StatusForbidden, `{"message":"denied"}`, IsForbidden},
		{"not found", http.StatusNotFound, `{"message":"not found"}`, IsNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newCommunityPackageServer(t, packageJSONHandler(tc.status, tc.body))
			var out bytes.Buffer
			_, err := server.client(t).ExportPackage(context.Background(), ExportPackageRequest{WorkflowIDs: []string{"a"}}, &out)
			if err == nil || !tc.check(err) {
				t.Fatalf("error = %v, want the %d behavior", err, tc.status)
			}
		})
	}
}

func TestExportPackageBadCountsHeader(t *testing.T) {
	server := newCommunityPackageServer(t, exportGzipHandler(t, "not-json", ""))
	var out bytes.Buffer
	_, err := server.client(t).ExportPackage(context.Background(), ExportPackageRequest{WorkflowIDs: []string{"a"}}, &out)
	if err == nil || !strings.Contains(err.Error(), ExportCountsHeader) {
		t.Fatalf("error = %v, want the counts header failure", err)
	}
}

func TestExportPackageNilContext(t *testing.T) {
	server := newCommunityPackageServer(t, exportGzipHandler(t, "", ""))
	var out bytes.Buffer
	// A nil context is the behavior under test, so it is bound to a variable
	// rather than written as a literal that the analysers reject.
	var ctx context.Context
	if _, err := server.client(t).ExportPackage(ctx, ExportPackageRequest{WorkflowIDs: []string{"a"}}, &out); err == nil {
		t.Error("nil context: want an error")
	}
}

func multipartReader(contentType string, raw []byte) (*multipart.Reader, error) {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return nil, err
	}
	if mediaType != "multipart/form-data" {
		return nil, io.ErrUnexpectedEOF
	}
	return multipart.NewReader(bytes.NewReader(raw), params["boundary"]), nil
}

func parseMultipartImport(t *testing.T, req *http.Request, raw []byte) (map[string]string, string, string) {
	t.Helper()
	contentType := req.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "multipart/form-data") {
		t.Fatalf("Content-Type = %q, want multipart/form-data", contentType)
	}
	server := req
	_ = server
	// Re-parse from the captured raw body: the handler already consumed it.
	mr, err := multipartReader(contentType, raw)
	if err != nil {
		t.Fatalf("multipart reader: %v", err)
	}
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
		name := part.FormName()
		data, err := io.ReadAll(part)
		if err != nil {
			t.Fatalf("read part %s: %v", name, err)
		}
		if name == "package" {
			fileBytes = string(data)
			filename = part.FileName()
		} else {
			fields[name] = string(data)
		}
	}
	return fields, fileBytes, filename
}

func TestImportPackageStreamsMultipart(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, packageImportResultJSON))

	archive := strings.NewReader(packageArchiveBytes)
	result, err := server.client(t).ImportPackage(context.Background(), ImportPackageRequest{
		ConflictPolicy:    ImportConflictFail,
		IDPolicy:          ImportIDSource,
		ProjectID:         "p1",
		TagConflictPolicy: ImportTagConflictRename,
	}, archive, "workflows.n8np")
	if err != nil {
		t.Fatalf("ImportPackage: %v", err)
	}
	req, raw := server.last(t)
	if req.Method != http.MethodPost || req.URL.Path != BasePath+N8nPackageImportPath {
		t.Errorf("request = %s %s, want POST %s", req.Method, req.URL.Path, BasePath+N8nPackageImportPath)
	}
	if got := req.Header.Get(HeaderAPIKey); got != "community-secret" {
		t.Errorf("%s = %q, want API key", HeaderAPIKey, got)
	}
	fields, fileBytes, filename := parseMultipartImport(t, req, []byte(raw))
	if fields["conflictPolicy"] != ImportConflictFail {
		t.Errorf("conflictPolicy = %q, want fail", fields["conflictPolicy"])
	}
	if fields["idPolicy"] != ImportIDSource {
		t.Errorf("idPolicy = %q, want source", fields["idPolicy"])
	}
	if fields["projectId"] != "p1" || fields["tagConflictPolicy"] != ImportTagConflictRename {
		t.Errorf("fields = %v, want project and tag policies", fields)
	}
	if _, omitted := fields["folderConflictPolicy"]; omitted {
		t.Errorf("folderConflictPolicy = present, want omitted when unset")
	}
	if fileBytes != packageArchiveBytes {
		t.Errorf("package bytes = %q, want the streamed archive", fileBytes)
	}
	if filename != "workflows.n8np" {
		t.Errorf("filename = %q, want workflows.n8np", filename)
	}

	want := ImportedWorkflow{
		SourceWorkflowID: "wf-src",
		LocalID:          "wf-local",
		Name:             "Example",
		ProjectID:        "p1",
		Publishing:       ImportPublishing{State: "unpublished"},
		Status:           "created",
	}
	if diff := cmp.Diff(want, result.Workflows[0]); diff != "" {
		t.Errorf("workflow mismatch (-want +got):\n%s", diff)
	}
	if result.Package.SourceID != "pkg-1" || result.Credentials.Stubbed[0] != "cred-1" {
		t.Errorf("result = %+v, want the package id and stubbed credential", result)
	}
	if result.Bindings.Workflows["wf-src"] != "wf-local" {
		t.Errorf("bindings = %+v, want wf-src to wf-local", result.Bindings)
	}
}

func TestImportPackageAcceptsNewModes(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, packageImportResultJSON))
	client := server.client(t)

	for _, tc := range []struct {
		credential, schema string
	}{
		{ImportCredentialMissingCreateWithValues, ImportDataTableSchemaOverwrite},
		{ImportCredentialMissingCreateStub, ImportDataTableSchemaOverwriteNonDestructive},
	} {
		_, err := client.ImportPackage(context.Background(), ImportPackageRequest{
			ConflictPolicy:          ImportConflictSkip,
			IDPolicy:                ImportIDSource,
			CredentialMissingMode:   tc.credential,
			DataTableSchemaConflict: tc.schema,
		}, strings.NewReader(packageArchiveBytes), "p.n8np")
		if err != nil {
			t.Fatalf("ImportPackage(%s, %s): %v", tc.credential, tc.schema, err)
		}
		req, raw := server.last(t)
		fields, _, _ := parseMultipartImport(t, req, []byte(raw))
		if fields["credentialMissingMode"] != tc.credential || fields["dataTableSchemaConflictPolicy"] != tc.schema {
			t.Errorf("fields = %v, want credential %q and schema %q", fields, tc.credential, tc.schema)
		}
	}
}

func TestImportPackageResultKeepsNewFields(t *testing.T) {
	body := `{
  "package":{"sourceN8nVersion":"2.0.0","sourceId":"pkg-2","exportedAt":"2026-10-01T00:00:00.000Z"},
  "workflows":[],"removedWorkflows":[],"removedFolders":[],"folders":[],"projects":[],
  "bindings":{"workflows":{},"credentials":{"c-seeded":"t-seeded","c-partial":"t-partial"}},
  "credentials":{"matched":[],"stubbed":[],"seeded":["c-seeded"],"incomplete":["c-partial"],"futureBucket":["x"]},
  "dataTables":{"matched":1,"created":0,"updated":2},
  "variables":{"matched":[],"missing":[],"created":[],"stubbed":[],"updated":[]},
  "tags":{"matched":[],"created":[],"renamed":[],"reconciled":[],"skipped":[]},
  "futureSection":{"created":["ag-1"]}
}`
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, body))

	result, err := server.client(t).ImportPackage(context.Background(), ImportPackageRequest{
		ConflictPolicy: ImportConflictSkip,
		IDPolicy:       ImportIDSource,
	}, strings.NewReader(packageArchiveBytes), "p.n8np")
	if err != nil {
		t.Fatalf("ImportPackage: %v", err)
	}
	wantCredentials := ImportCredentials{Matched: []string{}, Stubbed: []string{}, Seeded: []string{"c-seeded"}, Incomplete: []string{"c-partial"}}
	if diff := cmp.Diff(wantCredentials, result.Credentials); diff != "" {
		t.Errorf("credentials mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(ImportDataTables{Matched: 1, Updated: 2}, result.DataTables); diff != "" {
		t.Errorf("data tables mismatch (-want +got):\n%s", diff)
	}

	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var got, want any
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatalf("re-decode: %v", err)
	}
	if err := json.Unmarshal([]byte(body), &want); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("round trip lost data (-want +got):\n%s", diff)
	}

	built := ImportPackageResult{DataTables: ImportDataTables{Updated: 3}}
	encoded, err = json.Marshal(built)
	if err != nil || !strings.Contains(string(encoded), `"updated":3`) {
		t.Errorf("Marshal without raw = %s (error %v), want the typed fields", encoded, err)
	}
}

func TestImportBlockedErrorNamesItsPath(t *testing.T) {
	resp := &http.Response{StatusCode: http.StatusConflict, Status: "409 Conflict", Header: http.Header{}}
	blocked := newImportBlockedError(resp, "/n8n-packages/import-selection", []byte(`{"message":"overlap","issues":[{"type":"workflow-removal-conflict"}]}`))
	if blocked.Path != "/n8n-packages/import-selection" {
		t.Errorf("path = %q, want the selection endpoint", blocked.Path)
	}
	if !strings.Contains(blocked.Error(), "POST /n8n-packages/import-selection") {
		t.Errorf("error = %q, want the path in the message", blocked.Error())
	}
}

func TestImportPackageDefaultsFilename(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, packageImportResultJSON))

	_, err := server.client(t).ImportPackage(context.Background(), ImportPackageRequest{
		ConflictPolicy: ImportConflictSkip,
		IDPolicy:       ImportIDSource,
	}, strings.NewReader(packageArchiveBytes), "")
	if err != nil {
		t.Fatalf("ImportPackage: %v", err)
	}
	req, raw := server.last(t)
	_, _, filename := parseMultipartImport(t, req, []byte(raw))
	if filename != DefaultImportPackageFilename {
		t.Errorf("filename = %q, want %q", filename, DefaultImportPackageFilename)
	}
}

func TestImportPackageValidation(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, packageImportResultJSON))
	client := server.client(t)
	archive := func() io.Reader { return strings.NewReader(packageArchiveBytes) }

	cases := []ImportPackageRequest{
		{},
		{ConflictPolicy: "sometimes", IDPolicy: ImportIDSource},
		{ConflictPolicy: ImportConflictFail},
		{ConflictPolicy: ImportConflictFail, IDPolicy: "sometimes"},
		{ConflictPolicy: ImportConflictFail, IDPolicy: ImportIDSource, CredentialMatchingMode: "sometimes"},
		{ConflictPolicy: ImportConflictFail, IDPolicy: ImportIDSource, Bindings: "[1,2]"},
		{ConflictPolicy: ImportConflictFail, IDPolicy: ImportIDSource, Bindings: "not-json"},
		{ConflictPolicy: ImportConflictFail, IDPolicy: ImportIDSource, ProjectID: " padded "},
		{ConflictPolicy: ImportConflictFail, IDPolicy: ImportIDSource, OverwriteDeletionPolicy: "sometimes"},
		{ConflictPolicy: ImportConflictFail, IDPolicy: ImportIDSource, VariableParentPolicy: "sometimes"},
	}
	for i, request := range cases {
		if _, err := client.ImportPackage(context.Background(), request, archive(), "p.n8np"); err == nil {
			t.Errorf("case %d: want a validation error", i)
		}
	}
	if _, err := client.ImportPackage(context.Background(), ImportPackageRequest{
		ConflictPolicy: ImportConflictFail,
		IDPolicy:       ImportIDSource,
	}, nil, "p.n8np"); err == nil {
		t.Error("nil archive: want an error")
	}
	if len(server.requests) != 0 {
		t.Errorf("requests = %d, want 0 before transport", len(server.requests))
	}
}

func TestImportPackageBlockedPreservesIssues(t *testing.T) {
	body := `{"message":"import blocked","issues":[{"type":"workflow-conflict","sourceWorkflowId":"a","existingWorkflowId":"b","name":"Example"},{"type":"tag-conflict","kind":"fail-policy","sourceTagId":"t","name":"Tag","customFutureField":1}]}`
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusConflict, body))

	_, err := server.client(t).ImportPackage(context.Background(), ImportPackageRequest{
		ConflictPolicy: ImportConflictFail,
		IDPolicy:       ImportIDSource,
	}, strings.NewReader(packageArchiveBytes), "p.n8np")
	if err == nil || !IsImportConflict(err) || IsImportUnprocessable(err) {
		t.Fatalf("error = %v, want a 409 blocked error", err)
	}
	blocked, ok := AsImportBlocked(err)
	if !ok {
		t.Fatalf("AsImportBlocked(%v) = false, want true", err)
	}
	if blocked.Message != "import blocked" || len(blocked.Issues) != 2 {
		t.Fatalf("blocked = %+v, want the message and 2 issues", blocked)
	}
	if blocked.Issues[0].Type != "workflow-conflict" || blocked.Issues[1].Type != "tag-conflict" {
		t.Errorf("issue types = %q, %q", blocked.Issues[0].Type, blocked.Issues[1].Type)
	}
	if !strings.Contains(string(blocked.Issues[1].Raw), "customFutureField") {
		t.Errorf("raw issue = %s, want the unknown field preserved", blocked.Issues[1].Raw)
	}
	if !strings.Contains(err.Error(), "409") || !strings.Contains(err.Error(), "2 issue(s)") {
		t.Errorf("error = %q, want status and issue summary", err.Error())
	}
}

func TestImportPackageUnprocessable(t *testing.T) {
	body := `{"message":"missing credentials","issues":[{"type":"credential-missing","credentialId":"c1"}]}`
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusUnprocessableEntity, body))

	_, err := server.client(t).ImportPackage(context.Background(), ImportPackageRequest{
		ConflictPolicy: ImportConflictSkip,
		IDPolicy:       ImportIDNew,
	}, strings.NewReader(packageArchiveBytes), "p.n8np")
	if err == nil || !IsImportUnprocessable(err) || IsImportConflict(err) {
		t.Fatalf("error = %v, want a 422 blocked error", err)
	}
}

func TestImportPackageOtherErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		check  func(error) bool
	}{
		{"bad request", http.StatusBadRequest, `{"message":"bad bindings"}`, func(err error) bool { return IsStatus(err, http.StatusBadRequest) }},
		{"unauthorized", http.StatusUnauthorized, `{"message":"unauthorized"}`, IsUnauthorized},
		{"forbidden", http.StatusForbidden, `{"message":"denied"}`, IsForbidden},
		{"not found", http.StatusNotFound, `{"message":"not found"}`, IsNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newCommunityPackageServer(t, packageJSONHandler(tc.status, tc.body))
			_, err := server.client(t).ImportPackage(context.Background(), ImportPackageRequest{
				ConflictPolicy: ImportConflictSkip,
				IDPolicy:       ImportIDSource,
			}, strings.NewReader(packageArchiveBytes), "p.n8np")
			if err == nil || !tc.check(err) {
				t.Fatalf("error = %v, want the %d behavior", err, tc.status)
			}
			if _, blocked := AsImportBlocked(err); blocked {
				t.Errorf("error = %v, want a plain API error, not a blocked error", err)
			}
		})
	}
}

func TestImportPackageSelectionStreamsMultipart(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, packageImportResultJSON))

	result, err := server.client(t).ImportPackageSelection(context.Background(), ImportPackageSelectionRequest{
		ProjectID:               "src-project",
		WorkflowIDs:             []string{"wf-1", "wf-2"},
		DeletedWorkflowIDs:      []string{"wf-3"},
		ConflictPolicy:          ImportConflictSkip,
		IDPolicy:                ImportIDNew,
		OverwriteDeletionPolicy: ImportDeletionHardDelete,
	}, strings.NewReader(packageArchiveBytes), "project.n8np")
	if err != nil {
		t.Fatalf("ImportPackageSelection: %v", err)
	}
	req, raw := server.last(t)
	if req.Method != http.MethodPost || req.URL.Path != BasePath+N8nPackageImportSelectionPath {
		t.Errorf("request = %s %s, want POST %s", req.Method, req.URL.Path, BasePath+N8nPackageImportSelectionPath)
	}
	if got := req.Header.Get(HeaderAPIKey); got != "community-secret" {
		t.Errorf("%s = %q, want API key", HeaderAPIKey, got)
	}
	fields, fileBytes, filename := parseMultipartImport(t, req, []byte(raw))
	want := map[string]string{
		"selectedProjectId":       "src-project",
		"selectedWorkflowIds":     `["wf-1","wf-2"]`,
		"deletedWorkflowIds":      `["wf-3"]`,
		"conflictPolicy":          ImportConflictSkip,
		"idPolicy":                ImportIDNew,
		"overwriteDeletionPolicy": ImportDeletionHardDelete,
	}
	if diff := cmp.Diff(want, fields); diff != "" {
		t.Errorf("fields mismatch (-want +got):\n%s", diff)
	}
	if fileBytes != packageArchiveBytes || filename != "project.n8np" {
		t.Errorf("package = %q (%q), want the streamed archive and its name", fileBytes, filename)
	}
	if len(result.Workflows) != 1 || result.Workflows[0].LocalID != "wf-local" {
		t.Errorf("result = %+v, want the shared import result", result)
	}
}

func TestImportPackageSelectionOmitsUnsetFields(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, packageImportResultJSON))

	_, err := server.client(t).ImportPackageSelection(context.Background(), ImportPackageSelectionRequest{
		ProjectID:          "src-project",
		DeletedWorkflowIDs: []string{"wf-3"},
		IDPolicy:           ImportIDSource,
	}, strings.NewReader(packageArchiveBytes), "")
	if err != nil {
		t.Fatalf("ImportPackageSelection: %v", err)
	}
	req, raw := server.last(t)
	fields, _, filename := parseMultipartImport(t, req, []byte(raw))
	want := map[string]string{
		"selectedProjectId":   "src-project",
		"selectedWorkflowIds": `[]`,
		"deletedWorkflowIds":  `["wf-3"]`,
		"idPolicy":            ImportIDSource,
	}
	if diff := cmp.Diff(want, fields); diff != "" {
		t.Errorf("delete-only fields mismatch (-want +got):\n%s", diff)
	}
	if filename != DefaultImportPackageFilename {
		t.Errorf("filename = %q, want %q", filename, DefaultImportPackageFilename)
	}

	_, err = server.client(t).ImportPackageSelection(context.Background(), ImportPackageSelectionRequest{
		ProjectID:   "src-project",
		WorkflowIDs: []string{"wf-1"},
		IDPolicy:    ImportIDSource,
	}, strings.NewReader(packageArchiveBytes), "p.n8np")
	if err != nil {
		t.Fatalf("ImportPackageSelection: %v", err)
	}
	req, raw = server.last(t)
	fields, _, _ = parseMultipartImport(t, req, []byte(raw))
	for _, name := range []string{"deletedWorkflowIds", "conflictPolicy", "overwriteDeletionPolicy"} {
		if _, present := fields[name]; present {
			t.Errorf("%s = present, want omitted when unset", name)
		}
	}
}

func TestImportPackageSelectionValidation(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, packageImportResultJSON))
	client := server.client(t)

	base := func(mutate func(*ImportPackageSelectionRequest)) ImportPackageSelectionRequest {
		request := ImportPackageSelectionRequest{
			ProjectID:   "p",
			WorkflowIDs: []string{"a"},
			IDPolicy:    ImportIDSource,
		}
		mutate(&request)
		return request
	}
	cases := map[string]ImportPackageSelectionRequest{
		"no project":           base(func(r *ImportPackageSelectionRequest) { r.ProjectID = "" }),
		"padded project":       base(func(r *ImportPackageSelectionRequest) { r.ProjectID = " p " }),
		"nothing selected":     base(func(r *ImportPackageSelectionRequest) { r.WorkflowIDs = nil }),
		"empty workflow id":    base(func(r *ImportPackageSelectionRequest) { r.WorkflowIDs = []string{""} }),
		"padded workflow id":   base(func(r *ImportPackageSelectionRequest) { r.WorkflowIDs = []string{"a "} }),
		"duplicate selected":   base(func(r *ImportPackageSelectionRequest) { r.WorkflowIDs = []string{"a", "a"} }),
		"duplicate deleted":    base(func(r *ImportPackageSelectionRequest) { r.DeletedWorkflowIDs = []string{"b", "b"} }),
		"selected and deleted": base(func(r *ImportPackageSelectionRequest) { r.DeletedWorkflowIDs = []string{"a"} }),
		"empty deleted id":     base(func(r *ImportPackageSelectionRequest) { r.DeletedWorkflowIDs = []string{" "} }),
		"bad conflict policy":  base(func(r *ImportPackageSelectionRequest) { r.ConflictPolicy = "sometimes" }),
		"missing id policy":    base(func(r *ImportPackageSelectionRequest) { r.IDPolicy = "" }),
		"bad id policy":        base(func(r *ImportPackageSelectionRequest) { r.IDPolicy = "sometimes" }),
		"bad deletion policy": base(func(r *ImportPackageSelectionRequest) {
			r.DeletedWorkflowIDs = []string{"b"}
			r.OverwriteDeletionPolicy = "sometimes"
		}),
		"deletion without delete": base(func(r *ImportPackageSelectionRequest) { r.OverwriteDeletionPolicy = ImportDeletionArchive }),
	}
	for name, request := range cases {
		if _, err := client.ImportPackageSelection(context.Background(), request, strings.NewReader(packageArchiveBytes), "p.n8np"); err == nil {
			t.Errorf("%s: want a validation error", name)
		}
	}
	if _, err := client.ImportPackageSelection(context.Background(), base(func(*ImportPackageSelectionRequest) {}), nil, "p.n8np"); err == nil {
		t.Error("nil archive: want an error")
	}
	if len(server.requests) != 0 {
		t.Errorf("requests = %d, want 0 before transport", len(server.requests))
	}
}

func TestImportPackageSelectionBlocked(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		check  func(error) bool
	}{
		{http.StatusConflict, `{"message":"overlap","issues":[{"type":"workflow-removal-conflict","workflowId":"a"}]}`, IsImportConflict},
		{http.StatusUnprocessableEntity, `{"message":"denied","issues":[{"type":"workflow-removal-forbidden","workflowId":"b"}]}`, IsImportUnprocessable},
	} {
		server := newCommunityPackageServer(t, packageJSONHandler(tc.status, tc.body))
		_, err := server.client(t).ImportPackageSelection(context.Background(), ImportPackageSelectionRequest{
			ProjectID:          "p",
			WorkflowIDs:        []string{"a"},
			DeletedWorkflowIDs: []string{"b"},
			IDPolicy:           ImportIDNew,
		}, strings.NewReader(packageArchiveBytes), "p.n8np")
		if err == nil || !tc.check(err) {
			t.Fatalf("%d: error = %v, want a blocked error", tc.status, err)
		}
		blocked, _ := AsImportBlocked(err)
		if blocked.Path != N8nPackageImportSelectionPath || len(blocked.Issues) != 1 || !strings.Contains(string(blocked.Issues[0].Raw), "workflowId") {
			t.Errorf("%d: blocked = %+v, want the selection path and the verbatim issue", tc.status, blocked)
		}
		if !strings.Contains(err.Error(), "POST "+N8nPackageImportSelectionPath) {
			t.Errorf("%d: error = %q, want the selection path", tc.status, err.Error())
		}
	}
}

func TestImportPackageSelectionOtherErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		check  func(error) bool
	}{
		{"workflow package", http.StatusBadRequest, `{"message":"import-selection needs a project package"}`, func(err error) bool { return IsStatus(err, http.StatusBadRequest) }},
		{"forbidden", http.StatusForbidden, `{"message":"denied"}`, IsForbidden},
		{"not found", http.StatusNotFound, `{"message":"not found"}`, IsNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newCommunityPackageServer(t, packageJSONHandler(tc.status, tc.body))
			_, err := server.client(t).ImportPackageSelection(context.Background(), ImportPackageSelectionRequest{
				ProjectID:   "p",
				WorkflowIDs: []string{"a"},
				IDPolicy:    ImportIDSource,
			}, strings.NewReader(packageArchiveBytes), "p.n8np")
			if err == nil || !tc.check(err) {
				t.Fatalf("error = %v, want the %d behavior", err, tc.status)
			}
			if !strings.Contains(err.Error(), N8nPackageImportSelectionPath) {
				t.Errorf("error = %q, want the selection path", err.Error())
			}
		})
	}
}

func TestImportPackageSelectionCancellation(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, packageImportResultJSON))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := server.client(t).ImportPackageSelection(ctx, ImportPackageSelectionRequest{
		ProjectID:   "p",
		WorkflowIDs: []string{"a"},
		IDPolicy:    ImportIDSource,
	}, strings.NewReader(packageArchiveBytes), "p.n8np")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestImportPackageCredentialConflictPolicy(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, packageImportResultJSON))
	client := server.client(t)

	for _, policy := range []string{ImportCredentialConflictKeep, ImportCredentialConflictOverwrite, ImportCredentialConflictFail} {
		_, err := client.ImportPackage(context.Background(), ImportPackageRequest{
			ConflictPolicy:     ImportConflictSkip,
			IDPolicy:           ImportIDSource,
			CredentialConflict: policy,
		}, strings.NewReader(packageArchiveBytes), "p.n8np")
		if err != nil {
			t.Fatalf("ImportPackage(%s): %v", policy, err)
		}
		req, raw := server.last(t)
		fields, _, _ := parseMultipartImport(t, req, []byte(raw))
		if fields["credentialConflictPolicy"] != policy {
			t.Errorf("credentialConflictPolicy = %q, want %q", fields["credentialConflictPolicy"], policy)
		}
	}

	_, err := client.ImportPackage(context.Background(), ImportPackageRequest{
		ConflictPolicy: ImportConflictSkip,
		IDPolicy:       ImportIDSource,
	}, strings.NewReader(packageArchiveBytes), "p.n8np")
	if err != nil {
		t.Fatalf("ImportPackage(unset): %v", err)
	}
	req, raw := server.last(t)
	fields, _, _ := parseMultipartImport(t, req, []byte(raw))
	if _, sent := fields["credentialConflictPolicy"]; sent {
		t.Errorf("credentialConflictPolicy = present, want omitted when unset for older instances")
	}

	before := len(server.requests)
	_, err = client.ImportPackage(context.Background(), ImportPackageRequest{
		ConflictPolicy:     ImportConflictSkip,
		IDPolicy:           ImportIDSource,
		CredentialConflict: "replace",
	}, strings.NewReader(packageArchiveBytes), "p.n8np")
	if err == nil || !strings.Contains(err.Error(), "credential-conflict policy") || !strings.Contains(err.Error(), "keep-existing, overwrite, fail") {
		t.Errorf("error = %v, want the unknown policy named with the allowed values", err)
	}
	if len(server.requests) != before {
		t.Errorf("requests = %d, want %d: validation runs before transport", len(server.requests), before)
	}
}

func TestImportPackageResultCredentialsUpdated(t *testing.T) {
	body := `{
  "package":{"sourceN8nVersion":"2.46.4","sourceId":"pkg-3","exportedAt":"2026-11-01T00:00:00.000Z"},
  "workflows":[],"removedWorkflows":[],"removedFolders":[],"folders":[],"projects":[],
  "bindings":{"workflows":{},"credentials":{"c-up":"t-up"}},
  "credentials":{"matched":["c-ok"],"stubbed":[],"seeded":[],"incomplete":[],"updated":["c-up"]},
  "dataTables":{"matched":0,"created":0,"updated":0},
  "variables":{"matched":[],"missing":[],"created":[],"stubbed":[],"updated":[]},
  "tags":{"matched":[],"created":[],"renamed":[],"reconciled":[],"skipped":[]}
}`
	for _, tc := range []struct {
		name string
		body string
		want []string
	}{
		{"present", body, []string{"c-up"}},
		{"absent before 2.46", packageImportResultJSON, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, tc.body))
			result, err := server.client(t).ImportPackageSelection(context.Background(), ImportPackageSelectionRequest{
				ProjectID:   "p",
				WorkflowIDs: []string{"a"},
				IDPolicy:    ImportIDSource,
			}, strings.NewReader(packageArchiveBytes), "p.n8np")
			if err != nil {
				t.Fatalf("ImportPackageSelection: %v", err)
			}
			if diff := cmp.Diff(tc.want, result.Credentials.Updated); diff != "" {
				t.Errorf("credentials.updated mismatch (-want +got):\n%s", diff)
			}
			encoded, err := json.Marshal(result)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			if tc.want != nil && !strings.Contains(string(encoded), `"updated":["c-up"]`) {
				t.Errorf("json = %s, want credentials.updated kept", encoded)
			}
		})
	}
}

func TestImportBlockingIssueDescribe(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		want []string
	}{
		{
			"agent-conflict",
			`{"type":"agent-conflict","kind":"task-id","sourceAgentId":"ag-1","projectId":"p1","sourceTaskId":"task-9","targetIds":["ag-x","ag-y"]}`,
			[]string{"agent-conflict (task-id)", `agent "ag-1"`, `task "task-9"`, `project "p1"`, "ag-x, ag-y"},
		},
		{
			"agent-conflict without task",
			`{"type":"agent-conflict","kind":"existing","sourceAgentId":"ag-1","projectId":"p1","targetIds":["ag-x"]}`,
			[]string{"agent-conflict (existing)", "matches existing agent(s) ag-x"},
		},
		{
			"agent-invalid",
			`{"type":"agent-invalid","sourceAgentId":"ag-2","path":"agents/ag-2.json","message":"missing model"}`,
			[]string{"agent-invalid", `agent "ag-2"`, "agents/ag-2.json", "missing model"},
		},
		{
			"agent-dependency-unresolved",
			`{"type":"agent-dependency-unresolved","sourceAgentId":"ag-3","projectId":"p1","dependencyType":"workflow","referenceId":"wf-7","path":"tools[0]","reason":"inaccessible"}`,
			[]string{"agent-dependency-unresolved", `agent "ag-3"`, `workflow "wf-7"`, "tools[0]", "is inaccessible"},
		},
		{
			"agent-policy-violation",
			`{"type":"agent-policy-violation","sourceAgentId":"ag-4","name":"Helper","violations":[{"kind":"block","checkId":"no-shell","message":"shell tool not allowed","optInAvailable":true},{"kind":"block","checkId":"model","message":"model not allowed"}]}`,
			[]string{"agent-policy-violation", `agent "Helper" (ag-4)`, "no-shell: shell tool not allowed (opt-in available)", "; model: model not allowed"},
		},
		{
			"agent-policy-violation managedBy (n8n 2.50.17)",
			`{"type":"agent-policy-violation","sourceAgentId":"ag-5","name":"Helper","violations":[{"kind":"node-type-deprecated","checkId":"deprecation","message":"node deprecated","managedBy":"n8n"},{"kind":"block","checkId":"no-shell","message":"shell tool not allowed","managedBy":"admin","optInAvailable":true},{"kind":"block","checkId":"future","message":"x","managedBy":"vendor"}]}`,
			[]string{"deprecation: node deprecated (n8n policy)", "no-shell: shell tool not allowed (admin policy, opt-in available)", "future: x (managed by vendor)"},
		},
		{
			"policy-violation",
			`{"type":"policy-violation","sourceWorkflowId":"wf-3","name":"Flow","violations":[{"kind":"node-type-unavailable","checkId":"node-allowlist","message":"node not allowed","subject":"n8n-nodes-base.executeCommand","subjectType":"nodeType","scope":"instance","managedBy":"n8n"}]}`,
			[]string{`policy-violation: workflow "Flow" (wf-3) refused: node-allowlist: node not allowed (n8n policy)`},
		},
		{
			"policy-violation without managedBy",
			`{"type":"policy-violation","sourceWorkflowId":"wf-4","name":"Flow","violations":[{"kind":"block","checkId":"c","message":"m"}]}`,
			[]string{`policy-violation: workflow "Flow" (wf-4) refused: c: m`},
		},
		{
			"workflow-folder-conflict null target",
			`{"type":"workflow-folder-conflict","sourceWorkflowId":"wf-1","existingWorkflowId":"wf-9","existingParentFolderId":"f-old","targetFolderId":null,"name":"Flow"}`,
			[]string{"workflow-folder-conflict", `workflow "Flow" (wf-1)`, `"wf-9"`, `in folder "f-old"`, "targets the project root"},
		},
		{
			"workflow-folder-conflict folder target",
			`{"type":"workflow-folder-conflict","sourceWorkflowId":"wf-1","existingWorkflowId":"wf-9","existingParentFolderId":null,"targetFolderId":"f-new","name":"Flow"}`,
			[]string{"in the project root", `targets folder "f-new"`},
		},
		{
			"credential-policy-violation with target",
			`{"type":"credential-policy-violation","sourceId":"c-1","targetId":"t-1","name":"Slack","credentialType":"slackApi","usedBy":[],"violations":[{"kind":"deny","checkId":"no-update","message":"updates refused"}]}`,
			[]string{"credential-policy-violation", `credential "Slack" (c-1, type slackApi, update of target "t-1")`, "no-update: updates refused"},
		},
		{
			"credential-policy-violation without target",
			`{"type":"credential-policy-violation","sourceId":"c-2","credentialType":"httpBasicAuth","usedBy":[],"violations":[{"kind":"deny","checkId":"type","message":"type not allowed"}]}`,
			[]string{`credential - (c-2, type httpBasicAuth) refused: type: type not allowed`},
		},
		{
			"known variant renders generically",
			`{"type":"workflow-conflict","sourceWorkflowId":"a","existingWorkflowId":"b","name":"Example"}`,
			[]string{`workflow-conflict: existingWorkflowId="b" name="Example" sourceWorkflowId="a"`},
		},
		{
			"unknown variant renders generically",
			`{"type":"future-thing","count":3,"ok":false,"ids":["x","y"],"nested":{"a":1},"gone":null,"usedBy":[{"id":"w"}]}`,
			[]string{`future-thing: count=3 ids="x","y" ok=false`},
		},
		{
			"unknown variant with conflicting field shape",
			`{"type":"future-thing","violations":"not-an-array","name":"N"}`,
			[]string{`future-thing: name="N" violations="not-an-array"`},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var issue ImportBlockingIssue
			if err := json.Unmarshal([]byte(tc.raw), &issue); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			got := issue.Describe()
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("Describe() = %q, want %q", got, want)
				}
			}
			if strings.Contains(got, "null") || strings.Contains(got, "<nil>") || strings.Contains(got, "%!") {
				t.Errorf("Describe() = %q, want no raw null or format noise", got)
			}
			encoded, err := json.Marshal(issue)
			if err != nil || string(encoded) != tc.raw {
				t.Errorf("Marshal = %s (error %v), want the verbatim issue", encoded, err)
			}
		})
	}
}

func TestImportPackageBlockedDecodesNewIssues(t *testing.T) {
	body := `{"message":"import blocked","issues":[
{"type":"agent-conflict","kind":"id","sourceAgentId":"ag-1","projectId":"p1","targetIds":["ag-x"]},
{"type":"workflow-folder-conflict","sourceWorkflowId":"wf-1","existingWorkflowId":"wf-9","existingParentFolderId":null,"targetFolderId":null,"name":"Flow"},
{"type":"credential-policy-violation","sourceId":"c-1","targetId":"t-1","credentialType":"slackApi","usedBy":[],"violations":[{"kind":"deny","checkId":"x","message":"no"}]}]}`
	for _, tc := range []struct {
		status int
		check  func(error) bool
	}{
		{http.StatusConflict, IsImportConflict},
		{http.StatusUnprocessableEntity, IsImportUnprocessable},
	} {
		server := newCommunityPackageServer(t, packageJSONHandler(tc.status, body))
		_, err := server.client(t).ImportPackage(context.Background(), ImportPackageRequest{
			ConflictPolicy:     ImportConflictFail,
			IDPolicy:           ImportIDSource,
			CredentialConflict: ImportCredentialConflictOverwrite,
		}, strings.NewReader(packageArchiveBytes), "p.n8np")
		if !tc.check(err) {
			t.Fatalf("%d: error = %v, want a blocked error", tc.status, err)
		}
		blocked, _ := AsImportBlocked(err)
		if len(blocked.Issues) != 3 {
			t.Fatalf("%d: issues = %d, want 3", tc.status, len(blocked.Issues))
		}
		if got := blocked.Issues[0].TargetIDs; len(got) != 1 || got[0] != "ag-x" {
			t.Errorf("%d: agent-conflict targetIds = %v, want [ag-x]", tc.status, got)
		}
		if blocked.Issues[1].TargetFolderID != nil || blocked.Issues[1].ExistingParentFolderID != nil {
			t.Errorf("%d: workflow-folder-conflict folders = %v, %v, want nil for the project root", tc.status, blocked.Issues[1].TargetFolderID, blocked.Issues[1].ExistingParentFolderID)
		}
		if blocked.Issues[2].TargetID != "t-1" || len(blocked.Issues[2].Violations) != 1 {
			t.Errorf("%d: credential-policy-violation = %+v, want targetId and violations", tc.status, blocked.Issues[2])
		}
		if !strings.Contains(err.Error(), "agent-conflict, workflow-folder-conflict, credential-policy-violation") {
			t.Errorf("%d: error = %q, want the issue types", tc.status, err.Error())
		}
	}
}
