## stackit identity group list

Lists all groups

### Synopsis

Lists groups for a specific organization with optional filtering and pagination.

```
stackit identity group list [flags]
```

### Examples

```
  List all groups in organization "xxx"
  $ stackit identity group list --organization-id xxx

  Filter groups by display name and sort descending
  $ stackit identity group list --organization-id xxx --display-name developers --order-by "displayName desc"

  List up to 10 groups in JSON format
  $ stackit identity group list --organization-id xxx --limit 10 -o json
```

### Options

```
      --display-name string      Filter groups by their display name
  -h, --help[=true|false]        Help for "stackit identity group list"
      --limit int                Maximum number of entries to list
      --order-by string          Sort results by a specific field and direction (e.g. "displayName desc")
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

