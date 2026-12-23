## stackit identity users describe

Shows details of an Identity user

### Synopsis

Shows details of a specific STACKIT Identity user by ID within an organization.

```
stackit identity users describe USER_ID [flags]
```

### Examples

```
  Get details of an Identity user
  $ stackit identity user describe "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"

  Get details of an Identity user in JSON format
  $ stackit identity user describe "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "stackit identity users describe"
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

