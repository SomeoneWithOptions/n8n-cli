## n8n promotion project promote

Promote selected project workflows and folders to the remote branch

### Synopsis

Start with 'n8n promotion project changes PROJECT_ID promote' to review IDs.
Push the current state of selected workflows and, on n8n 2.49 and later,
folders (--folder-id; written with the folders above them, even when
empty) to the project's resolved
promote environment (n8n 2.46 and later) or connection (older): its own,
otherwise the instance one. n8n 2.50 and later prepare it on demand;
older instances need 'n8n promotion environment connect' (2.46 to 2.49)
or 'n8n promotion checkout clone' (before 2.46) first. Archived
workflows remain archived on the branch; workflows gone from the instance
leave the branch. On 2.46 a workflow that moved into or out of the
project since the branch was written is refused with 400; move it back
first. Unknown deletions reject the whole request. On 2.49 the project's
own details are always written: without --workflow-id and --folder-id
only they are promoted; older instances need at least one --workflow-id.
Another operation on the same environment answers 423. Requires
promotions:promote (gitConnection:push before n8n 2.47), plus
variable:list when workflows use variables.
Commit message is optional; the server supplies a default. Force pushing
is not supported. The result can name a review the Git host opened;
advisory warnings go to stderr.
--expected-preview-revision (n8n 2.50 and later) pins the reviewed
Promote preview: copy revision from 'n8n promotion project changes
PROJECT_ID promote --output json'. When the project or its branch changed
since, the server answers preview-changed and pushes nothing. Older
instances reject it. Exit codes: 0 promoted, 4 preview-changed, 1 other
error.

Pass repeated --workflow-id and --folder-id flags, or use a strict JSON
request (workflowIds, folderIds).
Read request JSON with --input FILE|- (maximum 1 MiB). Input and document flags are
mutually exclusive. Interactive runs ask for confirmation; non-interactive
runs and stdin input require --yes. JSON returns the server result; text
shows counts and the commit after success.

--idempotency-key KEY makes a retry after a timeout or lost response safe:
the same request with the same key returns the first result instead of
running again (auto generates a key and prints it on stderr).

```
n8n promotion project promote <project-id> [flags]
```

### Examples

```
  n8n promotion project promote PROJECT_ID --workflow-id WORKFLOW_ID
  n8n promotion project promote PROJECT_ID --input request.json --yes --output json
```

### Options

```
      --commit-message string              commit message, 1 to 1000 characters (default: server-generated message)
      --context string                     saved context name to use (falls back to N8N_CONTEXT, then the saved current context; see 'n8n config context list')
      --expected-preview-revision string   revision of the reviewed Promote preview, 64 lowercase hex digits; a changed preview answers preview-changed and pushes nothing (n8n 2.50 and later; default: omitted)
      --folder-id stringArray              selected folder ID, 1 to 36 characters; repeat for each ID (n8n 2.49 and later; default: none)
  -h, --help                               help for promote
      --idempotency-key string             retry key sent as the Idempotency-Key header: 1 to 128 visible ASCII characters, or auto for a random UUID printed on stderr; rerun the same command with the same key to get the first result instead of a second run (default: none, no idempotency)
      --input string                       request JSON file path or - for stdin, maximum 1 MiB (default: use document flags; stdin requires --yes)
      --output string                      output format: text or json (default: text; JSON is the full server result) (default "text")
      --url string                         instance URL override, e.g. https://n8n.example.com (falls back to N8N_URL, then the selected context URL)
      --workflow-id stringArray            selected workflow ID, 1 to 36 characters; repeat for each ID (default: none; n8n 2.48 and earlier need at least one)
      --yes                                confirm content changes without prompting (default: prompt; required for non-interactive or stdin input)
```

### SEE ALSO

* [n8n promotion project](n8n_promotion_project.md)	 - Manage projects linked to a promotion connection

