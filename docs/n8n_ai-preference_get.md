## n8n ai-preference get

Get one AI preference

### Synopsis

Get one AI preference by ID, as listed by 'n8n ai-preference list'. Text
shows scope, owner, source, timestamps, and the full content; JSON is the
full preference. The JSON can seed 'n8n ai-preference update --input' or
'create --input': read-only fields (id, source, timestamps) are dropped
there. Read-only; requires aiPreference:read and n8n 2.50 or later.

```
n8n ai-preference get <preference-id> [flags]
```

### Examples

```
  n8n ai-preference get PREFERENCE_ID
  n8n ai-preference get PREFERENCE_ID --output json > preference.json
```

### Options

```
      --context string   saved context name to use (falls back to N8N_CONTEXT, then the saved current context; see 'n8n config context list')
  -h, --help             help for get
      --output string    output format: text or json (JSON is the full preference) (default "text")
      --url string       instance URL override, e.g. https://n8n.example.com (falls back to N8N_URL, then the selected context URL)
```

### SEE ALSO

* [n8n ai-preference](n8n_ai-preference.md)	 - Manage AI preferences

