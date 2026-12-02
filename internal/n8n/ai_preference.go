package n8n

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// AIPreferencesPath is the collection endpoint for AI preferences (n8n 2.50
// and later).
const AIPreferencesPath = "/ai-preferences"

// AI preference scopes: a preference belongs to one user, one project, or the
// whole instance.
const (
	AIPreferenceScopeUser     = "user"
	AIPreferenceScopeProject  = "project"
	AIPreferenceScopeInstance = "instance"
)

// AIPreferenceScopes lists the scope values the API accepts.
var AIPreferenceScopes = []string{AIPreferenceScopeUser, AIPreferenceScopeProject, AIPreferenceScopeInstance}

const (
	// maxAIPreferenceListLimit is the largest page size the list accepts.
	maxAIPreferenceListLimit = 250
	// MaxAIPreferenceContent is the longest preference text, in characters.
	MaxAIPreferenceContent = 2000
	// MaxAIPreferencesPerScope is how many preferences one scope holds.
	MaxAIPreferencesPerScope = 50
	maxAIPreferenceProjectID = 36
)

var aiPreferenceUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// AIPreference is one instruction the n8n AI features follow, as the API
// returns it. UserID is set for a user preference, ProjectID for a project
// preference; both are null for an instance preference. Source names where
// it was written: ui, aia, mcp, or api.
//
// Raw keeps the response verbatim so --output json never drops a field this
// type does not name; MarshalJSON re-emits it when present.
type AIPreference struct {
	ID        string          `json:"id"`
	Content   string          `json:"content"`
	Scope     string          `json:"scope"`
	UserID    *string         `json:"userId"`
	ProjectID *string         `json:"projectId"`
	Source    string          `json:"source"`
	CreatedAt string          `json:"createdAt"`
	UpdatedAt string          `json:"updatedAt"`
	Raw       json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the named fields and keeps the verbatim document.
func (p *AIPreference) UnmarshalJSON(data []byte) error {
	type plain AIPreference
	var decoded plain
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*p = AIPreference(decoded)
	p.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// MarshalJSON re-emits the verbatim document when present.
func (p AIPreference) MarshalJSON() ([]byte, error) {
	if len(p.Raw) > 0 {
		return p.Raw, nil
	}
	type plain AIPreference
	return json.Marshal(plain(p))
}

// Request returns the writable body of the preference: what the update
// endpoint takes to keep it unchanged.
func (p AIPreference) Request() AIPreferenceRequest {
	return AIPreferenceRequest{Content: p.Content, Scope: p.Scope, ProjectID: p.ProjectID, UserID: p.UserID}
}

// AIPreferenceListOptions pages the list and filters it by scope and project.
type AIPreferenceListOptions struct {
	ListOptions
	Scope     string
	ProjectID string
}

// Validate rejects page sizes and filters the API would reject.
func (o AIPreferenceListOptions) Validate() error {
	if err := o.ListOptions.Validate(); err != nil {
		return err
	}
	if o.Limit > maxAIPreferenceListLimit {
		return fmt.Errorf("limit must not exceed %d, got %d", maxAIPreferenceListLimit, o.Limit)
	}
	if o.Scope != "" {
		if err := validateAIPreferenceScope(o.Scope); err != nil {
			return err
		}
	}
	if o.ProjectID != "" {
		if err := validateAIPreferenceProjectID(o.ProjectID); err != nil {
			return err
		}
	}
	return nil
}

// Apply encodes the page and the filters.
func (o AIPreferenceListOptions) Apply(q url.Values) url.Values {
	q = o.ListOptions.Apply(q)
	if o.Scope != "" {
		q.Set("scope", o.Scope)
	}
	if o.ProjectID != "" {
		q.Set("projectId", o.ProjectID)
	}
	return q
}

// AIPreferenceRequest is the create and update body. The schema rejects
// unknown properties, so it carries the writable fields only. A project
// preference names its project in ProjectID; a user preference may name its
// user in UserID (create defaults to the caller). Update replaces the whole
// preference, and a new scope moves it.
type AIPreferenceRequest struct {
	Content   string  `json:"content"`
	Scope     string  `json:"scope"`
	ProjectID *string `json:"projectId,omitempty"`
	UserID    *string `json:"userId,omitempty"`
}

// AIPreferenceReadOnlyFields are the fields 'ai-preference get' returns that
// create and update do not accept. A document built from a get response must
// drop them.
var AIPreferenceReadOnlyFields = []string{"id", "source", "createdAt", "updatedAt"}

// ValidateFields checks each field that is set on its own: content length,
// the scope value, and the project and user ID formats. It lets a partial
// update be checked before the current preference is read.
func (r AIPreferenceRequest) ValidateFields() error {
	if r.Content != "" && strings.TrimSpace(r.Content) == "" {
		return fmt.Errorf("AI preference content must not be blank: pass the instruction text")
	}
	if n := utf8.RuneCountInString(r.Content); n > MaxAIPreferenceContent {
		return fmt.Errorf("AI preference content has %d characters, at most %d are allowed: shorten it", n, MaxAIPreferenceContent)
	}
	if r.Scope != "" {
		if err := validateAIPreferenceScope(r.Scope); err != nil {
			return err
		}
	}
	if projectID := derefText(r.ProjectID); projectID != "" {
		if err := validateAIPreferenceProjectID(projectID); err != nil {
			return err
		}
	}
	if userID := derefText(r.UserID); userID != "" && !aiPreferenceUUID.MatchString(userID) {
		return fmt.Errorf("AI preference user ID %q must be a UUID: find it with 'n8n user list'", userID)
	}
	return nil
}

// Validate rejects a body the API would reject: content and scope are
// required, and the project and user IDs must fit the scope.
func (r AIPreferenceRequest) Validate() error {
	if err := r.ValidateFields(); err != nil {
		return err
	}
	if r.Content == "" {
		return fmt.Errorf("AI preference content is required: pass --content or set content in --input")
	}
	if r.Scope == "" {
		return fmt.Errorf("AI preference scope is required: pass --scope user, project, or instance")
	}
	projectID, userID := derefText(r.ProjectID), derefText(r.UserID)
	switch r.Scope {
	case AIPreferenceScopeProject:
		if projectID == "" {
			return fmt.Errorf("a project AI preference needs its project: pass --project-id ('n8n project list' finds it)")
		}
		if userID != "" {
			return fmt.Errorf("a project AI preference has no user: drop --user-id")
		}
	case AIPreferenceScopeUser:
		if projectID != "" {
			return fmt.Errorf("a user AI preference has no project: drop --project-id, or use --scope project")
		}
	case AIPreferenceScopeInstance:
		if projectID != "" || userID != "" {
			return fmt.Errorf("an instance AI preference has no project or user: drop --project-id and --user-id")
		}
	}
	return nil
}

// ListAIPreferences returns one cursor page of the AI preferences the caller
// can read.
func (c *Client) ListAIPreferences(ctx context.Context, opts AIPreferenceListOptions) (Page[AIPreference], error) {
	page := Page[AIPreference]{Data: []AIPreference{}}
	if err := opts.Validate(); err != nil {
		return page, err
	}
	_, err := c.Do(ctx, Request{Path: AIPreferencesPath, Query: opts.Apply(nil)}, &page)
	if page.Data == nil {
		page.Data = []AIPreference{}
	}
	return page, err
}

// GetAIPreference returns one AI preference.
func (c *Client) GetAIPreference(ctx context.Context, id string) (*AIPreference, error) {
	if err := ValidateAIPreferenceID(id); err != nil {
		return nil, err
	}
	var preference AIPreference
	if _, err := c.Do(ctx, Request{Path: PathJoin("ai-preferences", id)}, &preference); err != nil {
		return nil, err
	}
	return &preference, nil
}

// CreateAIPreference creates an AI preference. opts accepts [IdempotencyKey].
func (c *Client) CreateAIPreference(ctx context.Context, request AIPreferenceRequest, opts ...CallOption) (*AIPreference, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}
	var created AIPreference
	req := Request{Method: http.MethodPost, Path: AIPreferencesPath, Body: request}
	applyCallOptions(&req, opts)
	if _, err := c.Do(ctx, req, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// UpdateAIPreference replaces an AI preference with the full body. A new
// scope moves the preference.
func (c *Client) UpdateAIPreference(ctx context.Context, id string, request AIPreferenceRequest) (*AIPreference, error) {
	if err := ValidateAIPreferenceID(id); err != nil {
		return nil, err
	}
	if err := request.Validate(); err != nil {
		return nil, err
	}
	var updated AIPreference
	if _, err := c.Do(ctx, Request{Method: http.MethodPut, Path: PathJoin("ai-preferences", id), Body: request}, &updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteAIPreference deletes an AI preference. The API answers 204 with no
// body.
func (c *Client) DeleteAIPreference(ctx context.Context, id string) error {
	if err := ValidateAIPreferenceID(id); err != nil {
		return err
	}
	_, err := c.Do(ctx, Request{Method: http.MethodDelete, Path: PathJoin("ai-preferences", id)}, nil)
	return err
}

// ValidateAIPreferenceID rejects an ID that is not a UUID, as the route
// requires, before transport.
func ValidateAIPreferenceID(id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("AI preference ID is required: find it with 'n8n ai-preference list'")
	}
	if !aiPreferenceUUID.MatchString(id) {
		return fmt.Errorf("AI preference ID %q must be a UUID: find it with 'n8n ai-preference list'", id)
	}
	return nil
}

func validateAIPreferenceScope(scope string) error {
	if slices.Contains(AIPreferenceScopes, scope) {
		return nil
	}
	return fmt.Errorf("AI preference scope must be user, project, or instance, got %q", scope)
}

func validateAIPreferenceProjectID(id string) error {
	if strings.TrimSpace(id) != id || id == "" {
		return fmt.Errorf("AI preference project ID must not be empty or start or end with whitespace")
	}
	if utf8.RuneCountInString(id) > maxAIPreferenceProjectID {
		return fmt.Errorf("AI preference project ID must contain at most %d characters", maxAIPreferenceProjectID)
	}
	return nil
}

func derefText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
