## n8n

Command-line client for the n8n API

### Synopsis

Command-line client for the n8n public API.

Start here: log in once, check the credential, then see what the instance and
that credential can do before running resource commands.
  n8n auth login --url https://n8n.example.com
  n8n auth status --check
  n8n discover

Context selection is --context, then N8N_CONTEXT, then the saved current context.
An empty N8N_CONTEXT is unset. Resource commands, auth status and auth logout
reject unknown names. Environment selection does not change the saved selection.
Auth login can create a context, falls back to default, and selects its context
when saving. URL precedence is --url, then N8N_URL, then the selected context URL.
Secrets are never flags: they come from a no-echo prompt, --stdin, the environment,
or the OS credential store.

Commands write machine-readable results to stdout and diagnostics, prompts,
and confirmations to stderr. Use --output json for scripting; use --help on
any group or action (for example 'n8n auth --help') for its workflow and flags.

```
n8n [flags]
```

### Examples

```
  n8n auth login --url https://n8n.example.com
  n8n auth status --check
  n8n discover --resource workflow
  n8n audit generate
  n8n config context list
  n8n --help
  n8n auth login --help
```

### Options

```
  -h, --help      help for n8n
      --version   version for n8n
```

### SEE ALSO

* [n8n agent](n8n_agent.md)	 - Manage Agents
* [n8n ai-preference](n8n_ai-preference.md)	 - Manage AI preferences
* [n8n audit](n8n_audit.md)	 - Generate security audits of an n8n instance
* [n8n auth](n8n_auth.md)	 - Log in to an n8n instance and inspect stored credentials
* [n8n community-package](n8n_community-package.md)	 - Manage community node packages
* [n8n completion](n8n_completion.md)	 - Generate a shell completion script
* [n8n config](n8n_config.md)	 - Inspect and edit stored CLI configuration
* [n8n credential](n8n_credential.md)	 - Manage node credentials without exposing secrets
* [n8n credential-policy](n8n_credential-policy.md)	 - Manage credential type availability policies
* [n8n data-table](n8n_data-table.md)	 - Manage data tables, their rows and their columns
* [n8n discover](n8n_discover.md)	 - List the API capabilities available to the current credential
* [n8n evaluation](n8n_evaluation.md)	 - Run and inspect workflow evaluations
* [n8n execution](n8n_execution.md)	 - Inspect, stop, retry and delete workflow executions
* [n8n folder](n8n_folder.md)	 - Manage the folders of a project
* [n8n git-connection](n8n_git-connection.md)	 - Manage the Git connection, its projects, and push/pull sync
* [n8n insight](n8n_insight.md)	 - Read aggregate execution insights
* [n8n ldap](n8n_ldap.md)	 - Manage licensed LDAP settings and synchronization
* [n8n log-stream](n8n_log-stream.md)	 - Manage licensed log streaming destinations
* [n8n node-policy](n8n_node-policy.md)	 - Manage node type availability policies
* [n8n oidc](n8n_oidc.md)	 - Manage licensed OIDC SSO settings
* [n8n otel](n8n_otel.md)	 - Manage OpenTelemetry tracing settings
* [n8n package](n8n_package.md)	 - Export and import n8n packages (beta)
* [n8n project](n8n_project.md)	 - Manage projects and their members
* [n8n promotion](n8n_promotion.md)	 - Manage promotion providers, environments, connections, and apply/promote sync
* [n8n rate-limit](n8n_rate-limit.md)	 - Manage Public API rate limits
* [n8n role](n8n_role.md)	 - Manage global and project roles
* [n8n role-mapping](n8n_role-mapping.md)	 - Manage identity-provider role-mapping rules
* [n8n saml](n8n_saml.md)	 - Manage licensed SAML SSO settings
* [n8n security-policy](n8n_security-policy.md)	 - Manage instance security policy
* [n8n source-control](n8n_source-control.md)	 - Preview, push, and pull source-controlled instance changes
* [n8n tag](n8n_tag.md)	 - Manage workflow tags
* [n8n update](n8n_update.md)	 - Update this CLI to the latest release
* [n8n user](n8n_user.md)	 - Manage instance users and global roles
* [n8n variable](n8n_variable.md)	 - Manage instance and project variables
* [n8n version](n8n_version.md)	 - Print build information
* [n8n workflow](n8n_workflow.md)	 - Manage workflows, their versions and their tags

