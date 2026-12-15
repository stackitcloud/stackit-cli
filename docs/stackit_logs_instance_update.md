## stackit logs instance update

Updates a Logs instance

### Synopsis

Updates a Logs instance.

```
stackit logs instance update INSTANCE_ID [flags]
```

### Examples

```
  Update the display name of the Logs instance with ID "xxx"
  $ stackit logs instance update xxx --display-name new-name

  Update the retention time of the Logs instance with ID "xxx"
  $ stackit logs instance update xxx --retention-days 40

  Update the ACL of the Logs instance with ID "xxx"
  $ stackit logs instance update xxx --acl 1.2.3.0/24

  Update the labels of the Logs instance with ID "xxx"
  $ stackit logs instance update xxx --labels "env=prod,team=sre"
```

### Options

```
      --acl strings             Access control list
      --description string      Description
      --display-name string     Display name
  -h, --help[=true|false]       Help for "stackit logs instance update"
      --labels stringToString   Labels in key=value format, separated by commas. Replaces all existing labels. Example: --labels "key1=value1,key2=value2". (default [])
      --retention-days int32    The days for how long the logs should be stored before being cleaned up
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

* [stackit logs instance](./stackit_logs_instance.md)	 - Provides functionality for Logs instances

