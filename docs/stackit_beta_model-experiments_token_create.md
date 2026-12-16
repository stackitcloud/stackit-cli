## stackit beta model-experiments token create

Creates an AI Model Experiments instance token

### Synopsis

Creates an auth token for an AI Model Experiments instance.

```
stackit beta model-experiments token create [flags]
```

### Examples

```
  Create an auth token with the name "my-token" for the instance "xxx"
  $ stackit beta model-experiments token create --instance-id xxx --name my-token

  Create an auth token with a description, labels, and time to live
  $ stackit beta model-experiments token create --instance-id xxx --name my-token --description "service token" --labels env=prod,team=ml --ttl-duration 5h30m40s
```

### Options

```
      --description string      Token description
  -h, --help[=true|false]       Help for "stackit beta model-experiments token create"
      --instance-id string      ID of the instance
      --labels stringToString   Labels are comma-separated key-value string pairs, e.g. "--labels env=prod,team=ml" (default [])
      --name string             Token name
      --ttl-duration string     Maximum allowed duration is 6 months. If not set, defaults to 6 months. Format example: "4320h" or "5h30m40s"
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

