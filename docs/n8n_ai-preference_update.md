## n8n ai-preference update

Replace an AI preference

### Synopsis

Replace an AI preference with a full body: content, scope, and the
project or user of the scope. Without --input, the current preference is
read first and the flags change only the fields they name; the others
keep their current value (reported on stderr). With --input, the document
is the full body ('n8n ai-preference get --output json' works; read-only
fields are dropped and reported on stderr), and flags override it.

A new --scope moves the preference: the project and user IDs the new
scope does not use are cleared. A move needs the delete permission on the
old scope and the create permission on the new one, and the API key also
needs aiPreference:create and aiPreference:delete. --input - requires
--yes. Requires aiPreference:update and n8n 2.50 or later.

```
n8n ai-preference update <preference-id> [flags]
```

### Examples

```
  n8n ai-preference update PREFERENCE_ID --content "Answer in French"
  n8n ai-preference update PREFERENCE_ID --scope project --project-id PROJECT_ID
  n8n ai-preference update PREFERENCE_ID --input preference.json
```

### Options

```
      --content string      the instruction, 1 to 2000 characters; overrides content in --input (default: the --input value, else the current value)
      --context string      saved context name to use (falls back to N8N_CONTEXT, then the saved current context; see 'n8n config context list')
  -h, --help                help for update
      --input string        preference document JSON file path, or - for stdin, maximum 1 MiB; 'ai-preference get --output json' works (default: none)
      --output string       output format: text or json (JSON is the updated preference) (default "text")
      --project-id string   project of a project preference, at most 36 characters; empty clears it (default: the --input value, else the current value)
      --scope string        user, project, or instance; overrides scope in --input (default: the --input value, else the current value)
      --url string          instance URL override, e.g. https://n8n.example.com (falls back to N8N_URL, then the selected context URL)
      --user-id string      user (UUID) of a user preference; empty clears it (default: the --input value, else the current value)
      --yes                 confirm reading the document from stdin (required with --input -)
```

### SEE ALSO

* [n8n ai-preference](n8n_ai-preference.md)	 - Manage AI preferences

