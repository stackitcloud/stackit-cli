## stackit identity group member list

Lists Identity group members

### Synopsis

Lists members of a STACKIT Identity group within an organization with optional sorting.

```
stackit identity group member list GROUP_ID [flags]
```

### Examples

```
  List all members of an Identity group
  $ stackit identity group member list "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"

  List members of an Identity group sorted descending
  $ stackit identity group member list "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --order-by "id desc"

  List up to 10 members of an Identity group in JSON format
  $ stackit identity group member list "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --limit 10 --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "stackit identity group member list"
      --limit int                Maximum number of entries to list
      --order-by string          Sort results by field and direction (e.g. "id desc")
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

* [stackit identity group member](./stackit_identity_group_member.md)	 - Provides functionality for Identity group members

