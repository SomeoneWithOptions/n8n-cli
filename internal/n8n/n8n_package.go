// n8n package endpoints (beta).
//
// The whole group is beta: breaking changes may still occur without a major
// version bump. Export streams a gzipped tar archive (.n8np) down; import
// streams one up as multipart form data. Both directions stream: the archive
// is never buffered whole in memory.

package n8n

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"mime/multipart"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// n8n package endpoints.
const (
	N8nPackageExportPath          = "/n8n-packages/export"
	N8nPackageImportPath          = "/n8n-packages/import"
	N8nPackageImportSelectionPath = "/n8n-packages/import-selection"
)

// ExportCountsHeader carries the JSON-serialized per-entity counts of what
// actually ended up in an exported package, e.g.
// {"agents":1,"workflows":2,"folders":1,"credentials":0,"dataTables":0,"variables":0,"tags":0}.
const ExportCountsHeader = "X-N8n-Export-Counts"

// DefaultImportPackageFilename is the multipart filename sent when the caller
// supplies no better name for the archive.
const DefaultImportPackageFilename = "package.n8np"

// Dependency policies for an export: how workflow and agent dependencies
// outside the selection are handled.
const (
	ExportDependencyFail             = "fail"
	ExportDependencyReferenceOnly    = "reference-only"
	ExportDependencyIncludeInPackage = "include-in-package"
)

var exportDependencyPolicies = []string{
	ExportDependencyFail,
	ExportDependencyReferenceOnly,
	ExportDependencyIncludeInPackage,
}

// Version policies for an export: which workflow and agent version travels.
const (
	ExportVersionPublishedStrict   = "published-strict"
	ExportVersionPreferPublished   = "prefer-published"
	ExportVersionIgnoreUnpublished = "ignore-unpublished"
	ExportVersionLatest            = "latest"
)

var exportVersionPolicies = []string{
	ExportVersionPublishedStrict,
	ExportVersionPreferPublished,
	ExportVersionIgnoreUnpublished,
	ExportVersionLatest,
}

// Credential-export policies for an export. Literal credential values never
// travel either way; only n8n expressions may.
const (
	ExportCredentialExpressionValuesOnly = "expression-values-only"
	ExportCredentialNoValues             = "no-values"
)

var exportCredentialPolicies = []string{
	ExportCredentialExpressionValuesOnly,
	ExportCredentialNoValues,
}

// maxExportIDs is the per-list limit the schema declares for agent, workflow,
// folder, and project selections.
const maxExportIDs = 300

// ExportPackageRequest selects what to export. Provide agent, workflow, and/or
// folder IDs to export loose entities, or project IDs to export whole
// projects, but not both groups in the same request. At least one ID must be
// supplied. Pointer booleans distinguish an omitted value (the server default
// applies) from an explicit false; use [Bool] when setting them directly.
type ExportPackageRequest struct {
	AgentIDs               []string `json:"agentIds,omitempty"`
	WorkflowIDs            []string `json:"workflowIds,omitempty"`
	FolderIDs              []string `json:"folderIds,omitempty"`
	ProjectIDs             []string `json:"projectIds,omitempty"`
	IncludeVariableValues  *bool    `json:"includeVariableValues,omitempty"`
	IncludeTags            *bool    `json:"includeTags,omitempty"`
	DependencyPolicy       string   `json:"dependencyPolicy,omitempty"`
	VersionPolicy          string   `json:"versionPolicy,omitempty"`
	CredentialExportPolicy string   `json:"credentialExportPolicy,omitempty"`
	// IncludeArchived adds archived workflows to folder exports and archived
	// workflows and Agents to project exports. n8n 2.49 renamed the field
	// from includeArchivedWorkflows; [Client.ExportPackage] resends the old
	// name when an older instance rejects the new one.
	IncludeArchived *bool `json:"includeArchived,omitempty"`
}

// legacyIncludeArchivedField is the name instances before n8n 2.49 accept
// for [ExportPackageRequest.IncludeArchived].
const legacyIncludeArchivedField = "includeArchivedWorkflows"

// RenamedExportFields maps export fields older instances accepted to the
// names the schema uses now. The body rejects unknown properties, so a
// document still carrying an old name would fail with a 400.
var RenamedExportFields = map[string]string{
	"missingWorkflowDependencyPolicy": "dependencyPolicy",
	"workflowVersionPolicy":           "versionPolicy",
	legacyIncludeArchivedField:        "includeArchived",
}

// Validate rejects an export document the API would reject before transport.
func (r ExportPackageRequest) Validate() error {
	loose := len(r.AgentIDs) > 0 || len(r.WorkflowIDs) > 0 || len(r.FolderIDs) > 0
	if !loose && len(r.ProjectIDs) == 0 {
		return fmt.Errorf("at least one agent, workflow, folder, or project ID is required")
	}
	if loose && len(r.ProjectIDs) > 0 {
		return fmt.Errorf("projectIds cannot be combined with agentIds, workflowIds, or folderIds: export loose agents, workflows, and folders, or whole projects, not both")
	}
	lists := []struct {
		name string
		ids  []string
	}{
		{"agentIds", r.AgentIDs},
		{"workflowIds", r.WorkflowIDs},
		{"folderIds", r.FolderIDs},
		{"projectIds", r.ProjectIDs},
	}
	for _, list := range lists {
		for i, id := range list.ids {
			if strings.TrimSpace(id) == "" {
				return fmt.Errorf("%s[%d] is required and must not be blank", list.name, i)
			}
			if id != strings.TrimSpace(id) {
				return fmt.Errorf("%s[%d] must not start or end with whitespace", list.name, i)
			}
		}
		if len(list.ids) > maxExportIDs {
			return fmt.Errorf("%s holds %d IDs, want at most %d", list.name, len(list.ids), maxExportIDs)
		}
	}
	if r.DependencyPolicy != "" && !slices.Contains(exportDependencyPolicies, r.DependencyPolicy) {
		return fmt.Errorf("unknown dependency policy %q: use %s", r.DependencyPolicy, strings.Join(exportDependencyPolicies, ", "))
	}
	if r.VersionPolicy != "" && !slices.Contains(exportVersionPolicies, r.VersionPolicy) {
		return fmt.Errorf("unknown version policy %q: use %s", r.VersionPolicy, strings.Join(exportVersionPolicies, ", "))
	}
	if r.CredentialExportPolicy != "" && !slices.Contains(exportCredentialPolicies, r.CredentialExportPolicy) {
		return fmt.Errorf("unknown credential-export policy %q: use %s", r.CredentialExportPolicy, strings.Join(exportCredentialPolicies, ", "))
	}
	return nil
}

// ExportPackageResult describes the archive streamed to the caller's writer.
type ExportPackageResult struct {
	// Counts holds the per-entity counts from the X-N8n-Export-Counts response
	// header, e.g. agents, workflows, folders, credentials, dataTables,
	// variables, tags.
	Counts map[string]int `json:"counts"`
	// Filename is the attachment name from Content-Disposition, when sent.
	Filename string `json:"filename,omitempty"`
	// Bytes is how many archive bytes were written.
	Bytes int64 `json:"bytes"`
}

// ExportPackage posts the export selection and streams the resulting gzipped
// tar archive to w. The archive is never buffered whole in memory; counts and
// filename come from the response headers. Exporting reads instance content
// and writes nothing server-side.
func (c *Client) ExportPackage(ctx context.Context, request ExportPackageRequest, w io.Writer) (*ExportPackageResult, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("n8n: export needs a destination to write the archive to")
	}
	if ctx == nil {
		return nil, errors.New("n8n: nil context")
	}
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("n8n: encode export request: %w", err)
	}
	result, err := c.exportPackage(ctx, encoded, w)
	if err == nil || request.IncludeArchived == nil || !predatesIncludeArchivedRename(err) {
		return result, err
	}
	// An instance before n8n 2.49 rejected includeArchived before streaming
	// anything, so w is untouched: send the same selection under the old name.
	c.logger.DebugContext(ctx, "n8n export: resending includeArchived as includeArchivedWorkflows for an instance before n8n 2.49")
	legacy, encodeErr := withLegacyIncludeArchived(encoded)
	if encodeErr != nil {
		return nil, encodeErr
	}
	return c.exportPackage(ctx, legacy, w)
}

// exportPackage sends one encoded export request and streams the archive.
func (c *Client) exportPackage(ctx context.Context, encoded []byte, w io.Writer) (*ExportPackageResult, error) {
	endpoint, err := c.resolve(N8nPackageExportPath, nil)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(encoded))
	if err != nil {
		return nil, fmt.Errorf("n8n: build request: %w", err)
	}
	req.Header.Set("Content-Type", contentTypeJSON)
	req.Header.Set("Accept", "application/gzip")
	req.Header.Set("User-Agent", c.userAgent)
	if c.auth != nil {
		c.auth.Apply(req)
	}

	start := time.Now()
	c.logger.DebugContext(ctx, "n8n request",
		"method", http.MethodPost,
		"url", endpoint.Redacted(),
		"auth", c.AuthType(),
	)
	resp, err := c.http.Do(req)
	if err != nil {
		c.logger.DebugContext(ctx, "n8n request failed",
			"method", http.MethodPost,
			"url", endpoint.Redacted(),
			"duration", time.Since(start),
			"error", err,
		)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, fmt.Errorf("n8n: POST %s: %w", N8nPackageExportPath, ctxErr)
		}
		return nil, fmt.Errorf("n8n: POST %s: %w", N8nPackageExportPath, err)
	}
	defer drainAndClose(resp.Body)

	reqID := requestID(resp.Header)
	c.logger.DebugContext(ctx, "n8n response",
		"method", http.MethodPost,
		"url", endpoint.Redacted(),
		"status", resp.StatusCode,
		"requestID", reqID,
		"duration", time.Since(start),
	)

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		body, truncated, err := readLimited(resp.Body, maxErrorBody)
		if err != nil {
			return nil, fmt.Errorf("n8n: POST %s: read error response: %w", N8nPackageExportPath, err)
		}
		return nil, newAPIError(resp, http.MethodPost, N8nPackageExportPath, body, truncated)
	}

	counts, err := decodeExportCounts(resp.Header.Get(ExportCountsHeader))
	if err != nil {
		return nil, err
	}
	written, err := io.Copy(w, resp.Body)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, fmt.Errorf("n8n: POST %s: %w", N8nPackageExportPath, ctxErr)
		}
		return nil, fmt.Errorf("n8n: POST %s: stream export archive: %w", N8nPackageExportPath, err)
	}
	return &ExportPackageResult{
		Counts:   counts,
		Filename: exportFilename(resp.Header.Get("Content-Disposition")),
		Bytes:    written,
	}, nil
}

// withLegacyIncludeArchived renames includeArchived in an encoded export
// request to the pre-2.49 includeArchivedWorkflows.
func withLegacyIncludeArchived(encoded []byte) ([]byte, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return nil, fmt.Errorf("n8n: encode export request: %w", err)
	}
	if value, ok := fields["includeArchived"]; ok {
		delete(fields, "includeArchived")
		fields[legacyIncludeArchivedField] = value
	}
	legacy, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("n8n: encode export request: %w", err)
	}
	return legacy, nil
}

// predatesIncludeArchivedRename reports the 400 an instance before n8n 2.49
// answers to includeArchived: an unrecognized key naming it. The field is a
// boolean, so a 2.49 instance never rejects it for its value.
func predatesIncludeArchivedRename(err error) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	if !ok || apiErr.StatusCode != http.StatusBadRequest {
		return false
	}
	unrecognized := apiErr.Code == "unrecognized_keys" || strings.Contains(strings.ToLower(apiErr.Message+apiErr.Body), "unrecognized")
	if !unrecognized {
		return false
	}
	return slices.Contains(apiErr.Fields, "includeArchived") || strings.Contains(apiErr.Message+apiErr.Body, "includeArchived")
}

// decodeExportCounts parses the X-N8n-Export-Counts header. An absent header
// yields no counts; a present but malformed one is an error, not silence.
func decodeExportCounts(header string) (map[string]int, error) {
	if strings.TrimSpace(header) == "" {
		return nil, nil
	}
	var counts map[string]int
	if err := json.Unmarshal([]byte(header), &counts); err != nil {
		return nil, fmt.Errorf("n8n: decode %s: %w", ExportCountsHeader, err)
	}
	return counts, nil
}

// exportFilename extracts the attachment filename from Content-Disposition.
// It tolerates an absent or malformed header by reporting no filename.
func exportFilename(header string) string {
	if strings.TrimSpace(header) == "" {
		return ""
	}
	_, params, err := mime.ParseMediaType(header)
	if err != nil {
		return ""
	}
	return params["filename"]
}

// Import conflict and mode values. Every optional mode takes its default when
// omitted; the CLI sends a field only when its flag is set, except IDPolicy,
// which is always sent so the ID behavior is stated rather than inherited from
// a server default (source).
const (
	ImportCredentialMatchIDOnly      = "id-only"
	ImportCredentialMatchNameAndType = "name-and-type"
	ImportCredentialMatchTypeOnly    = "type-only"

	ImportCredentialMissingMustPreexist     = "must-preexist"
	ImportCredentialMissingCreateStub       = "create-stub"
	ImportCredentialMissingCreateWithValues = "create-with-values"

	ImportCredentialConflictKeep      = "keep-existing"
	ImportCredentialConflictOverwrite = "overwrite"
	ImportCredentialConflictFail      = "fail"

	// Conflict policies cover Agents and workflows from n8n 2.47; older
	// instances apply them to workflows only.
	ImportConflictNewVersion = "new-version"
	ImportConflictFail       = "fail"
	ImportConflictSkip       = "skip"

	// ImportIDNew mints fresh IDs. Only instances before n8n 2.47 accept it;
	// 2.47 and later accept only ImportIDSource.
	ImportIDNew    = "new"
	ImportIDSource = "source"

	ImportMissingNodeFail         = "fail"
	ImportMissingNodeImportAnyway = "import-anyway"

	ImportPublishPreserve = "preserve-published-state"
	ImportPublishMatch    = "match-source"
	ImportPublishAll      = "publish-all"
	ImportPublishNone     = "unpublish-all"

	ImportProjectMerge     = "merge"
	ImportProjectFail      = "fail"
	ImportProjectOverwrite = "overwrite"

	ImportFolderMerge     = "merge"
	ImportFolderFail      = "fail"
	ImportFolderOverwrite = "overwrite"

	ImportDeletionArchive    = "archive"
	ImportDeletionHardDelete = "hard-delete"

	ImportDataTableMatchByID = "by-id"

	ImportDataTableMissingCreate       = "create"
	ImportDataTableMissingMustPreexist = "must-preexist"
	ImportDataTableMissingDoNothing    = "do-nothing"

	ImportDataTableSchemaKeepExisting            = "keep-existing"
	ImportDataTableSchemaFail                    = "fail"
	ImportDataTableSchemaOverwrite               = "overwrite"
	ImportDataTableSchemaOverwriteNonDestructive = "overwrite-non-destructive"

	ImportVariableMissingDoNothing     = "do-nothing"
	ImportVariableMissingMustPreexist  = "must-preexist"
	ImportVariableMissingCreateStub    = "create-stub"
	ImportVariableMissingCreateWithVal = "create-with-value"

	ImportVariableConflictKeep      = "keep-existing"
	ImportVariableConflictOverwrite = "overwrite"
	ImportVariableConflictFail      = "fail"

	ImportVariableParentProject = "project"
	ImportVariableParentGlobal  = "global"

	ImportTagMissingCreate    = "create"
	ImportTagMissingDoNothing = "do-nothing"

	ImportTagConflictSkip   = "skip"
	ImportTagConflictFail   = "fail"
	ImportTagConflictRename = "rename"
)

var (
	importCredentialMatchModes   = []string{ImportCredentialMatchIDOnly, ImportCredentialMatchNameAndType, ImportCredentialMatchTypeOnly}
	importCredentialMissingModes = []string{ImportCredentialMissingMustPreexist, ImportCredentialMissingCreateStub, ImportCredentialMissingCreateWithValues}
	importCredentialConflicts    = []string{ImportCredentialConflictKeep, ImportCredentialConflictOverwrite, ImportCredentialConflictFail}
	importConflictPolicies       = []string{ImportConflictNewVersion, ImportConflictFail, ImportConflictSkip}
	importIDPolicies             = []string{ImportIDNew, ImportIDSource}
	importMissingNodeModes       = []string{ImportMissingNodeFail, ImportMissingNodeImportAnyway}
	importPublishPolicies        = []string{ImportPublishPreserve, ImportPublishMatch, ImportPublishAll, ImportPublishNone}
	importProjectConflicts       = []string{ImportProjectMerge, ImportProjectFail, ImportProjectOverwrite}
	importFolderConflicts        = []string{ImportFolderMerge, ImportFolderFail, ImportFolderOverwrite}
	importDeletionPolicies       = []string{ImportDeletionArchive, ImportDeletionHardDelete}
	importDataTableMatchModes    = []string{ImportDataTableMatchByID}
	importDataTableMissingModes  = []string{ImportDataTableMissingCreate, ImportDataTableMissingMustPreexist, ImportDataTableMissingDoNothing}
	importDataTableSchemaModes   = []string{ImportDataTableSchemaKeepExisting, ImportDataTableSchemaFail, ImportDataTableSchemaOverwrite, ImportDataTableSchemaOverwriteNonDestructive}
	importVariableMissingModes   = []string{ImportVariableMissingDoNothing, ImportVariableMissingMustPreexist, ImportVariableMissingCreateStub, ImportVariableMissingCreateWithVal}
	importVariableConflictModes  = []string{ImportVariableConflictKeep, ImportVariableConflictOverwrite, ImportVariableConflictFail}
	importVariableParentModes    = []string{ImportVariableParentProject, ImportVariableParentGlobal}
	importTagMissingModes        = []string{ImportTagMissingCreate, ImportTagMissingDoNothing}
	importTagConflictModes       = []string{ImportTagConflictSkip, ImportTagConflictFail, ImportTagConflictRename}
)

// ImportPackageRequest is the routing and conflict policy for one package
// import. Empty optional fields are omitted so the server default applies,
// except IDPolicy, which is always sent so the ID behavior is explicit
// (the server default is source). Bindings, when set, must be a JSON object;
// only credentials bindings are supported today.
//
// ConflictPolicy, IDPolicy, and PublishingPolicy travel under their n8n 2.47
// names, conflictPolicy, idPolicy, and publishingPolicy, which cover Agents
// and workflows. Older instances name them workflowConflictPolicy,
// workflowIdPolicy, and workflowPublishingPolicy; [Client.ImportPackage]
// resends under those names when the instance asks for them.
type ImportPackageRequest struct {
	ProjectID               string `json:"-"`
	FolderID                string `json:"-"`
	CredentialMatchingMode  string `json:"-"`
	CredentialMissingMode   string `json:"-"`
	CredentialConflict      string `json:"-"` // credentialConflictPolicy; overwrite and fail need credential:update
	Bindings                string `json:"-"`
	ConflictPolicy          string `json:"-"`
	IDPolicy                string `json:"-"`
	MissingNodeTypeMode     string `json:"-"`
	PublishingPolicy        string `json:"-"`
	ProjectConflictPolicy   string `json:"-"`
	FolderConflictPolicy    string `json:"-"`
	OverwriteDeletionPolicy string `json:"-"`
	DataTableMatchingMode   string `json:"-"`
	DataTableMissingMode    string `json:"-"`
	DataTableSchemaConflict string `json:"-"`
	VariableMissingMode     string `json:"-"`
	VariableConflictPolicy  string `json:"-"`
	VariableParentPolicy    string `json:"-"`
	TagMissingMode          string `json:"-"`
	TagConflictPolicy       string `json:"-"`
}

// Validate rejects an import policy the API would reject before transport.
// ConflictPolicy is required; IDPolicy must be explicit.
func (r ImportPackageRequest) Validate() error {
	if strings.TrimSpace(r.ProjectID) != r.ProjectID {
		return fmt.Errorf("project ID must not start or end with whitespace")
	}
	if strings.TrimSpace(r.FolderID) != r.FolderID {
		return fmt.Errorf("folder ID must not start or end with whitespace")
	}
	if !slices.Contains(importConflictPolicies, r.ConflictPolicy) {
		return fmt.Errorf("unknown conflict policy %q: use %s", r.ConflictPolicy, strings.Join(importConflictPolicies, ", "))
	}
	if !slices.Contains(importIDPolicies, r.IDPolicy) {
		return fmt.Errorf("unknown ID policy %q: use %s (new only before n8n 2.47)", r.IDPolicy, strings.Join(importIDPolicies, ", "))
	}
	checks := []struct {
		value   string
		allowed []string
		name    string
	}{
		{r.CredentialMatchingMode, importCredentialMatchModes, "credential-matching mode"},
		{r.CredentialMissingMode, importCredentialMissingModes, "credential-missing mode"},
		{r.CredentialConflict, importCredentialConflicts, "credential-conflict policy"},
		{r.MissingNodeTypeMode, importMissingNodeModes, "missing-node-type mode"},
		{r.PublishingPolicy, importPublishPolicies, "publishing policy"},
		{r.ProjectConflictPolicy, importProjectConflicts, "project-conflict policy"},
		{r.FolderConflictPolicy, importFolderConflicts, "folder-conflict policy"},
		{r.OverwriteDeletionPolicy, importDeletionPolicies, "overwrite-deletion policy"},
		{r.DataTableMatchingMode, importDataTableMatchModes, "data-table-matching mode"},
		{r.DataTableMissingMode, importDataTableMissingModes, "data-table-missing mode"},
		{r.DataTableSchemaConflict, importDataTableSchemaModes, "data-table-schema policy"},
		{r.VariableMissingMode, importVariableMissingModes, "variable-missing mode"},
		{r.VariableConflictPolicy, importVariableConflictModes, "variable-conflict policy"},
		{r.VariableParentPolicy, importVariableParentModes, "variable-parent policy"},
		{r.TagMissingMode, importTagMissingModes, "tag-missing mode"},
		{r.TagConflictPolicy, importTagConflictModes, "tag-conflict policy"},
	}
	for _, check := range checks {
		if check.value != "" && !slices.Contains(check.allowed, check.value) {
			return fmt.Errorf("unknown %s %q: use %s", check.name, check.value, strings.Join(check.allowed, ", "))
		}
	}
	if strings.TrimSpace(r.Bindings) != "" {
		var bindings map[string]any
		if err := json.Unmarshal([]byte(r.Bindings), &bindings); err != nil {
			return fmt.Errorf("bindings must be a JSON object: %w", err)
		}
	}
	return nil
}

// fields renders the policy as multipart form fields under the n8n 2.47
// names. Empty optional fields stay omitted so the server default applies;
// the ID policy is always present.
func (r ImportPackageRequest) fields() map[string]string {
	fields := map[string]string{
		"conflictPolicy": r.ConflictPolicy,
		"idPolicy":       r.IDPolicy,
	}
	set := func(name, value string) {
		if value != "" {
			fields[name] = value
		}
	}
	set("projectId", r.ProjectID)
	set("folderId", r.FolderID)
	set("credentialMatchingMode", r.CredentialMatchingMode)
	set("credentialMissingMode", r.CredentialMissingMode)
	set("credentialConflictPolicy", r.CredentialConflict)
	set("bindings", r.Bindings)
	set("missingNodeTypeMode", r.MissingNodeTypeMode)
	set("publishingPolicy", r.PublishingPolicy)
	set("projectConflictPolicy", r.ProjectConflictPolicy)
	set("folderConflictPolicy", r.FolderConflictPolicy)
	set("overwriteDeletionPolicy", r.OverwriteDeletionPolicy)
	set("dataTableMatchingMode", r.DataTableMatchingMode)
	set("dataTableMissingMode", r.DataTableMissingMode)
	set("dataTableSchemaConflictPolicy", r.DataTableSchemaConflict)
	set("variableMissingMode", r.VariableMissingMode)
	set("variableConflictPolicy", r.VariableConflictPolicy)
	set("variableParentPolicy", r.VariableParentPolicy)
	set("tagMissingMode", r.TagMissingMode)
	set("tagConflictPolicy", r.TagConflictPolicy)
	return fields
}

// ImportPackageSelectionRequest cherry-picks workflows from one source project
// of a project package. The workflows land in the instance project whose ID
// equals ProjectID, created if missing; there is no target-project field.
// Folder, tag, and project policies are fixed by the server.
//
// WorkflowIDs are source IDs within ProjectID and may be empty for a
// delete-only request. DeletedWorkflowIDs are destination IDs in the same
// project, removed per OverwriteDeletionPolicy (server default archive).
// Empty optional policies are omitted so the server default applies, except
// IDPolicy, which is always sent like [ImportPackageRequest].
type ImportPackageSelectionRequest struct {
	ProjectID               string
	WorkflowIDs             []string
	DeletedWorkflowIDs      []string
	ConflictPolicy          string
	IDPolicy                string
	OverwriteDeletionPolicy string
}

// Validate rejects a selection the API would reject before transport. A
// workflow ID named both for import and for deletion is refused: the server
// answers 409 workflow-removal-conflict when a delete matches a selected
// workflow's destination, which under the source ID policy is the same ID.
func (r ImportPackageSelectionRequest) Validate() error {
	if strings.TrimSpace(r.ProjectID) == "" {
		return fmt.Errorf("source project ID is required: pass the project ID as it appears in the package")
	}
	if strings.TrimSpace(r.ProjectID) != r.ProjectID {
		return fmt.Errorf("project ID must not start or end with whitespace")
	}
	if len(r.WorkflowIDs) == 0 && len(r.DeletedWorkflowIDs) == 0 {
		return fmt.Errorf("nothing to import or delete: pass at least one workflow ID to import or to delete")
	}
	selected := map[string]bool{}
	for _, id := range r.WorkflowIDs {
		if err := validateSelectionID("workflow ID", id); err != nil {
			return err
		}
		if selected[id] {
			return fmt.Errorf("workflow ID %q is selected more than once: list each workflow once", id)
		}
		selected[id] = true
	}
	deleted := map[string]bool{}
	for _, id := range r.DeletedWorkflowIDs {
		if err := validateSelectionID("deleted workflow ID", id); err != nil {
			return err
		}
		if deleted[id] {
			return fmt.Errorf("deleted workflow ID %q is listed more than once: list each workflow once", id)
		}
		if selected[id] {
			return fmt.Errorf("workflow ID %q is both selected for import and listed for deletion: a delete must not match a selected workflow, so drop it from one list", id)
		}
		deleted[id] = true
	}
	if r.ConflictPolicy != "" && !slices.Contains(importConflictPolicies, r.ConflictPolicy) {
		return fmt.Errorf("unknown conflict policy %q: use %s", r.ConflictPolicy, strings.Join(importConflictPolicies, ", "))
	}
	if !slices.Contains(importIDPolicies, r.IDPolicy) {
		return fmt.Errorf("unknown ID policy %q: use %s (new only before n8n 2.47)", r.IDPolicy, strings.Join(importIDPolicies, ", "))
	}
	if r.OverwriteDeletionPolicy != "" {
		if !slices.Contains(importDeletionPolicies, r.OverwriteDeletionPolicy) {
			return fmt.Errorf("unknown overwrite-deletion policy %q: use %s", r.OverwriteDeletionPolicy, strings.Join(importDeletionPolicies, ", "))
		}
		if len(r.DeletedWorkflowIDs) == 0 {
			return fmt.Errorf("overwrite-deletion policy %q only applies to deleted workflow IDs: list the workflows to delete or drop the policy", r.OverwriteDeletionPolicy)
		}
	}
	return nil
}

func validateSelectionID(name, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%s must not be empty", name)
	}
	if strings.TrimSpace(id) != id {
		return fmt.Errorf("%s %q must not start or end with whitespace", name, id)
	}
	return nil
}

// fields renders the selection as multipart form fields. The ID lists travel
// as JSON-encoded string arrays; selectedWorkflowIds is always present, as []
// when empty, and deletedWorkflowIds only when it names a workflow.
func (r ImportPackageSelectionRequest) fields() (map[string]string, error) {
	selected, err := json.Marshal(nonNilStrings(r.WorkflowIDs))
	if err != nil {
		return nil, fmt.Errorf("encode selected workflow IDs: %w", err)
	}
	fields := map[string]string{
		"selectedProjectId":   r.ProjectID,
		"selectedWorkflowIds": string(selected),
		"idPolicy":            r.IDPolicy,
	}
	if len(r.DeletedWorkflowIDs) > 0 {
		deleted, err := json.Marshal(r.DeletedWorkflowIDs)
		if err != nil {
			return nil, fmt.Errorf("encode deleted workflow IDs: %w", err)
		}
		fields["deletedWorkflowIds"] = string(deleted)
	}
	if r.ConflictPolicy != "" {
		fields["conflictPolicy"] = r.ConflictPolicy
	}
	if r.OverwriteDeletionPolicy != "" {
		fields["overwriteDeletionPolicy"] = r.OverwriteDeletionPolicy
	}
	return fields, nil
}

// legacyImportFields maps the n8n 2.47 import field names to the names
// instances before 2.47 require. Each generation's schema is strict and
// rejects the other's names.
var legacyImportFields = map[string]string{
	"conflictPolicy":   "workflowConflictPolicy",
	"idPolicy":         "workflowIdPolicy",
	"publishingPolicy": "workflowPublishingPolicy",
}

// withLegacyImportFields returns fields with the 2.47 names renamed to the
// pre-2.47 ones; other fields are copied unchanged.
func withLegacyImportFields(fields map[string]string) map[string]string {
	legacy := make(map[string]string, len(fields))
	for name, value := range fields {
		if old, ok := legacyImportFields[name]; ok {
			name = old
		}
		legacy[name] = value
	}
	return legacy
}

// predatesImportFieldRename reports whether err is the 400 an instance
// before n8n 2.47 answers to the 2.47 field names: it names one of its own
// workflow-prefixed fields as missing or invalid, or rejects a 2.47 name as
// an unrecognized key. A 2.47 instance refusing a value (idPolicy=new) names
// idPolicy without rejecting the key, so it does not match.
func predatesImportFieldRename(err error) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	if !ok || apiErr.StatusCode != http.StatusBadRequest {
		return false
	}
	unrecognized := apiErr.Code == "unrecognized_keys" || strings.Contains(apiErr.Message, "Unrecognized key")
	// The first request never sends a workflow-prefixed name, so a 400 whose
	// text names one comes from an instance that still requires it, whatever
	// validator produced the message.
	for _, old := range legacyImportFields {
		if strings.Contains(apiErr.Message, old) || strings.Contains(apiErr.Body, old) {
			return true
		}
	}
	for _, field := range apiErr.Fields {
		for current, old := range legacyImportFields {
			if field == old || (unrecognized && field == current) {
				return true
			}
		}
	}
	if unrecognized && len(apiErr.Fields) == 0 {
		for current := range legacyImportFields {
			if strings.Contains(apiErr.Message, "'"+current+"'") {
				return true
			}
		}
	}
	return false
}

// ErrImportArchiveNotRewindable means the instance predates n8n 2.47 and
// needs the import resent under the older field names, but the archive came
// from a reader that cannot be read twice, such as a pipe.
var ErrImportArchiveNotRewindable = errors.New("the instance predates n8n 2.47 and needs the import resent with workflowConflictPolicy, workflowIdPolicy, and workflowPublishingPolicy, but the archive reader cannot be rewound")

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

// ImportPackageResult is the import outcome: what was written, removed, and
// how every referenced entity resolved. Names only travel for variables and
// tags; values never travel in the response.
//
// Raw keeps the response verbatim so fields this type does not name yet,
// nested ones included, survive --output json. It is a read model: MarshalJSON
// re-emits Raw when present, so edits to the typed fields are not reflected.
//
// Agents, Counts, and Bindings.Agents arrive from n8n 2.47 and stay empty on
// older instances.
type ImportPackageResult struct {
	Package          ImportedPackage    `json:"package"`
	Agents           []ImportedAgent    `json:"agents"`
	Counts           *ImportCounts      `json:"counts,omitempty"`
	Workflows        []ImportedWorkflow `json:"workflows"`
	RemovedWorkflows []RemovedWorkflow  `json:"removedWorkflows"`
	RemovedFolders   []RemovedFolder    `json:"removedFolders"`
	Folders          []ImportedFolder   `json:"folders"`
	Projects         []ImportedProject  `json:"projects"`
	Bindings         ImportBindings     `json:"bindings"`
	Credentials      ImportCredentials  `json:"credentials"`
	DataTables       ImportDataTables   `json:"dataTables"`
	Variables        ImportVariables    `json:"variables"`
	Tags             ImportTags         `json:"tags"`
	Raw              json.RawMessage    `json:"-"`
}

// UnmarshalJSON decodes the named fields and keeps the verbatim document.
func (r *ImportPackageResult) UnmarshalJSON(data []byte) error {
	type plain ImportPackageResult
	var decoded plain
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*r = ImportPackageResult(decoded)
	r.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// MarshalJSON re-emits the verbatim document when present.
func (r ImportPackageResult) MarshalJSON() ([]byte, error) {
	if len(r.Raw) > 0 {
		return r.Raw, nil
	}
	type plain ImportPackageResult
	return json.Marshal(plain(r))
}

// ImportedPackage identifies the package the result came from. ExportedAt is
// sent only before n8n 2.47.
type ImportedPackage struct {
	SourceN8nVersion string `json:"sourceN8nVersion"`
	SourceID         string `json:"sourceId"`
	ExportedAt       string `json:"exportedAt,omitempty"`
}

// ImportedAgent is one package Agent and what happened to it (n8n 2.47).
// Definition import and publication have separate outcomes: a publication
// failure keeps the imported definition.
type ImportedAgent struct {
	SourceAgentID   string                 `json:"sourceAgentId"`
	LocalID         string                 `json:"localId"`
	Name            string                 `json:"name"`
	ProjectID       string                 `json:"projectId"`
	ActiveVersionID *string                `json:"activeVersionId"`
	Status          string                 `json:"status"`
	Publishing      ImportPublishing       `json:"publishing"`
	Channels        []ImportedAgentChannel `json:"channels"`
}

// Agent channel statuses. setup-required channels need a visit to SetupURL
// before the Agent can use them.
const (
	ImportChannelReused        = "reused"
	ImportChannelSetupRequired = "setup-required"
)

// ImportedAgentChannel is one integration channel of an imported Agent:
// reused as configured, or needing setup (Reason new-channel or
// destination-draft).
type ImportedAgentChannel struct {
	Type     string `json:"type"`
	Status   string `json:"status"`
	Reason   string `json:"reason,omitempty"`
	SetupURL string `json:"setupUrl,omitempty"`
}

// ImportCounts holds the per-entity totals of an import (n8n 2.47).
type ImportCounts struct {
	Agents ImportEntityCounts `json:"agents"`
}

// ImportEntityCounts counts entities by outcome.
type ImportEntityCounts struct {
	Created int `json:"created"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
}

// ImportedWorkflow is one package workflow and what happened to it.
type ImportedWorkflow struct {
	SourceWorkflowID string           `json:"sourceWorkflowId"`
	LocalID          string           `json:"localId"`
	Name             string           `json:"name"`
	ProjectID        string           `json:"projectId"`
	ParentFolderID   *string          `json:"parentFolderId"`
	ActiveVersionID  *string          `json:"activeVersionId"`
	IsArchived       bool             `json:"isArchived"`
	Publishing       ImportPublishing `json:"publishing"`
	Status           string           `json:"status"`
}

// Publishing states and reasons shared by workflows and Agents. A blocked or
// skipped publication names its reason; channel-setup-required (n8n 2.47)
// means an Agent channel needs setup first.
const (
	ImportPublishingPublished   = "published"
	ImportPublishingUnpublished = "unpublished"
	ImportPublishingUnchanged   = "unchanged"
	ImportPublishingBlocked     = "blocked"
	ImportPublishingFailed      = "failed"

	ImportPublishReasonChannelSetupRequired = "channel-setup-required"
)

// ImportPublishing is the outcome of applying the publishing policy to one
// workflow or Agent.
type ImportPublishing struct {
	State                string `json:"state"`
	Error                string `json:"error,omitempty"`
	BlockedReason        string `json:"blockedReason,omitempty"`
	SkippedPublishReason string `json:"skippedPublishReason,omitempty"`
}

// RemovedWorkflow is a target workflow removed by folderConflictPolicy
// overwrite, or listed for deletion in an import selection. Deletion reports what actually happened: a hard-delete that
// could not drop its row yet stays archived.
type RemovedWorkflow struct {
	WorkflowID     string  `json:"workflowId"`
	Name           string  `json:"name"`
	ProjectID      string  `json:"projectId"`
	ParentFolderID *string `json:"parentFolderId"`
	Deletion       string  `json:"deletion"`
}

// RemovedFolder is a target folder removed by folderConflictPolicy overwrite
// once nothing was left inside it.
type RemovedFolder struct {
	FolderID       string  `json:"folderId"`
	Name           string  `json:"name"`
	ProjectID      string  `json:"projectId"`
	ParentFolderID *string `json:"parentFolderId"`
}

// ImportedFolder is one package folder shell.
type ImportedFolder struct {
	SourceFolderID string  `json:"sourceFolderId"`
	LocalID        string  `json:"localId"`
	Name           string  `json:"name"`
	ParentFolderID *string `json:"parentFolderId"`
	Status         string  `json:"status"`
}

// ImportedProject is one package project shell.
type ImportedProject struct {
	SourceProjectID string `json:"sourceProjectId"`
	LocalID         string `json:"localId"`
	Name            string `json:"name"`
	Status          string `json:"status"`
}

// ImportBindings maps source IDs from the package to target IDs on the
// instance, one map per entity type.
//
// Agents is set from n8n 2.47.
type ImportBindings struct {
	Agents      map[string]string `json:"agents,omitempty"`
	Workflows   map[string]string `json:"workflows"`
	Credentials map[string]string `json:"credentials"`
}

// ImportCredentials groups source credential IDs by outcome: matched an
// existing credential, created as an empty stub, created with all source data
// (seeded), created from bundled values the package does not confirm are
// complete, or matched a credential the import changed under
// credentialConflictPolicy overwrite (updated, not also listed as matched).
// Incomplete credentials need input and block publishing of the workflows that
// use them (incomplete-credential). Updated is absent before n8n 2.46 and
// decodes as nil. Target IDs are in [ImportBindings.Credentials].
type ImportCredentials struct {
	Matched    []string `json:"matched"`
	Stubbed    []string `json:"stubbed"`
	Seeded     []string `json:"seeded"`
	Incomplete []string `json:"incomplete"`
	Updated    []string `json:"updated"`
}

// ImportDataTables counts matched, created, and schema-updated data tables.
type ImportDataTables struct {
	Matched int `json:"matched"`
	Created int `json:"created"`
	Updated int `json:"updated"`
}

// ImportVariables holds the referenced variable names by outcome.
type ImportVariables struct {
	Matched []string `json:"matched"`
	Missing []string `json:"missing"`
	Created []string `json:"created"`
	Stubbed []string `json:"stubbed"`
	Updated []string `json:"updated"`
}

// ImportTags holds the referenced tag names by outcome.
type ImportTags struct {
	Matched    []string `json:"matched"`
	Created    []string `json:"created"`
	Renamed    []string `json:"renamed"`
	Reconciled []string `json:"reconciled"`
	Skipped    []string `json:"skipped"`
}

// Import blocking issue types the client renders in detail. Every other type,
// including ones a newer server adds, renders generically from Raw.
const (
	ImportIssueAgentConflict             = "agent-conflict"
	ImportIssueAgentInvalid              = "agent-invalid"
	ImportIssueAgentDependencyUnresolved = "agent-dependency-unresolved"
	ImportIssueAgentPolicyViolation      = "agent-policy-violation"
	ImportIssuePolicyViolation           = "policy-violation"
	ImportIssueWorkflowFolderConflict    = "workflow-folder-conflict"
	ImportIssueCredentialPolicyViolation = "credential-policy-violation"
	ImportIssuePolicyCheckFailed         = "policy-check-failed"
	ImportIssueDataTableUnresolved       = "data-table-unresolved"
)

// ImportBlockingIssue is one reason a 409 or 422 rejected an import. The
// discriminator and the fields of the variants rendered in detail are decoded;
// a field a variant does not carry stays zero. The full document is preserved
// verbatim in Raw so new issue kinds survive without a client change.
//
// TargetFolderID and ExistingParentFolderID are nil for the project root
// (workflow-folder-conflict). TargetID on credential-policy-violation is set
// only when the policy refused an update of a matched credential.
type ImportBlockingIssue struct {
	Type                   string                 `json:"type"`
	Kind                   string                 `json:"kind,omitempty"`
	Name                   string                 `json:"name,omitempty"`
	Message                string                 `json:"message,omitempty"`
	Path                   string                 `json:"path,omitempty"`
	ProjectID              string                 `json:"projectId,omitempty"`
	SourceAgentID          string                 `json:"sourceAgentId,omitempty"`
	SourceTaskID           string                 `json:"sourceTaskId,omitempty"`
	TargetIDs              []string               `json:"targetIds,omitempty"`
	DependencyType         string                 `json:"dependencyType,omitempty"`
	ReferenceID            string                 `json:"referenceId,omitempty"`
	Reason                 string                 `json:"reason,omitempty"`
	SourceWorkflowID       string                 `json:"sourceWorkflowId,omitempty"`
	ExistingWorkflowID     string                 `json:"existingWorkflowId,omitempty"`
	ExistingParentFolderID *string                `json:"existingParentFolderId,omitempty"`
	TargetFolderID         *string                `json:"targetFolderId,omitempty"`
	SourceID               string                 `json:"sourceId,omitempty"`
	TargetID               string                 `json:"targetId,omitempty"`
	CredentialType         string                 `json:"credentialType,omitempty"`
	Violations             []ImportIssueViolation `json:"violations,omitempty"`
	Point                  string                 `json:"point,omitempty"`
	Column                 *ImportIssueColumn     `json:"column,omitempty"`
	Raw                    json.RawMessage        `json:"-"`
}

// ImportIssueColumn names the data-table column a column-id-conflict
// (data-table-unresolved, n8n 2.47) is about.
type ImportIssueColumn struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Who sets the policy behind a violation (managedBy, n8n 2.50.17).
const (
	// PolicyManagedByN8n is a policy n8n itself sets, such as a hardening rule
	// or a deprecation.
	PolicyManagedByN8n = "n8n"
	// PolicyManagedByAdmin is a policy an admin of the instance or project sets.
	PolicyManagedByAdmin = "admin"
)

// ImportIssueViolation is one policy check that refused an agent, workflow, or
// credential in a *-policy-violation issue. ManagedBy is empty on instances
// older than n8n 2.50.17; newer ones may also omit it, which n8n defines as
// "admin".
type ImportIssueViolation struct {
	Kind           string `json:"kind"`
	CheckID        string `json:"checkId"`
	Message        string `json:"message"`
	Subject        string `json:"subject,omitempty"`
	SubjectType    string `json:"subjectType,omitempty"`
	Scope          string `json:"scope,omitempty"`
	ManagedBy      string `json:"managedBy,omitempty"`
	MatchedRuleID  string `json:"matchedRuleId,omitempty"`
	ProjectID      string `json:"projectId,omitempty"`
	OptInAvailable bool   `json:"optInAvailable,omitempty"`
}

// UnmarshalJSON decodes the named fields and keeps the verbatim document. A
// field whose shape differs from the named one (a variant this client does not
// know reusing a name) is left zero rather than failing the whole error.
func (issue *ImportBlockingIssue) UnmarshalJSON(data []byte) error {
	type plain ImportBlockingIssue
	var decoded plain
	if err := json.Unmarshal(data, &decoded); err != nil {
		var typed struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(data, &typed); err != nil {
			return err
		}
		decoded = plain{Type: typed.Type}
	}
	*issue = ImportBlockingIssue(decoded)
	issue.Raw = append([]byte(nil), data...)
	return nil
}

// MarshalJSON re-emits the verbatim document when present.
func (issue ImportBlockingIssue) MarshalJSON() ([]byte, error) {
	if len(issue.Raw) > 0 {
		return issue.Raw, nil
	}
	type plain ImportBlockingIssue
	return json.Marshal(plain(issue))
}

// Describe renders the issue as one human-readable line starting with its
// type. Agent issues, policy-violation, workflow-folder-conflict,
// credential-policy-violation, and policy-check-failed get a sentence;
// data-table-unresolved adds its column; every other type lists its scalar
// fields from Raw as key=value pairs, so unknown types and new fields such as
// reason or kind still read. Violations note who sets the policy (managedBy)
// when the server says so.
func (issue ImportBlockingIssue) Describe() string {
	typ := emptyImportIssueType(issue.Type)
	switch issue.Type {
	case ImportIssueAgentConflict:
		line := fmt.Sprintf("%s (%s): agent %s", typ, dashIfEmpty(issue.Kind), quoteOrDash(issue.SourceAgentID))
		if issue.SourceTaskID != "" {
			line += fmt.Sprintf(" task %q", issue.SourceTaskID)
		}
		return line + fmt.Sprintf(" in project %s matches existing agent(s) %s",
			quoteOrDash(issue.ProjectID), joinOrDash(issue.TargetIDs))
	case ImportIssueAgentInvalid:
		return fmt.Sprintf("%s: agent %s at %s: %s", typ, quoteOrDash(issue.SourceAgentID), dashIfEmpty(issue.Path), dashIfEmpty(issue.Message))
	case ImportIssueAgentDependencyUnresolved:
		return fmt.Sprintf("%s: agent %s in project %s: %s %s at %s is %s", typ,
			quoteOrDash(issue.SourceAgentID), quoteOrDash(issue.ProjectID), dashIfEmpty(issue.DependencyType),
			quoteOrDash(issue.ReferenceID), dashIfEmpty(issue.Path), dashIfEmpty(issue.Reason))
	case ImportIssueAgentPolicyViolation:
		return fmt.Sprintf("%s: agent %s (%s) refused: %s", typ, quoteOrDash(issue.Name), dashIfEmpty(issue.SourceAgentID), describeViolations(issue.Violations))
	case ImportIssuePolicyViolation:
		return fmt.Sprintf("%s: workflow %s (%s) refused: %s", typ, quoteOrDash(issue.Name), dashIfEmpty(issue.SourceWorkflowID), describeViolations(issue.Violations))
	case ImportIssueWorkflowFolderConflict:
		return fmt.Sprintf("%s: workflow %s (%s) matches existing workflow %s in %s, but the import targets %s", typ,
			quoteOrDash(issue.Name), dashIfEmpty(issue.SourceWorkflowID), quoteOrDash(issue.ExistingWorkflowID),
			folderOrRoot(issue.ExistingParentFolderID), folderOrRoot(issue.TargetFolderID))
	case ImportIssueCredentialPolicyViolation:
		line := fmt.Sprintf("%s: credential %s (%s, type %s", typ, quoteOrDash(issue.Name), dashIfEmpty(issue.SourceID), dashIfEmpty(issue.CredentialType))
		if issue.TargetID != "" {
			line += fmt.Sprintf(", update of target %q", issue.TargetID)
		}
		return line + ") refused: " + describeViolations(issue.Violations)
	case ImportIssuePolicyCheckFailed:
		return fmt.Sprintf("%s: the %s policy check could not run, so nothing was written", typ, dashIfEmpty(issue.Point))
	case ImportIssueDataTableUnresolved:
		line := typ + describeScalarFields(issue.Raw)
		if issue.Column != nil {
			line += fmt.Sprintf(" (column %s, id %s)", quoteOrDash(issue.Column.Name), quoteOrDash(issue.Column.ID))
		}
		return line
	}
	return typ + describeScalarFields(issue.Raw)
}

func describeViolations(violations []ImportIssueViolation) string {
	if len(violations) == 0 {
		return "-"
	}
	parts := make([]string, 0, len(violations))
	for _, violation := range violations {
		part := dashIfEmpty(violation.CheckID) + ": " + dashIfEmpty(violation.Message)
		notes := []string{}
		switch violation.ManagedBy {
		case "":
		case PolicyManagedByN8n:
			notes = append(notes, "n8n policy")
		case PolicyManagedByAdmin:
			notes = append(notes, "admin policy")
		default:
			notes = append(notes, "managed by "+violation.ManagedBy)
		}
		if violation.OptInAvailable {
			notes = append(notes, "opt-in available")
		}
		if len(notes) > 0 {
			part += " (" + strings.Join(notes, ", ") + ")"
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, "; ")
}

// describeScalarFields renders the string, number, and boolean fields of an
// issue document, plus arrays of those, as sorted key=value pairs. Nulls,
// nested objects, and arrays of objects are left out.
func describeScalarFields(raw json.RawMessage) string {
	var fields map[string]any
	if len(raw) == 0 || json.Unmarshal(raw, &fields) != nil {
		return ""
	}
	parts := []string{}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if key == "type" {
			continue
		}
		if value, ok := scalarText(fields[key]); ok {
			parts = append(parts, key+"="+value)
			continue
		}
		list, ok := fields[key].([]any)
		if !ok || len(list) == 0 {
			continue
		}
		items := make([]string, 0, len(list))
		for _, item := range list {
			text, ok := scalarText(item)
			if !ok {
				items = nil
				break
			}
			items = append(items, text)
		}
		if items != nil {
			parts = append(parts, key+"="+strings.Join(items, ","))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return ": " + strings.Join(parts, " ")
}

func scalarText(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return strconv.Quote(v), true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case bool:
		return strconv.FormatBool(v), true
	}
	return "", false
}

func folderOrRoot(id *string) string {
	if id == nil || *id == "" {
		return "the project root"
	}
	return fmt.Sprintf("folder %q", *id)
}

func quoteOrDash(value string) string {
	if value == "" {
		return "-"
	}
	return strconv.Quote(value)
}

func dashIfEmpty(value string) string {
	if value == "" {
		return "-"
	}
	return value
}

func joinOrDash(values []string) string {
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, ", ")
}

// ImportBlockedError is a 409 (conflict) or 422 (unprocessable) import
// rejection with its issues preserved. The import wrote nothing when the
// missing-node-type, fail-policy, or validation path rejected it; a 409 from
// an overwrite race may have written content before failing.
type ImportBlockedError struct {
	StatusCode int                   `json:"-"`
	Status     string                `json:"-"`
	Method     string                `json:"-"`
	Path       string                `json:"-"`
	RequestID  string                `json:"-"`
	Message    string                `json:"message"`
	Issues     []ImportBlockingIssue `json:"issues"`
}

func (e *ImportBlockedError) Error() string {
	var b strings.Builder
	if e.Method != "" && e.Path != "" {
		fmt.Fprintf(&b, "%s %s: ", e.Method, e.Path)
	}
	if e.Status != "" {
		b.WriteString(e.Status)
	} else {
		fmt.Fprintf(&b, "HTTP %d", e.StatusCode)
	}
	if e.Message != "" {
		b.WriteString(": ")
		b.WriteString(e.Message)
	}
	if len(e.Issues) > 0 {
		types := make([]string, 0, len(e.Issues))
		for _, issue := range e.Issues {
			types = append(types, emptyImportIssueType(issue.Type))
		}
		fmt.Fprintf(&b, " (%d issue(s): %s)", len(e.Issues), strings.Join(types, ", "))
	}
	if e.RequestID != "" {
		b.WriteString(" (request id ")
		b.WriteString(e.RequestID)
		b.WriteString(")")
	}
	return b.String()
}

func emptyImportIssueType(t string) string {
	if t == "" {
		return "unknown"
	}
	return t
}

// AsImportBlocked reports whether err is an [*ImportBlockedError].
func AsImportBlocked(err error) (*ImportBlockedError, bool) {
	if err == nil {
		return nil, false
	}
	if blocked, ok := errors.AsType[*ImportBlockedError](err); ok {
		return blocked, true
	}
	return nil, false
}

// IsImportConflict reports a 409: the import was blocked by at least one
// conflict among the issues.
func IsImportConflict(err error) bool {
	blocked, ok := AsImportBlocked(err)
	return ok && blocked.StatusCode == http.StatusConflict
}

// IsImportUnprocessable reports a 422: the import was blocked by
// non-conflict issues only, such as unresolved credentials or variables.
func IsImportUnprocessable(err error) bool {
	blocked, ok := AsImportBlocked(err)
	return ok && blocked.StatusCode == http.StatusUnprocessableEntity
}

// ImportPackage streams a gzip-compressed tar package (.n8np) to the instance
// with its routing and conflict policy. The archive streams through a pipe
// and is never buffered whole in memory. The caller confirms first: imports
// may publish, archive, hard-delete workflows and executions, create
// credential stubs, and overwrite folders, tags, variables, or tables.
//
// opts accepts [IdempotencyKey]. With a key the multipart boundary is derived
// from it, so a retry with the same key, archive and filename sends the same
// bytes, which the server requires to replay the first result.
//
// The policy travels under the n8n 2.47 field names. An instance before 2.47
// rejects them with a 400 before writing anything; the import is then sent
// once more under the older names, which needs packageData to be an
// [io.Seeker] (a file). Otherwise the error wraps
// [ErrImportArchiveNotRewindable].
func (c *Client) ImportPackage(ctx context.Context, request ImportPackageRequest, packageData io.Reader, filename string, opts ...CallOption) (*ImportPackageResult, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}
	return c.postPackageImportCompat(ctx, N8nPackageImportPath, request.fields(), packageData, filename, opts)
}

// ImportPackageSelection cherry-picks workflows from one source project of a
// project package into the instance project with the same ID, created if
// missing. It never removes a workflow the selection omits; it deletes only
// request.DeletedWorkflowIDs. The archive streams like [Client.ImportPackage]
// and the result has the same shape. The caller confirms first. opts accepts
// [IdempotencyKey], with the same boundary rule as [Client.ImportPackage], and
// older instances get the same field-name fallback.
func (c *Client) ImportPackageSelection(ctx context.Context, request ImportPackageSelectionRequest, packageData io.Reader, filename string, opts ...CallOption) (*ImportPackageResult, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}
	fields, err := request.fields()
	if err != nil {
		return nil, err
	}
	return c.postPackageImportCompat(ctx, N8nPackageImportSelectionPath, fields, packageData, filename, opts)
}

// postPackageImportCompat sends the import under the n8n 2.47 field names
// and, when the instance turns out to predate them, rewinds the archive and
// sends it once more under the older names. The 400 comes from body
// validation, before any write, and a failed request releases its
// idempotency key, so resending with the same key is safe.
func (c *Client) postPackageImportCompat(ctx context.Context, path string, fields map[string]string, packageData io.Reader, filename string, opts []CallOption) (*ImportPackageResult, error) {
	seeker, start, rewindable := rewindPoint(packageData)
	result, err := c.postPackageImport(ctx, path, fields, packageData, filename, opts)
	if err == nil || !predatesImportFieldRename(err) {
		return result, err
	}
	if !rewindable {
		return nil, fmt.Errorf("n8n: POST %s: %w: %w", path, ErrImportArchiveNotRewindable, err)
	}
	if _, seekErr := seeker.Seek(start, io.SeekStart); seekErr != nil {
		return nil, fmt.Errorf("n8n: POST %s: %w: rewind: %w: %w", path, ErrImportArchiveNotRewindable, seekErr, err)
	}
	if ctx != nil {
		c.logger.DebugContext(ctx, "n8n import resent with pre-2.47 field names", "path", path, "first", err)
	}
	return c.postPackageImport(ctx, path, withLegacyImportFields(fields), packageData, filename, opts)
}

// rewindPoint records where a seekable reader stands so it can be read again.
// A pipe implements io.Seeker but fails to seek, so it is not rewindable.
func rewindPoint(r io.Reader) (io.Seeker, int64, bool) {
	seeker, ok := r.(io.Seeker)
	if !ok {
		return nil, 0, false
	}
	offset, err := seeker.Seek(0, io.SeekCurrent)
	if err != nil {
		return nil, 0, false
	}
	return seeker, offset, true
}

// postPackageImport streams fields and the archive to an import endpoint and
// decodes the shared import result. A 409 or 422 becomes an
// [*ImportBlockedError] naming path, except an idempotency refusal, which
// stays an [*APIError].
func (c *Client) postPackageImport(ctx context.Context, path string, fields map[string]string, packageData io.Reader, filename string, opts []CallOption) (*ImportPackageResult, error) {
	if packageData == nil {
		return nil, fmt.Errorf("package archive is required: pass the .n8np bytes")
	}
	var call Request
	applyCallOptions(&call, opts)
	if call.IdempotencyKey != "" {
		if err := ValidateIdempotencyKey(call.IdempotencyKey); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(filename) == "" {
		filename = DefaultImportPackageFilename
	}
	if ctx == nil {
		return nil, errors.New("n8n: nil context")
	}
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	importEndpoint, err := c.resolve(path, nil)
	if err != nil {
		return nil, err
	}

	boundary := ""
	if call.IdempotencyKey != "" {
		boundary = idempotentBoundary(call.IdempotencyKey)
	}
	body, contentType, done, err := multipartImportBody(fields, packageData, filename, boundary)
	if err != nil {
		return nil, err
	}
	// The writer goroutine reads packageData until the server stops reading.
	// Closing the pipe stops it, and waiting for it means the archive is no
	// longer read once this returns, so a caller may rewind it.
	defer func() {
		_ = body.Close()
		<-done
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, importEndpoint.String(), body)
	if err != nil {
		return nil, fmt.Errorf("n8n: build request: %w", err)
	}
	req.Header.Set("Content-Type", contentType)
	if call.IdempotencyKey != "" {
		req.Header.Set(IdempotencyKeyHeader, call.IdempotencyKey)
	}
	req.Header.Set("Accept", contentTypeJSON)
	req.Header.Set("User-Agent", c.userAgent)
	if c.auth != nil {
		c.auth.Apply(req)
	}

	start := time.Now()
	c.logger.DebugContext(ctx, "n8n request",
		"method", http.MethodPost,
		"url", importEndpoint.Redacted(),
		"auth", c.AuthType(),
	)
	resp, err := c.http.Do(req)
	if err != nil {
		c.logger.DebugContext(ctx, "n8n request failed",
			"method", http.MethodPost,
			"url", importEndpoint.Redacted(),
			"duration", time.Since(start),
			"error", err,
		)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, fmt.Errorf("n8n: POST %s: %w", path, ctxErr)
		}
		return nil, fmt.Errorf("n8n: POST %s: %w", path, err)
	}
	defer drainAndClose(resp.Body)

	c.logger.DebugContext(ctx, "n8n response",
		"method", http.MethodPost,
		"url", importEndpoint.Redacted(),
		"status", resp.StatusCode,
		"requestID", requestID(resp.Header),
		"duration", time.Since(start),
	)

	if resp.StatusCode == http.StatusConflict || resp.StatusCode == http.StatusUnprocessableEntity {
		raw, truncated, err := readLimited(resp.Body, maxErrorBody)
		if err != nil {
			return nil, fmt.Errorf("n8n: POST %s: read error response: %w", path, err)
		}
		if isIdempotencyRefusalBody(raw) {
			return nil, newAPIError(resp, http.MethodPost, path, raw, truncated)
		}
		return nil, newImportBlockedError(resp, path, raw)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		raw, truncated, err := readLimited(resp.Body, maxErrorBody)
		if err != nil {
			return nil, fmt.Errorf("n8n: POST %s: read error response: %w", path, err)
		}
		return nil, newAPIError(resp, http.MethodPost, path, raw, truncated)
	}

	var result ImportPackageResult
	if err := decodeBody(resp, &result); err != nil {
		return nil, fmt.Errorf("n8n: POST %s: %w", path, err)
	}
	return &result, nil
}

// multipartImportBody streams the policy fields and the archive through a
// pipe: the writer side runs in a goroutine, so the HTTP transport reads
// while the archive streams without an intermediate buffer. An empty boundary
// keeps the random one multipart picks. done closes once the writer has
// stopped reading packageData.
func multipartImportBody(fields map[string]string, packageData io.Reader, filename, boundary string) (io.ReadCloser, string, <-chan struct{}, error) {
	reader, writer := io.Pipe()
	multipartWriter := multipart.NewWriter(writer)
	if boundary != "" {
		if err := multipartWriter.SetBoundary(boundary); err != nil {
			_ = writer.Close()
			return nil, "", nil, fmt.Errorf("n8n: multipart boundary: %w", err)
		}
	}
	contentType := multipartWriter.FormDataContentType()
	done := make(chan struct{})
	go func() {
		defer close(done)
		err := writeMultipartImport(multipartWriter, fields, packageData, filename)
		_ = writer.CloseWithError(err)
	}()
	return reader, contentType, done, nil
}

func writeMultipartImport(multipartWriter *multipart.Writer, fields map[string]string, packageData io.Reader, filename string) error {
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		if err := multipartWriter.WriteField(name, fields[name]); err != nil {
			_ = multipartWriter.Close()
			return fmt.Errorf("write import field %s: %w", name, err)
		}
	}
	part, err := multipartWriter.CreateFormFile("package", filename)
	if err != nil {
		_ = multipartWriter.Close()
		return fmt.Errorf("write import package: %w", err)
	}
	if _, err := io.Copy(part, packageData); err != nil {
		_ = multipartWriter.Close()
		return fmt.Errorf("stream import package: %w", err)
	}
	if err := multipartWriter.Close(); err != nil {
		return fmt.Errorf("finish import package: %w", err)
	}
	return nil
}

// newImportBlockedError decodes a 409 or 422 body from the import endpoint at
// path, preserving every issue. A body that does not decode still yields the
// status and request ID.
func newImportBlockedError(resp *http.Response, path string, raw []byte) *ImportBlockedError {
	blocked := &ImportBlockedError{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Method:     http.MethodPost,
		Path:       path,
		RequestID:  requestID(resp.Header),
	}
	var decoded struct {
		Message string                `json:"message"`
		Issues  []ImportBlockingIssue `json:"issues"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		blocked.Message = truncateText(strings.TrimSpace(string(raw)), 512)
		return blocked
	}
	blocked.Message = decoded.Message
	blocked.Issues = decoded.Issues
	if blocked.Message == "" && len(blocked.Issues) == 0 {
		blocked.Message = truncateText(strings.TrimSpace(string(raw)), 512)
	}
	return blocked
}
