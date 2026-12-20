## stackit identity group create

Creates an Identity group

### Synopsis

Creates a STACKIT Identity group within an organization.

```
stackit identity group create [flags]
```

### Examples

```
  Create an Identity group with display name "developers"
  $ stackit identity group create --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "developers"

  Create an Identity group with display name and description
  $ stackit identity group create --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "developers" --description "Core engineering team"

  Create an Identity group and output the result in JSON format
  $ stackit identity group create --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "developers" --output-format json
```

### Options

```
      --description string       Description of the group
      --display-name string      Display name of the group
  -h, --help[=true|false]        Help for "stackit identity group create"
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

