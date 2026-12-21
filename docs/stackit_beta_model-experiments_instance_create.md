## stackit beta model-experiments instance create

Creates an AI Model Experiments instance

### Synopsis

Creates an AI Model Experiments (MLflow) instance in your STACKIT project.

```
stackit beta model-experiments instance create [flags]
```

### Examples

```
  Create an AI Model Experiments instance with name "my-tracking"
  $ stackit beta model-experiments instance create --name my-tracking

  Create an instance with a description, labels, and deleted experiment retention
  $ stackit beta model-experiments instance create --name my-tracking --description "team tracking server" --labels env=prod,team=ml --deleted-experiment-retention 30d
```

### Options

```
      --deleted-experiment-retention string   Retention period for deleted experiments before permanent purge, e.g. "30d" (min 1d, max 90d)
      --description string                    Instance description
  -h, --help[=true|false]                     Help for "stackit beta model-experiments instance create"
      --labels stringToString                 Labels are comma-separated key-value string pairs, e.g. "--labels env=prod,team=ml" (default [])
  -n, --name string                           Instance name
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

