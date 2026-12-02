## n8n promotion environment changes

Preview a whole-instance apply (n8n 2.50 and later)

### Synopsis

Show what applying the branch tip of an instance-scope apply environment
would change on this instance, for every project of the package, without
changing anything. Find the environment ID with 'n8n promotion
environment list --scope instance --direction apply'. Resources are not
selectable: 'apply' applies the whole package. A team project the package
does not hold is listed as deleted with everything it owns, and so are
workflows and folders a kept project no longer holds. The check lists
what blocks the Apply; a project-deletion conflict needs
--confirm-destructive-changes on 'apply-continue'. Read the content of
changed resources with 'n8n promotion environment change-details'.

Save the JSON and pass it to 'n8n promotion environment apply
--expected-from': it sends commitSha as the expected source and revision
as the expected preview revision, so only what this preview shows is
applied. Text shows the source, the revision, each resource's key, type,
ID, name, and change, and the check; JSON is the full response.
Another operation on the same environment answers 423. Requires
promotions:apply and n8n 2.50 or later.

```
n8n promotion environment changes <environment-id> [flags]
```

### Examples

```
  n8n promotion environment changes ENVIRONMENT_ID
  n8n promotion environment changes ENVIRONMENT_ID --output json > changes.json
```

### Options

```
      --context string   saved context name to use (falls back to N8N_CONTEXT, then the saved current context; see 'n8n config context list')
  -h, --help             help for changes
      --output string    output format: text or json (JSON is the full preview, including source, commitSha, and revision) (default "text")
      --url string       instance URL override, e.g. https://n8n.example.com (falls back to N8N_URL, then the selected context URL)
```

### SEE ALSO

* [n8n promotion environment](n8n_promotion_environment.md)	 - Manage promotion environments (n8n 2.46 and later)

