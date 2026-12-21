## stackit beta model-experiments instance delete

Deletes an AI Model Experiments instance

### Synopsis

Deletes an AI Model Experiments instance from a STACKIT project.

```
stackit beta model-experiments instance delete INSTANCE_ID [flags]
```

### Examples

```
  Delete an AI Model Experiments instance with ID "xxx"
  $ stackit beta model-experiments instance delete xxx
```

### Options

```
  -h, --help[=true|false]   Help for "stackit beta model-experiments instance delete"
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

* [stackit beta model-experiments instance](./stackit_beta_model-experiments_instance.md)	 - Provides functionality for AI Model Experiments instances

