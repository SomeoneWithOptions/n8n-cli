## n8n ai-preference list

List AI preferences

### Synopsis

List the AI preferences you can read, one cursor page at a time: the
instance preferences, your own, and those of the projects where you hold
projectAiPreference:list. With the aiPreference:list permission the list
also has other users' preferences. Narrow it with --scope and
--project-id. Text shows ID, scope, owner (project or user), source, the
update time, and the start of the content. Requires aiPreference:list and
n8n 2.50 or later.

Script views print rows only, with no header, count or blank lines, so stdout
pipes cleanly; the next cursor and any empty-result hint go to stderr, and an
empty result prints nothing:
  --quiet  one AI preference ID per line, printed exactly
  --brief  ID and scope, separated by a literal tab
--brief escapes backslash, tab, newline, carriage return and other control
characters in fields as \\, \t, \n, \r and \uXXXX; use --output json for exact
values. The views combine neither with each other nor with --output json.

With --all, JSON output adds a collection object. Its truncated field is true,
and a warning goes to stderr, when the walk stopped at the 10,000-item limit
without reaching the end. nextCursor then resumes the walk when the limit fell
between pages; it stays empty when the limit fell inside a page, because
resuming from the next page would skip items: narrow the filters or page
explicitly with --limit and --cursor instead.

```
n8n ai-preference list [flags]
```

### Examples

```
  n8n ai-preference list
  n8n ai-preference list --scope project --project-id PROJECT_ID --all
  n8n ai-preference list --quiet
  n8n ai-preference list --limit 50 --output json
```

### Options

```
      --all                 follow every page instead of one (maximum 10,000 preferences; hitting it warns and sets JSON collection.truncated)
      --brief               print only ID and scope, tab-separated and escaped, with no header (default: full table)
      --context string      saved context name to use (falls back to N8N_CONTEXT, then the saved current context; see 'n8n config context list')
      --cursor string       pagination cursor returned by a previous list (default: the first page)
  -h, --help                help for list
      --limit int           preferences per API page, 1 to 250 (default: server default of 100)
      --output string       output format: text or json (JSON is a page object with data and nextCursor, plus collection with --all) (default "text")
      --project-id string   only list preferences of this project, 1 to 36 characters (default: every project)
      --quiet               print only AI preference IDs, one per line, with no header (default: full table)
      --scope string        only list preferences of this scope: user, project, or instance (default: every scope)
      --url string          instance URL override, e.g. https://n8n.example.com (falls back to N8N_URL, then the selected context URL)
```

### SEE ALSO

* [n8n ai-preference](n8n_ai-preference.md)	 - Manage AI preferences

