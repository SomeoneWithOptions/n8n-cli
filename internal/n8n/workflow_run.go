package n8n

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Destination modes of a workflow run (n8n 2.50.0 to 2.50.12).
const (
	// WorkflowRunInclusive runs the destination node too.
	WorkflowRunInclusive = "inclusive"
	// WorkflowRunExclusive stops before the destination node.
	WorkflowRunExclusive = "exclusive"
)

// WorkflowRunDestination is the node a run stops at.
type WorkflowRunDestination struct {
	NodeName string `json:"nodeName"`
	Mode     string `json:"mode"`
}

// RunWorkflowRequest starts a manual execution of the latest saved version
// of a workflow (n8n 2.50.0 to 2.50.12). RunData is reused output keyed by node
// name, the data.resultData.runData of an execution read with includeData;
// an empty object runs from the trigger. DirtyNodeNames run again even when
// RunData holds their output. The schema rejects unknown properties.
type RunWorkflowRequest struct {
	RunData         json.RawMessage        `json:"runData"`
	DestinationNode WorkflowRunDestination `json:"destinationNode"`
	DirtyNodeNames  []string               `json:"dirtyNodeNames,omitempty"`
}

// Validate rejects a run request the API would reject before transport.
func (r RunWorkflowRequest) Validate() error {
	if strings.TrimSpace(r.DestinationNode.NodeName) == "" {
		return fmt.Errorf("destination node name is required: pass --destination with the name of the node to run to")
	}
	switch r.DestinationNode.Mode {
	case WorkflowRunInclusive, WorkflowRunExclusive:
	default:
		return fmt.Errorf("destination mode must be %s or %s, got %q", WorkflowRunInclusive, WorkflowRunExclusive, r.DestinationNode.Mode)
	}
	if !isJSONObject(r.RunData) {
		return fmt.Errorf("run data must be a JSON object keyed by node name, such as data.resultData.runData of 'n8n execution get EXECUTION_ID --include-data --output json'; use {} to run from the trigger")
	}
	for _, name := range r.DirtyNodeNames {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("dirty node names must not be empty")
		}
	}
	return nil
}

// isJSONObject reports whether raw is a JSON object (not null, an array, or
// a scalar).
func isJSONObject(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return false
	}
	var object map[string]json.RawMessage
	return json.Unmarshal(trimmed, &object) == nil
}

// RunWorkflowResult identifies the started execution. The call returns once
// the execution starts; it does not wait for it to finish.
type RunWorkflowResult struct {
	ExecutionID string `json:"executionId"`
}

// RunWorkflow starts a manual execution of the latest saved version of a
// workflow, reusing request.RunData up to the destination node. Only n8n
// 2.50.0 to 2.50.12 serve it: n8n 2.50.13 removed the operation, so other
// versions answer 404. opts accepts [IdempotencyKey].
func (c *Client) RunWorkflow(ctx context.Context, id string, request RunWorkflowRequest, opts ...CallOption) (*RunWorkflowResult, error) {
	if err := validateWorkflowID(id); err != nil {
		return nil, err
	}
	if err := request.Validate(); err != nil {
		return nil, err
	}
	var result RunWorkflowResult
	req := Request{Method: http.MethodPost, Path: PathJoin("workflows", id, "run"), Body: request}
	applyCallOptions(&req, opts)
	if _, err := c.Do(ctx, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ExecutionRunData extracts data.resultData.runData from an execution read
// with includeData. ok is false when the execution carries no run data
// object.
func ExecutionRunData(execution *Execution) (json.RawMessage, bool) {
	if execution == nil || len(execution.Data) == 0 {
		return nil, false
	}
	var data struct {
		ResultData struct {
			RunData json.RawMessage `json:"runData"`
		} `json:"resultData"`
	}
	if json.Unmarshal(execution.Data, &data) != nil || !isJSONObject(data.ResultData.RunData) {
		return nil, false
	}
	return data.ResultData.RunData, true
}
