## stackit identity group member update

Updates Identity group members

### Synopsis

Replaces the members of a STACKIT Identity group within an organization.

```
stackit identity group member update GROUP_ID [flags]
```

### Examples

```
  Set user members for an Identity group
  $ stackit identity group member update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --user-ids "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy"

  Set users, nested groups, and service accounts as members of an Identity group
  $ stackit identity group member update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --user-ids "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy" --group-ids "zzzzzzzz-zzzz-zzzz-zzzz-zzzzzzzzzzzz" --service-account-ids "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"

  Update members of an Identity group and output the result in JSON format
  $ stackit identity group member update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --user-ids "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy" --output-format json
```

### Options

```
      --group-ids strings             Group IDs to include as group members
  -h, --help[=true|false]             Help for "stackit identity group member update"
      --organization-id string        Organization ID
      --service-account-ids strings   Service account IDs to include as group members
      --user-ids strings              User IDs to include as group members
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

