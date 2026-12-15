## stackit beta model-experiments token delete

Deletes an AI Model Experiments instance token

### Synopsis

Deletes an auth token from an AI Model Experiments instance.

```
stackit beta model-experiments token delete TOKEN_ID [flags]
```

### Examples

```
  Delete auth token with ID "xxx" in instance "yyy"
  $ stackit beta model-experiments token delete xxx --instance-id yyy
```

### Options

```
  -h, --help[=true|false]    Help for "stackit beta model-experiments token delete"
      --instance-id string   ID of the instance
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

* [stackit beta model-experiments token](./stackit_beta_model-experiments_token.md)	 - Provides functionality for AI Model Experiments instance tokens

