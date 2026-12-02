## n8n ai-preference delete

Permanently delete an AI preference

### Synopsis

Permanently delete one AI preference. The n8n AI features stop following
it; this cannot be undone. Interactive runs ask for confirmation;
non-interactive runs require --yes. Requires aiPreference:delete and n8n
2.50 or later.

```
n8n ai-preference delete <preference-id> [flags]
```

### Examples

```
  n8n ai-preference delete PREFERENCE_ID
  n8n ai-preference delete PREFERENCE_ID --yes --output json
```

### Options

```
      --context string   saved context name to use (falls back to N8N_CONTEXT, then the saved current context; see 'n8n config context list')
  -h, --help             help for delete
      --output string    output format: text or json (JSON is {"action":"deleted","id":...}) (default "text")
      --url string       instance URL override, e.g. https://n8n.example.com (falls back to N8N_URL, then the selected context URL)
      --yes              confirm permanent deletion without prompting (required when stdin is not interactive)
```

### SEE ALSO

* [n8n ai-preference](n8n_ai-preference.md)	 - Manage AI preferences

