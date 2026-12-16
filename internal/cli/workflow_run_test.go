package cli

import (
	"net/http"
	"strings"
	"testing"

	"github.com/SomeoneWithOptions/n8n-cli/internal/n8n"
)

const cliWorkflowRunResult = `{"executionId":"1001"}`

func TestWorkflowRunBuildsRequest(t *testing.T) {
	f := workflowFixture(t, cliWorkflowRunResult)
	got := f.run("workflow", "run", "wf-1", "--destination", "Set")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	req := f.lastRequest()
	if req.Method != http.MethodPost || req.URL.Path != n8n.BasePath+"/workflows/wf-1/run" {
		t.Errorf("request = %s %s", req.Method, req.URL.Path)
	}
	assertCLIJSON(t, `{"runData":{},"destinationNode":{"nodeName":"Set","mode":"inclusive"}}`, f.lastBody())
	for _, want := range []string{"Started execution:", "1001", "Set (inclusive)"} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout missing %q:\n%s", want, got.stdout)
		}
	}
	for _, want := range []string{"from its trigger", "n8n execution get 1001"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, got.stderr)
		}
	}

	path := writeWorkflowFile(t, `{"Trigger":[{"data":{}}]}`)
	got = f.run("workflow", "run", "wf-1", "--destination", "Code", "--exclusive", "--run-data", path, "--dirty-node", "Code", "--dirty-node", "Set", "--output", "json")
	if got.code != ExitSuccess || !sameJSON(t, got.stdout, cliWorkflowRunResult) {
		t.Fatalf("json = %+v", got)
	}
	assertCLIJSON(t, `{"runData":{"Trigger":[{"data":{}}]},"destinationNode":{"nodeName":"Code","mode":"exclusive"},"dirtyNodeNames":["Code","Set"]}`, f.lastBody())
	if strings.Contains(got.stderr, "from its trigger") {
		t.Errorf("stderr claims a trigger run despite run data:\n%s", got.stderr)
	}
}

func TestWorkflowRunInput(t *testing.T) {
	f := workflowFixture(t, cliWorkflowRunResult)
	request := `{"runData":{"A":[]},"destinationNode":{"nodeName":"B","mode":"exclusive"}}`
	got := f.run("workflow", "run", "wf-1", "--input", writeWorkflowFile(t, request))
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	assertCLIJSON(t, request, f.lastBody())

	f.stdin = request
	before := f.requestCount()
	if got = f.run("workflow", "run", "wf-1", "--input", "-"); got.code == ExitSuccess || !strings.Contains(got.stderr, "--yes") || f.requestCount() != before {
		t.Errorf("stdin without --yes = %+v", got)
	}
	if got = f.run("workflow", "run", "wf-1", "--input", "-", "--yes"); got.code != ExitSuccess {
		t.Errorf("stdin with --yes = %+v", got)
	}
	f.stdin = `{"Trigger":[]}`
	if got = f.run("workflow", "run", "wf-1", "--destination", "Set", "--run-data", "-"); got.code == ExitSuccess || f.requestCount() != before+1 {
		t.Errorf("run data stdin without --yes = %+v", got)
	}
}

func TestWorkflowRunValidatesBeforeTransport(t *testing.T) {
	f := workflowFixture(t, cliWorkflowRunResult)
	input := writeWorkflowFile(t, `{"runData":{},"destinationNode":{"nodeName":"B","mode":"inclusive"}}`)
	cases := map[string][]string{
		"no destination":       {"workflow", "run", "wf-1"},
		"input and flag":       {"workflow", "run", "wf-1", "--input", input, "--destination", "Set"},
		"two run data sources": {"workflow", "run", "wf-1", "--destination", "Set", "--run-data", input, "--from-execution", "1"},
		"run data not object":  {"workflow", "run", "wf-1", "--destination", "Set", "--run-data", writeWorkflowFile(t, `[]`)},
		"unknown input field":  {"workflow", "run", "wf-1", "--input", writeWorkflowFile(t, `{"runData":{},"destinationNode":{"nodeName":"B","mode":"inclusive"},"extra":1}`)},
		"bad input mode":       {"workflow", "run", "wf-1", "--input", writeWorkflowFile(t, `{"runData":{},"destinationNode":{"nodeName":"B","mode":"all"}}`)},
		"empty dirty node":     {"workflow", "run", "wf-1", "--destination", "Set", "--dirty-node", ""},
		"padded workflow ID":   {"workflow", "run", " wf-1", "--destination", "Set"},
		"padded execution ID":  {"workflow", "run", "wf-1", "--destination", "Set", "--from-execution", " 1"},
		"bad idempotency key":  {"workflow", "run", "wf-1", "--destination", "Set", "--idempotency-key", "has space"},
	}
	before := f.requestCount()
	for name, args := range cases {
		if got := f.run(args...); got.code == ExitSuccess {
			t.Errorf("%s: accepted", name)
		}
	}
	if f.requestCount() != before {
		t.Errorf("validation sent %d requests", f.requestCount()-before)
	}
}

func TestWorkflowRunFromExecution(t *testing.T) {
	f := workflowFixture(t, "")
	execution := `{"id":"900","finished":true,"mode":"manual","status":"success","workflowId":"wf-1","data":{"resultData":{"runData":{"Trigger":[{"data":{"main":[]}}]}}}}`
	f.route = func(r *http.Request, _ int) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, execution
		}
		return http.StatusOK, cliWorkflowRunResult
	}
	got := f.run("workflow", "run", "wf-1", "--destination", "Set", "--from-execution", "900")
	if got.code != ExitSuccess {
		t.Fatalf("exit = %d, stderr: %s", got.code, got.stderr)
	}
	read := f.request(f.requestCount() - 2)
	if read.URL.Path != n8n.BasePath+"/executions/900" || read.URL.Query().Get("includeData") != "true" || read.URL.Query().Get("ignoreDataSizeLimit") != "true" {
		t.Errorf("execution read = %s", read.URL)
	}
	assertCLIJSON(t, `{"runData":{"Trigger":[{"data":{"main":[]}}]},"destinationNode":{"nodeName":"Set","mode":"inclusive"}}`, f.lastBody())

	for name, body := range map[string]string{
		"other workflow": `{"id":"900","workflowId":"wf-2","data":{"resultData":{"runData":{}}}}`,
		"no run data":    `{"id":"900","workflowId":"wf-1"}`,
	} {
		execution = body
		before := f.requestCount()
		got = f.run("workflow", "run", "wf-1", "--destination", "Set", "--from-execution", "900")
		if got.code == ExitSuccess || f.requestCount() != before+1 || f.lastRequest().Method != http.MethodGet {
			t.Errorf("%s: %+v, want a refusal after the read only", name, got)
		}
		if !strings.Contains(got.stderr, "n8n execution list --workflow-id wf-1") {
			t.Errorf("%s: stderr lacks the fix:\n%s", name, got.stderr)
		}
	}
}

func TestWorkflowRunErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   []string
	}{
		{"bad node", http.StatusBadRequest, `{"message":"Node not found"}`, []string{"400", `"Missing" is a node`, "n8n workflow get wf-1"}},
		{"trigger", http.StatusConflict, `{"message":"needs trigger"}`, []string{"409", "external event", "Pin data on the trigger", "--from-execution"}},
		{"route not served", http.StatusNotFound, `{"message":"Cannot POST /api/v1/workflows/wf-1/run"}`, []string{"404", "2.50.0 to 2.50.12", "2.50.13 removed", "n8n editor", "n8n discover"}},
		{"no workflow or route", http.StatusNotFound, `{"message":"not found"}`, []string{"404", "no workflow \"wf-1\"", "n8n workflow list", "2.50.0 to 2.50.12", "2.50.13 removed", "n8n editor"}},
		{"scope", http.StatusForbidden, `{"message":"Forbidden"}`, []string{"403", "workflow:execute"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := workflowFixture(t, "")
			f.respond(tc.status, tc.body)
			got := f.run("workflow", "run", "wf-1", "--destination", "Missing")
			if got.code == ExitSuccess {
				t.Fatalf("exit = %d, want an error", got.code)
			}
			for _, want := range tc.want {
				if !strings.Contains(got.stderr, want) {
					t.Errorf("stderr missing %q:\n%s", want, got.stderr)
				}
			}
		})
	}
}
