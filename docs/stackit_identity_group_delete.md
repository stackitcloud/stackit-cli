## stackit identity group delete

Deletes an Identity group

### Synopsis

Deletes a STACKIT Identity group within an organization.

```
stackit identity group delete GROUP_ID [flags]
```

### Examples

```
  Delete an Identity group
  $ stackit identity group delete "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
```

### Options

```
  -h, --help[=true|false]        Help for "stackit identity group delete"
      --organization-id string   Organization ID
```

### Options inherited from parent commands

```
  -y, --assume-yes[=true|false]   If set, skips all confirmation prompts
      --async[=true|false]        If set, runs the command asynchronously
  -o, --output-format string      Output format, (one of: [json, pretty, none, yaml])
  -p, --project-id string         Project ID
      --region string             Target region for region-specific requests
      --verbosity string          Verbosity of the CLI, (one of: [debug, info, warning, error]) (default "info")
```

### SEE ALSO

* [stackit identity group](./stackit_identity_group.md)	 - Provides functionality for STACKIT Identity groups

