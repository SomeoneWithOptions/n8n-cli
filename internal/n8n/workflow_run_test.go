package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestRunWorkflow(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, `{"executionId":"1001"}`))
	request := RunWorkflowRequest{
		RunData:         json.RawMessage(`{"Trigger":[{"data":{}}]}`),
		DestinationNode: WorkflowRunDestination{NodeName: "Set", Mode: WorkflowRunExclusive},
		DirtyNodeNames:  []string{"Code"},
	}
	result, err := server.client(t).RunWorkflow(context.Background(), "wf/1", request, IdempotencyKey("run-key"))
	if err != nil {
		t.Fatalf("RunWorkflow: %v", err)
	}
	if result.ExecutionID != "1001" {
		t.Errorf("result = %+v", result)
	}
	req, body := server.last(t)
	if req.Method != http.MethodPost || req.URL.EscapedPath() != BasePath+"/workflows/wf%2F1/run" {
		t.Errorf("request = %s %s", req.Method, req.URL.EscapedPath())
	}
	if req.Header.Get("Idempotency-Key") != "run-key" {
		t.Errorf("Idempotency-Key = %q", req.Header.Get("Idempotency-Key"))
	}
	want := `{"runData":{"Trigger":[{"data":{}}]},"destinationNode":{"nodeName":"Set","mode":"exclusive"},"dirtyNodeNames":["Code"]}`
	if body != want {
		t.Errorf("body = %s\nwant %s", body, want)
	}
}

func TestRunWorkflowValidatesBeforeTransport(t *testing.T) {
	server := newCommunityPackageServer(t, packageJSONHandler(http.StatusOK, `{}`))
	client := server.client(t)
	valid := RunWorkflowRequest{RunData: json.RawMessage(`{}`), DestinationNode: WorkflowRunDestination{NodeName: "Set", Mode: WorkflowRunInclusive}}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	cases := map[string]func(r *RunWorkflowRequest){
		"no node":      func(r *RunWorkflowRequest) { r.DestinationNode.NodeName = " " },
		"bad mode":     func(r *RunWorkflowRequest) { r.DestinationNode.Mode = "all" },
		"empty mode":   func(r *RunWorkflowRequest) { r.DestinationNode.Mode = "" },
		"no run data":  func(r *RunWorkflowRequest) { r.RunData = nil },
		"null data":    func(r *RunWorkflowRequest) { r.RunData = json.RawMessage(`null`) },
		"array data":   func(r *RunWorkflowRequest) { r.RunData = json.RawMessage(`[]`) },
		"broken data":  func(r *RunWorkflowRequest) { r.RunData = json.RawMessage(`{"a":`) },
		"empty dirty":  func(r *RunWorkflowRequest) { r.DirtyNodeNames = []string{""} },
		"workflow arg": nil,
	}
	for name, mutate := range cases {
		request := valid
		id := "wf-1"
		if mutate == nil {
			id = " wf-1"
		} else {
			mutate(&request)
		}
		if _, err := client.RunWorkflow(context.Background(), id, request); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if len(server.requests) != 0 {
		t.Errorf("validation sent %d requests", len(server.requests))
	}
}

func TestExecutionRunData(t *testing.T) {
	got, ok := ExecutionRunData(&Execution{Data: json.RawMessage(`{"resultData":{"runData":{"Trigger":[]}}}`)})
	if !ok || string(got) != `{"Trigger":[]}` {
		t.Errorf("run data = %s, %v", got, ok)
	}
	for _, data := range []string{``, `{}`, `{"resultData":{}}`, `{"resultData":{"runData":null}}`, `[]`} {
		if _, ok := ExecutionRunData(&Execution{Data: json.RawMessage(data)}); ok {
			t.Errorf("%q: reported run data", data)
		}
	}
	if _, ok := ExecutionRunData(nil); ok {
		t.Error("nil execution reported run data")
	}
}
