## n8n ai-preference create

Create an AI preference

### Synopsis

Create an AI preference for yourself (--scope user), for a project
(--scope project with --project-id), or for the whole instance (--scope
instance). A preference for the instance or for another user (--user-id)
needs the aiPreference:create permission; one for a project needs
projectAiPreference:create in that project. Each scope holds at most 50
preferences, and two in one scope cannot have the same text.

--input accepts 'n8n ai-preference get --output json' to copy one: its
read-only fields (id, source, createdAt, updatedAt) are dropped and
reported on stderr. Flags override the --input values. --input -
requires --yes. Requires aiPreference:create and n8n 2.50 or later.

--idempotency-key KEY makes a retry after a timeout or lost response safe:
the same request with the same key returns the first result instead of
running again (auto generates a key and prints it on stderr).

```
n8n ai-preference create [flags]
```

### Examples

```
  n8n ai-preference create --scope user --content "Answer in Spanish"
  n8n ai-preference create --scope project --project-id PROJECT_ID --content "Use snake_case node names"
  n8n ai-preference get PREFERENCE_ID --output json | n8n ai-preference create --input - --scope instance --yes
```

### Options

```
      --content string           the instruction, 1 to 2000 characters; overrides content in --input (default: the --input value)
      --context string           saved context name to use (falls back to N8N_CONTEXT, then the saved current context; see 'n8n config context list')
  -h, --help                     help for create
      --idempotency-key string   retry key sent as the Idempotency-Key header: 1 to 128 visible ASCII characters, or auto for a random UUID printed on stderr; rerun the same command with the same key to get the first result instead of a second run (default: none, no idempotency)
      --input string             preference document JSON file path, or - for stdin, maximum 1 MiB; 'ai-preference get --output json' works (default: none)
      --output string            output format: text or json (JSON is the created preference) (default "text")
      --project-id string        project of a project preference, at most 36 characters; empty clears it (default: the --input value)
      --scope string             user, project, or instance; overrides scope in --input (default: the --input value)
      --url string               instance URL override, e.g. https://n8n.example.com (falls back to N8N_URL, then the selected context URL)
      --user-id string           user (UUID) of a user preference; empty clears it (default: the --input value)
      --yes                      confirm reading the document from stdin (required with --input -)
```

### SEE ALSO

* [n8n ai-preference](n8n_ai-preference.md)	 - Manage AI preferences

