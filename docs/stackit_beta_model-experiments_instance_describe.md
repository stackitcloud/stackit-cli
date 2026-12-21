## stackit beta model-experiments instance describe

Shows details of an AI Model Experiments instance

### Synopsis

Shows details of an AI Model Experiments instance in a STACKIT project.

```
stackit beta model-experiments instance describe INSTANCE_ID [flags]
```

### Examples

```
  Show details of an AI Model Experiments instance with ID "xxx"
  $ stackit beta model-experiments instance describe xxx

  Get details of an AI Model Experiments instance with ID "xxx" in JSON format
  $ stackit beta model-experiments instance describe xxx --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "stackit beta model-experiments instance describe"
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

