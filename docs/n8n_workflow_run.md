## n8n workflow run

Run a workflow up to a node, reusing earlier run data

### Synopsis

Start a manual execution of the latest saved version of a workflow. Only n8n
2.50.0 to 2.50.12 serve this operation: n8n 2.50.13 removed it from the
Public API, and other versions answer 404.

n8n reuses the given run data, keyed by node name, and runs the other nodes
up to --destination: the node runs too, or with --exclusive the run stops
before it. The command returns once the execution starts; it does not wait
for it to finish.

--from-execution EXECUTION_ID reuses the run data of an earlier execution of
the same workflow (read with includeData; redacted data stays redacted).
--run-data FILE|- takes the run data object directly, such as
data.resultData.runData of 'n8n execution get EXECUTION_ID --include-data
--output json'. Without either, run data is {} and n8n runs from the
trigger; a trigger that needs an external event answers 409, so pin data on
it or pass run data for a trigger before the destination. --dirty-node names
a node that changed since the run data was made: it runs again. --input
FILE|- sends a full request (runData, destinationNode, dirtyNodeNames)
instead of the building flags. Reading from stdin requires --yes.

This starts workflow work and may repeat its external side effects. Text
prints the started execution ID; JSON is the server response. Follow the run
with 'n8n execution get EXECUTION_ID'. Requires workflow:execute, and the
user needs the project's workflow:execute permission.

--idempotency-key KEY makes a retry after a timeout or lost response safe:
the same request with the same key returns the first result instead of
running again (auto generates a key and prints it on stderr).

```
n8n workflow run <workflow-id> [flags]
```

### Examples

```
  n8n workflow run WORKFLOW_ID --destination "Send email" --from-execution EXECUTION_ID
  n8n workflow run WORKFLOW_ID --destination Code --exclusive --run-data run-data.json --dirty-node Code
  n8n workflow run WORKFLOW_ID --destination Set
  n8n workflow run WORKFLOW_ID --input request.json --output json
```

### Options

```
      --context string           saved context name to use (falls back to N8N_CONTEXT, then the saved current context; see 'n8n config context list')
      --destination string       name of the node to run to (required unless --input)
      --dirty-node stringArray   node that changed since the run data was made, so it runs again; repeat for each (default: none)
      --exclusive                stop before the destination node instead of running it (default: inclusive, the destination runs)
      --from-execution string    reuse the run data of this execution of the same workflow, from 'n8n execution list' (default: none; excludes --run-data)
  -h, --help                     help for run
      --idempotency-key string   retry key sent as the Idempotency-Key header: 1 to 128 visible ASCII characters, or auto for a random UUID printed on stderr; rerun the same command with the same key to get the first result instead of a second run (default: none, no idempotency)
      --input string             full request JSON (runData, destinationNode, dirtyNodeNames): a file path, or - for stdin (default: build it from the flags; excludes them)
      --output string            output format: text or json (JSON is the server response with executionId) (default "text")
      --run-data string          run data JSON object keyed by node name: a file path, or - for stdin (default: {}, run from the trigger; excludes --from-execution)
      --url string               instance URL override, e.g. https://n8n.example.com (falls back to N8N_URL, then the selected context URL)
      --yes                      confirm reading from stdin, which cannot also answer a prompt (required with --input - or --run-data -)
```

### SEE ALSO

* [n8n workflow](n8n_workflow.md)	 - Manage workflows, their versions and their tags

