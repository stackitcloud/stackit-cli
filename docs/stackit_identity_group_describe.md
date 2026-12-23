## stackit identity group describe

Shows details of a group

### Synopsis

Shows details of a specific group by its ID within an organization.

```
stackit identity group describe GROUP_ID [flags]
```

### Examples

```
  Get details of an Identity group
  $ stackit identity group describe yyy --organization-id xxx

  Get details of an Identity group in JSON format
  $ stackit identity group describe "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "stackit identity group describe"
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

