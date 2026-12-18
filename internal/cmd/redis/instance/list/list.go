package list

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/spf13/cobra"
	redis "github.com/stackitcloud/stackit-sdk-go/services/redis/v2api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/redis/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

const (
	// Deprecated: Will be removed after 2027-08-31.
	limitFlag = "limit"
)

// Deprecated: Will be removed after 2027-08-31.
type inputModel struct {
	*globalflags.GlobalFlagModel
	Limit *int64
}

// Deprecated: Will be removed after 2027-08-31.
func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:        "list",
		Short:      "Lists all Redis instances",
		Long:       "Lists all Redis instances.",
		Deprecated: "\nCommand `stackit redis instance list` is deprecated and will be removed after 2027-08-31. Please use `stackit valkey instance list` instead.",
		Args:       args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List all Redis instances`,
				"$ stackit redis instance list"),
			examples.NewExample(
				`List all Redis instances in JSON format`,
				"$ stackit redis instance list --output-format json"),
			examples.NewExample(
				`List up to 10 Redis instances`,
				"$ stackit redis instance list --limit 10"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			// Configure API client
			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			// Call API
			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("get Redis instances: %w", err)
			}

			instances := resp.Instances

			// Truncate output
			if model.Limit != nil && len(instances) > int(*model.Limit) {
				instances = instances[:*model.Limit]
			}

			projectLabel := model.ProjectId
			if len(instances) == 0 {
				projectLabel, err = projectname.GetProjectName(ctx, params.Printer, params.Clients.ResourcemanagerV0Client, cmd)
				if err != nil {
					params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)
				}
			}

			return outputResult(params.Printer, model.OutputFormat, projectLabel, instances)
		},
	}

	configureFlags(cmd)

	return cmd
}

// Deprecated: Will be removed after 2027-08-31.
func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Int64(limitFlag, 0, "Maximum number of entries to list")
}

// Deprecated: Will be removed after 2027-08-31.
func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	limit := flags.FlagToInt64Pointer(p, cmd, limitFlag)
	if limit != nil && *limit < 1 {
		return nil, &errors.FlagValidationError{
			Flag:    limitFlag,
			Details: "must be greater than 0",
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		Limit:           flags.FlagToInt64Pointer(p, cmd, limitFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

// Deprecated: Will be removed after 2027-08-31.
func buildRequest(ctx context.Context, model *inputModel, apiClient *redis.APIClient) redis.ApiListInstancesRequest {
	req := apiClient.DefaultAPI.ListInstances(ctx, model.ProjectId, model.Region)
	return req
}

// Deprecated: Will be removed after 2027-08-31.
func outputResult(p *print.Printer, outputFormat, projectLabel string, instances []redis.Instance) error {
	return p.OutputResult(outputFormat, instances, func() error {
		if len(instances) == 0 {
			p.Outputf("No instances found for project %q\n", projectLabel)
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "NAME", "LAST OPERATION TYPE", "LAST OPERATION STATE")

		for i := range instances {
			instance := instances[i]

			var (
				lastOperationType, lastOperationState string
			)

			lastOperationType = string(instance.LastOperation.Type)
			lastOperationState = string(instance.LastOperation.State)
			table.AddRow(
				utils.PtrString(instance.InstanceId),
				instance.Name,
				lastOperationType,
				lastOperationState,
			)
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
