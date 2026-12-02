## n8n ai-preference

Manage AI preferences

### Synopsis

Manage the AI preferences of an n8n instance (n8n 2.50 and later).

An AI preference is one instruction, written as the user would say it,
that the n8n AI features follow. It belongs to one user (scope user),
one project (scope project), or the whole instance (scope instance).
Each scope holds at most 50 preferences, and two preferences in one scope
cannot have the same text. Start with 'list' to find the ID, then get,
create, update, or delete. Instances before n8n 2.50 answer 404.

```
n8n ai-preference [flags]
```

### Examples

```
  n8n ai-preference list --scope project --project-id PROJECT_ID
  n8n ai-preference create --scope user --content "Answer in Spanish"
  n8n ai-preference update PREFERENCE_ID --content "Answer in French"
  n8n ai-preference delete PREFERENCE_ID --yes
```

### Options

```
  -h, --help   help for ai-preference
```

### SEE ALSO

* [n8n](n8n.md)	 - Command-line client for the n8n API
* [n8n ai-preference create](n8n_ai-preference_create.md)	 - Create an AI preference
* [n8n ai-preference delete](n8n_ai-preference_delete.md)	 - Permanently delete an AI preference
* [n8n ai-preference get](n8n_ai-preference_get.md)	 - Get one AI preference
* [n8n ai-preference list](n8n_ai-preference_list.md)	 - List AI preferences
* [n8n ai-preference update](n8n_ai-preference_update.md)	 - Replace an AI preference

