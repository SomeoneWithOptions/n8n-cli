## n8n agent update

Replace the configuration of an Agent

### Synopsis

Replace the configuration (name, model, instructions, ...) of one Agent.
Start with 'n8n agent get AGENT_ID --output json > agent.json', edit config,
then pass the file with --input. The document may also be {"config": ...,
"baseConfigHash": ...}. Only config is written: name, tools, and the other
fields the server manages are not changed by this command; they are dropped
and reported on stderr. Any other field is an error.

The configHash you read is the concurrency token, sent as baseConfigHash:
if the configuration changed since, the server answers 409 and writes
nothing. --base-config-hash overrides the token in --input; an empty value
sends null, for an Agent that had no configuration when you read it.
--input - requires --yes. Requires agent:update and n8n 2.50 or later.

```
n8n agent update <agent-id> [flags]
```

### Examples

```
  n8n agent get AGENT_ID --output json > agent.json
  n8n agent update AGENT_ID --input agent.json
  n8n agent update AGENT_ID --input config.json --base-config-hash HASH --output json
```

### Options

```
      --base-config-hash string   configHash read from 'n8n agent get'; overrides baseConfigHash or configHash in --input, empty sends null (default: the --input value)
      --context string            saved context name to use (falls back to N8N_CONTEXT, then the saved current context; see 'n8n config context list')
  -h, --help                      help for update
      --input string              update document JSON file path, or - for stdin, maximum 1 MiB: an 'agent get' result or {config, baseConfigHash} (required; - requires --yes)
      --output string             output format: text or json (JSON is the updated Agent) (default "text")
      --url string                instance URL override, e.g. https://n8n.example.com (falls back to N8N_URL, then the selected context URL)
      --yes                       confirm reading the document from stdin (required with --input -)
```

### SEE ALSO

* [n8n agent](n8n_agent.md)	 - Manage Agents

