## stackit identity group update

Updates an Identity group

### Synopsis

Updates a STACKIT Identity group within an organization.

```
stackit identity group update GROUP_ID [flags]
```

### Examples

```
  Update the display name of an Identity group
  $ stackit identity group update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "platform-team"

  Update the description of an Identity group
  $ stackit identity group update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --description "Platform engineering team"

  Update an Identity group and output the result in JSON format
  $ stackit identity group update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "platform-team" --output-format json
```

### Options

```
      --description string       Description of the group
      --display-name string      Display name of the group
  -h, --help[=true|false]        Help for "stackit identity group update"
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

