package plans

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
		Use:        "plans",
		Deprecated: "\nCommand `stackit redis plans` is deprecated and will be removed after 2027-08-31. Please use `stackit valkey plans` instead.",
		Short:      "Lists all Redis service plans",
		Long:       "Lists all Redis service plans.",
		Args:       args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List all Redis service plans`,
				"$ stackit redis plans"),
			examples.NewExample(
				`List all Redis service plans in JSON format`,
				"$ stackit redis plans --output-format json"),
			examples.NewExample(
				`List up to 10 Redis service plans`,
				"$ stackit redis plans --limit 10"),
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
				return fmt.Errorf("get Redis service plans: %w", err)
			}

			plans := resp.Offerings
			if len(plans) == 0 {
				projectLabel, err := projectname.GetProjectName(ctx, params.Printer, params.Clients.ResourcemanagerV0Client, cmd)
				if err != nil {
					params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

					projectLabel = model.ProjectId
				}

				params.Printer.Info("No plans found for project %q\n", projectLabel)

				return nil
			}

			// Truncate output
			if model.Limit != nil && len(plans) > int(*model.Limit) {
				plans = plans[:*model.Limit]
			}

			return outputResult(params.Printer, model.OutputFormat, plans)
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
		Limit:           limit,
	}

	p.DebugInputModel(model)

	return &model, nil
}

// Deprecated: Will be removed after 2027-08-31.
func buildRequest(ctx context.Context, model *inputModel, apiClient *redis.APIClient) redis.ApiListOfferingsRequest {
	req := apiClient.DefaultAPI.ListOfferings(ctx, model.ProjectId, model.Region)
	return req
}

// Deprecated: Will be removed after 2027-08-31.
func outputResult(p *print.Printer, outputFormat string, plans []redis.Offering) error {
	return p.OutputResult(outputFormat, plans, func() error {
		table := tables.NewTable()
		table.SetHeader("OFFERING NAME", "VERSION", "ID", "NAME", "DESCRIPTION")

		for i := range plans {
			o := plans[i]
			if o.Plans != nil {
				for j := range o.Plans {
					plan := (o.Plans)[j]
					table.AddRow(
						o.Name,
						o.Version,
						plan.Id,
						plan.Name,
						plan.Description,
					)
				}

				table.AddSeparator()
			}
		}

		table.EnableAutoMergeOnColumns(1, 2)

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
