package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/SomeoneWithOptions/n8n-cli/internal/config"
	"github.com/SomeoneWithOptions/n8n-cli/internal/n8n"
)

// workflowRunAction is the action name 'workflow run' reports scopes for.
const workflowRunAction = "run"

type workflowRunFlags struct {
	instance      instanceFlags
	input         string
	destination   string
	exclusive     bool
	runData       string
	fromExecution string
	dirtyNodes    []string
	yes           bool
	output        string
	idempotency   idempotencyFlag
}

// workflowRunBuildFlags are the flags that build the request; --input
// replaces all of them.
var workflowRunBuildFlags = []string{"destination", "exclusive", "run-data", "from-execution", "dirty-node"}

func newWorkflowRunCommand(opts Options) *cobra.Command {
	var f workflowRunFlags
	cmd := &cobra.Command{
		Use:   "run <workflow-id>",
		Short: "Run a workflow up to a node, reusing earlier run data",
		Long: "Start a manual execution of the latest saved version of a workflow. Only n8n\n" +
			"2.50.0 to 2.50.12 serve this operation: n8n 2.50.13 removed it from the\n" +
			"Public API, and other versions answer 404.\n\n" +
			"n8n reuses the given run data, keyed by node name, and runs the other nodes\n" +
			"up to --destination: the node runs too, or with --exclusive the run stops\n" +
			"before it. The command returns once the execution starts; it does not wait\n" +
			"for it to finish.\n\n" +
			"--from-execution EXECUTION_ID reuses the run data of an earlier execution of\n" +
			"the same workflow (read with includeData; redacted data stays redacted).\n" +
			"--run-data FILE|- takes the run data object directly, such as\n" +
			"data.resultData.runData of 'n8n execution get EXECUTION_ID --include-data\n" +
			"--output json'. Without either, run data is {} and n8n runs from the\n" +
			"trigger; a trigger that needs an external event answers 409, so pin data on\n" +
			"it or pass run data for a trigger before the destination. --dirty-node names\n" +
			"a node that changed since the run data was made: it runs again. --input\n" +
			"FILE|- sends a full request (runData, destinationNode, dirtyNodeNames)\n" +
			"instead of the building flags. Reading from stdin requires --yes.\n\n" +
			"This starts workflow work and may repeat its external side effects. Text\n" +
			"prints the started execution ID; JSON is the server response. Follow the run\n" +
			"with 'n8n execution get EXECUTION_ID'. Requires workflow:execute, and the\n" +
			"user needs the project's workflow:execute permission.\n\n" +
			idempotencyHelp,
		Example: "  n8n workflow run WORKFLOW_ID --destination \"Send email\" --from-execution EXECUTION_ID\n" +
			"  n8n workflow run WORKFLOW_ID --destination Code --exclusive --run-data run-data.json --dirty-node Code\n" +
			"  n8n workflow run WORKFLOW_ID --destination Set\n" +
			"  n8n workflow run WORKFLOW_ID --input request.json --output json",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runWorkflowRun(cmd, opts, args[0], f)
		},
	}
	f.instance.register(cmd)
	cmd.Flags().StringVar(&f.destination, "destination", "", "name of the node to run to (required unless --input)")
	cmd.Flags().BoolVar(&f.exclusive, "exclusive", false, "stop before the destination node instead of running it (default: inclusive, the destination runs)")
	cmd.Flags().StringVar(&f.runData, "run-data", "", "run data JSON object keyed by node name: a file path, or - for stdin (default: {}, run from the trigger; excludes --from-execution)")
	cmd.Flags().StringVar(&f.fromExecution, "from-execution", "", "reuse the run data of this execution of the same workflow, from 'n8n execution list' (default: none; excludes --run-data)")
	cmd.Flags().StringArrayVar(&f.dirtyNodes, "dirty-node", nil, "node that changed since the run data was made, so it runs again; repeat for each (default: none)")
	cmd.Flags().StringVar(&f.input, "input", "", "full request JSON (runData, destinationNode, dirtyNodeNames): a file path, or - for stdin (default: build it from the flags; excludes them)")
	cmd.Flags().BoolVar(&f.yes, "yes", false, "confirm reading from stdin, which cannot also answer a prompt (required with --input - or --run-data -)")
	cmd.Flags().StringVar(&f.output, "output", outputText, "output format: text or json (JSON is the server response with executionId)")
	f.idempotency.register(cmd)
	return cmd
}

func runWorkflowRun(cmd *cobra.Command, opts Options, id string, f workflowRunFlags) error {
	if err := validateOutput(f.output); err != nil {
		return err
	}
	if err := validateWorkflowArgument("workflow ID", id); err != nil {
		return err
	}
	if cmd.Flags().Changed("input") {
		for _, name := range workflowRunBuildFlags {
			if cmd.Flags().Changed(name) {
				return fmt.Errorf("--input and --%s are mutually exclusive: --input is the full request", name)
			}
		}
		if f.input == "" {
			return fmt.Errorf("--input requires a file path or -")
		}
	}
	if f.runData != "" && f.fromExecution != "" {
		return fmt.Errorf("--run-data and --from-execution are mutually exclusive: pick one source of run data")
	}
	if (f.input == "-" || f.runData == "-") && !f.yes {
		return fmt.Errorf("reading from stdin requires --yes because stdin cannot also answer a confirmation: pass --yes after reviewing the document")
	}
	if cmd.Flags().Changed("from-execution") {
		if err := validateExecutionArgument(f.fromExecution); err != nil {
			return fmt.Errorf("--from-execution: %w", err)
		}
	}
	if err := f.idempotency.validate(); err != nil {
		return err
	}

	var request n8n.RunWorkflowRequest
	switch {
	case f.input != "":
		if err := readWorkflowRunDocument(opts, f.input, "run request", &request); err != nil {
			return err
		}
	default:
		if strings.TrimSpace(f.destination) == "" {
			return fmt.Errorf("--destination is required: pass the name of the node to run to, or the full request with --input")
		}
		request.DestinationNode = n8n.WorkflowRunDestination{NodeName: f.destination, Mode: n8n.WorkflowRunInclusive}
		if f.exclusive {
			request.DestinationNode.Mode = n8n.WorkflowRunExclusive
		}
		request.DirtyNodeNames = f.dirtyNodes
		if f.runData != "" {
			if err := readWorkflowRunDocument(opts, f.runData, "run data", &request.RunData); err != nil {
				return err
			}
		}
	}
	if f.fromExecution == "" && f.input == "" && f.runData == "" {
		request.RunData = json.RawMessage(`{}`)
	}
	if f.fromExecution == "" {
		if err := request.Validate(); err != nil {
			return err
		}
	}

	client, resolution, err := opts.apiClient(f.instance)
	if err != nil {
		return err
	}
	if f.fromExecution != "" {
		runData, err := workflowRunDataFromExecution(cmd.Context(), client, resolution, id, f.fromExecution)
		if err != nil {
			return err
		}
		request.RunData = runData
		if err := request.Validate(); err != nil {
			return err
		}
	}
	if string(bytes.TrimSpace(request.RunData)) == "{}" {
		fmt.Fprintln(opts.Streams.Err, "No run data to reuse: n8n runs the workflow from its trigger up to the destination node.")
	}

	result, err := client.RunWorkflow(cmd.Context(), id, request, f.idempotency.resolve(opts.Streams.Err)...)
	if err != nil {
		if refused := f.idempotency.refusal(err, resolution); refused != nil {
			return refused
		}
		return workflowRunAPIError(err, resolution, id, request.DestinationNode.NodeName)
	}
	if f.output == outputJSON {
		err = writeJSON(opts.Streams.Out, result)
	} else {
		tw := tabwriter.NewWriter(opts.Streams.Out, 0, 0, 2, ' ', 0)
		fmt.Fprintf(tw, "Started execution:\t%s\n", emptyDash(result.ExecutionID))
		fmt.Fprintf(tw, "Workflow:\t%s\n", id)
		fmt.Fprintf(tw, "Destination:\t%s (%s)\n", request.DestinationNode.NodeName, request.DestinationNode.Mode)
		fmt.Fprintf(tw, "Instance:\t%s\n", resolution.URL)
		err = tw.Flush()
	}
	if err != nil {
		return err
	}
	if result.ExecutionID != "" {
		fmt.Fprintf(opts.Streams.Err, "The execution started and may still be running: follow it with 'n8n execution get %s'.\n", result.ExecutionID)
	}
	return nil
}

// workflowRunDataFromExecution reads an execution with its data and returns
// its run data, refusing one of another workflow or one without run data.
func workflowRunDataFromExecution(ctx context.Context, client *n8n.Client, resolution config.Resolution, workflowID, executionID string) (json.RawMessage, error) {
	execution, err := client.GetExecution(ctx, executionID, n8n.ExecutionDataOptions{IncludeData: true, IgnoreDataSizeLimit: true})
	if err != nil {
		return nil, executionAPIError(err, resolution, executionID, "read")
	}
	if execution.WorkflowID != "" && execution.WorkflowID != workflowID {
		return nil, fmt.Errorf("execution %q belongs to workflow %q, not %q: pick an execution of this workflow with 'n8n execution list --workflow-id %s'", executionID, execution.WorkflowID, workflowID, workflowID)
	}
	runData, ok := n8n.ExecutionRunData(execution)
	if !ok {
		return nil, fmt.Errorf("execution %q carries no run data to reuse (it may have been pruned, or the caller cannot read this workflow's executions): pick another with 'n8n execution list --workflow-id %s', or pass --run-data", executionID, workflowID)
	}
	return runData, nil
}

// readWorkflowRunDocument decodes one JSON document from a file or stdin.
// A full request is decoded strictly: the API rejects unknown properties.
func readWorkflowRunDocument(opts Options, path, kind string, dst any) error {
	reader := opts.Streams.In
	if path != "-" {
		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open %s %q: %w", kind, path, err)
		}
		defer file.Close()
		reader = file
	}
	raw, err := io.ReadAll(io.LimitReader(reader, maxWorkflowDocument+1))
	if err != nil {
		return fmt.Errorf("read %s JSON: %w", kind, err)
	}
	if len(raw) > maxWorkflowDocument {
		return fmt.Errorf("%s JSON exceeds %d bytes", kind, maxWorkflowDocument)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		if _, ok := dst.(*n8n.RunWorkflowRequest); ok {
			return fmt.Errorf("decode %s JSON: %w (fields: runData, destinationNode, dirtyNodeNames)", kind, err)
		}
		return fmt.Errorf("decode %s JSON: %w", kind, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("decode %s JSON: multiple documents are not allowed", kind)
		}
		return fmt.Errorf("decode %s JSON: %w", kind, err)
	}
	return nil
}

// workflowRunAPIError explains the failures the run endpoint documents.
func workflowRunAPIError(err error, resolution config.Resolution, id, destination string) error {
	switch {
	case n8n.IsStatus(err, http.StatusBadRequest):
		return fmt.Errorf("%s rejected the run of workflow %q (400), so nothing started: check that %q is a node of the latest saved version ('n8n workflow get %s') and that runData is keyed by node name: %w", resolution.URL, id, destination, id, err)
	case n8n.IsConflict(err):
		return fmt.Errorf("%s could not start workflow %q (409): the run data does not reach %q from a trigger, and the trigger needs an external event to start. Pin data on the trigger, or reuse run data for a trigger before the destination with --from-execution or --run-data: %w", resolution.URL, id, destination, err)
	case n8n.IsNotFound(err) && workflowRunRouteMissing(err):
		return fmt.Errorf("%s does not serve workflow runs (404): only n8n 2.50.0 to 2.50.12 do, and n8n 2.50.13 removed the operation. Run the workflow from the n8n editor instead, or run %s to see what this instance offers: %w", resolution.URL, discoverHint(workflowResource), err)
	case n8n.IsNotFound(err):
		return fmt.Errorf("%s has no workflow %q, or does not serve workflow runs (404): check the ID with 'n8n workflow list'. If it is listed, run the workflow from the n8n editor instead: only n8n 2.50.0 to 2.50.12 serve 'n8n workflow run', and n8n 2.50.13 removed the operation: %w", resolution.URL, id, err)
	}
	return workflowAPIError(err, resolution, workflowRunAction)
}

// workflowRunRouteMissing reports a 404 from the router rather than the
// handler: Express answers an unknown route with "Cannot POST ...".
func workflowRunRouteMissing(err error) bool {
	apiErr, ok := errors.AsType[*n8n.APIError](err)
	if !ok {
		return false
	}
	text := strings.ToLower(strings.TrimSpace(apiErr.Message + " " + apiErr.Body))
	return strings.HasPrefix(text, "cannot post")
}
