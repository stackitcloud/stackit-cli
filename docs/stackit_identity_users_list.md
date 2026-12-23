## stackit identity users list

Lists Identity users

### Synopsis

Lists STACKIT Identity users within an organization with optional filtering and sorting.

```
stackit identity users list [flags]
```

### Examples

```
  List all Identity users in an organization
  $ stackit identity user list --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"

  List Identity users filtered by display name and sorted descending
  $ stackit identity user list --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "Jane" --order-by "displayName desc"

  List up to 10 Identity users in JSON format
  $ stackit identity user list --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --limit 10 --output-format json
```

### Options

```
      --display-name string      Filter users by their display name
  -h, --help[=true|false]        Help for "stackit identity users list"
      --limit int                Maximum number of entries to list
      --order-by string          Sort results by field and direction (e.g. "displayName desc")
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

* [stackit identity users](./stackit_identity_users.md)	 - Provides functionality for STACKIT Identity

