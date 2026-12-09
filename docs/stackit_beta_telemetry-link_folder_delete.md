## stackit beta telemetry-link folder delete

Deletes the given Telemetry Link within the specified folder

### Synopsis

Deletes the given Telemetry Link within the specified folder.

```
stackit beta telemetry-link folder delete [flags]
```

### Examples

```
  Delete the Telemetry Link for folder with ID "xxx"
  $ stackit beta telemetry-link folder delete --folder-id xxx
```

### Options

```
      --folder-id string    STACKIT folder ID associated with the Telemetry Link resource
  -h, --help[=true|false]   Help for "stackit beta telemetry-link folder delete"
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

* [stackit beta telemetry-link folder](./stackit_beta_telemetry-link_folder.md)	 - Provides functionality for Telemetry Link within the folder

