package integration_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/SomeoneWithOptions/n8n-cli/internal/n8n"
	"github.com/SomeoneWithOptions/n8n-cli/test/integration"
)

// skipUnlessAIPreferences skips on instances before n8n 2.50 and on
// credentials without the aiPreference scopes.
func skipUnlessAIPreferences(t *testing.T, err error) {
	t.Helper()
	if n8n.IsNotFound(err) || n8n.IsForbidden(err) {
		t.Skipf("AI preferences unavailable to the integration credential: %v", err)
	}
}

// TestListAIPreferences is read-only.
func TestListAIPreferences(t *testing.T) {
	instance := integration.Require(t)
	page, err := instance.Client(t).ListAIPreferences(context.Background(), n8n.AIPreferenceListOptions{ListOptions: n8n.ListOptions{Limit: 10}})
	skipUnlessAIPreferences(t, err)
	if err != nil {
		t.Fatalf("ListAIPreferences: %v", err)
	}
	for _, p := range page.Data {
		if p.ID == "" || p.Scope == "" {
			t.Errorf("preference is missing its ID or scope: %+v", p)
		}
	}
}

// TestAIPreferenceLifecycle creates a user preference for the caller whose
// text starts with [integration.ResourcePrefix], reads it back, updates it,
// and deletes it. It touches only the preference it created.
func TestAIPreferenceLifecycle(t *testing.T) {
	instance := integration.RequireDestructive(t)
	client := instance.Client(t)
	ctx := context.Background()
	content := fmt.Sprintf("%spreference-%d: answer briefly", integration.ResourcePrefix, time.Now().UnixNano())

	created, err := client.CreateAIPreference(ctx, n8n.AIPreferenceRequest{Content: content, Scope: n8n.AIPreferenceScopeUser})
	skipUnlessAIPreferences(t, err)
	if err != nil {
		t.Fatalf("CreateAIPreference: %v", err)
	}
	deleted := false
	t.Cleanup(func() {
		if deleted {
			return
		}
		if err := client.DeleteAIPreference(context.Background(), created.ID); err != nil {
			t.Errorf("cleanup DeleteAIPreference(%q): %v", created.ID, err)
		}
	})
	if created.ID == "" || created.Content != content || created.Scope != n8n.AIPreferenceScopeUser {
		t.Fatalf("created = %+v, want content %q in scope user", created, content)
	}
	got, err := client.GetAIPreference(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetAIPreference: %v", err)
	}
	if got.ID != created.ID || got.Content != content {
		t.Errorf("fetched = %+v, want %+v", got, created)
	}
	request := got.Request()
	request.Content = content + " (edited)"
	updated, err := client.UpdateAIPreference(ctx, created.ID, request)
	if err != nil {
		t.Fatalf("UpdateAIPreference: %v", err)
	}
	if updated.Content != request.Content {
		t.Errorf("updated content = %q, want %q", updated.Content, request.Content)
	}
	if err := client.DeleteAIPreference(ctx, created.ID); err != nil {
		t.Fatalf("DeleteAIPreference: %v", err)
	}
	deleted = true
	if _, err := client.GetAIPreference(ctx, created.ID); !n8n.IsNotFound(err) {
		t.Errorf("GetAIPreference after delete: err = %v, want 404", err)
	}
}
