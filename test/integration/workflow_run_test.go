package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/SomeoneWithOptions/n8n-cli/internal/n8n"
	"github.com/SomeoneWithOptions/n8n-cli/test/integration"
)

// TestRunWorkflow creates a prefixed workflow of a manual trigger and a No
// Operation node, runs it up to the No Operation node, and deletes the
// execution and the workflow it created. Nothing in it reaches outside the
// instance. Only n8n 2.50.0 to 2.50.12 serve workflow runs; other versions
// answer 404 and the test skips.
func TestRunWorkflow(t *testing.T) {
	instance := integration.RequireDestructive(t)
	client := instance.Client(t)
	ctx := context.Background()
	name := fmt.Sprintf("%sworkflow-run-%d", integration.ResourcePrefix, time.Now().UnixNano())

	doc := n8n.WorkflowDocument{
		"settings": json.RawMessage(`{"executionOrder":"v1"}`),
		"nodes": json.RawMessage(`[
			{"id":"33333333-3333-4333-8333-333333333333","name":"Start","type":"n8n-nodes-base.manualTrigger","typeVersion":1,"position":[0,0],"parameters":{}},
			{"id":"44444444-4444-4444-8444-444444444444","name":"Done","type":"n8n-nodes-base.noOp","typeVersion":1,"position":[200,0],"parameters":{}}
		]`),
		"connections": json.RawMessage(`{"Start":{"main":[[{"node":"Done","type":"main","index":0}]]}}`),
	}
	if err := doc.Set("name", name); err != nil {
		t.Fatalf("Set name: %v", err)
	}
	created, err := client.CreateWorkflow(ctx, doc)
	if err != nil {
		t.Fatalf("CreateWorkflow(%q): %v", name, err)
	}
	t.Cleanup(func() {
		if _, err := client.DeleteWorkflow(context.Background(), created.ID); err != nil && !n8n.IsNotFound(err) {
			t.Errorf("cleanup DeleteWorkflow(%q): %v", created.ID, err)
		}
	})

	result, err := client.RunWorkflow(ctx, created.ID, n8n.RunWorkflowRequest{
		RunData:         json.RawMessage(`{}`),
		DestinationNode: n8n.WorkflowRunDestination{NodeName: "Done", Mode: n8n.WorkflowRunInclusive},
	})
	if n8n.IsNotFound(err) {
		t.Skipf("instance does not serve workflow runs (only n8n 2.50.0 to 2.50.12 do): %v", err)
	}
	if err != nil {
		t.Fatalf("RunWorkflow: %v", err)
	}
	if result.ExecutionID == "" {
		t.Fatalf("result = %+v, want an execution ID", result)
	}
	t.Cleanup(func() {
		// The run is tiny; give it a moment to finish before deleting it.
		for range 20 {
			execution, err := client.GetExecution(context.Background(), result.ExecutionID, n8n.ExecutionDataOptions{})
			if err != nil || execution.Finished || execution.StoppedAt != nil {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		if _, err := client.DeleteExecution(context.Background(), result.ExecutionID); err != nil && !n8n.IsNotFound(err) {
			t.Errorf("cleanup DeleteExecution(%q): %v", result.ExecutionID, err)
		}
	})
}
