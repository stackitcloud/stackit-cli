package list

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/spf13/cobra"
	loadbalancer "github.com/stackitcloud/stackit-sdk-go/services/loadbalancer/v2api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/load-balancer/client"
	lbUtils "github.com/stackitcloud/stackit-cli/internal/pkg/services/load-balancer/utils"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

const (
	instanceIdFlag = "instance-id"
	limitFlag      = "limit"
	usedFlag       = "used"
	unusedFlag     = "unused"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	Limit  *int64
	Used   bool
	Unused bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists observability credentials for Load Balancer",
		Long:  "Lists observability credentials for Load Balancer.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List all Load Balancer observability credentials`,
				"$ stackit load-balancer observability-credentials list"),
			examples.NewExample(
				`List all observability credentials being used by Load Balancer`,
				"$ stackit load-balancer observability-credentials list --used"),
			examples.NewExample(
				`List all observability credentials not being used by Load Balancer`,
				"$ stackit load-balancer observability-credentials list --unused"),
			examples.NewExample(
				`List all Load Balancer observability credentials in JSON format`,
				"$ stackit load-balancer observability-credentials list --output-format json"),
			examples.NewExample(
				`List up to 10 Load Balancer observability credentials`,
				"$ stackit load-balancer observability-credentials list --limit 10"),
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

			projectLabel, err := projectname.GetProjectName(ctx, params.Printer, params.Clients.ResourcemanagerV0Client, cmd)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

				projectLabel = model.ProjectId
			}

			// Call API
			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("list Load Balancer observability credentials: %w", err)
			}

			credentials := resp.Credentials

			filterOp, err := getFilterOp(model.Used, model.Unused)
			if err != nil {
				return err
			}

			filteredCredentials, err := lbUtils.FilterCredentials(ctx, apiClient.DefaultAPI, credentials, model.ProjectId, model.Region, filterOp)
			if err != nil {
				return fmt.Errorf("filter credentials: %w", err)
			}

			if filteredCredentials != nil { // lbUtils.FilterCredentials can return nil with no error, if credentials is an empty slice and filterOp is not 0 (if either the --used or the --unused is set)
				credentials = filteredCredentials
			}

			// Truncate output
			if model.Limit != nil && len(credentials) > int(*model.Limit) {
				credentials = credentials[:*model.Limit]
			}

			opLabel := "No"
			if model.Used {
				opLabel += " used"
			} else if model.Unused {
				opLabel += " unused"
			}

			return outputResult(params.Printer, model.OutputFormat, projectLabel, opLabel, credentials)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Int64(limitFlag, 0, "Maximum number of entries to list")
	cmd.Flags().Bool(usedFlag, false, "List only credentials being used by a Load Balancer")
	cmd.Flags().Bool(unusedFlag, false, "List only credentials not being used by a Load Balancer")

	cmd.MarkFlagsMutuallyExclusive(usedFlag, unusedFlag)
}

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
		Used:            flags.FlagToBoolValue(p, cmd, usedFlag),
		Unused:          flags.FlagToBoolValue(p, cmd, unusedFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *loadbalancer.APIClient) loadbalancer.ApiListCredentialsRequest {
	req := apiClient.DefaultAPI.ListCredentials(ctx, model.ProjectId, model.Region)
	return req
}

func outputResult(p *print.Printer, outputFormat, projectLabel, opLabel string, credentials []loadbalancer.CredentialsResponse) error {
	return p.OutputResult(outputFormat, credentials, func() error {
		if len(credentials) == 0 {
			p.Outputf("%s observability credentials found for Load Balancer on project %q\n", opLabel, projectLabel)
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("REFERENCE", "DISPLAY NAME", "USERNAME")

		for i := range credentials {
			c := credentials[i]
			table.AddRow(utils.PtrString(c.CredentialsRef), utils.PtrString(c.DisplayName), utils.PtrString(c.Username))
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}

func getFilterOp(used, unused bool) (int, error) {
	// should not happen, cobra handles this
	if used && unused {
		return 0, fmt.Errorf("used and unused flags are mutually exclusive")
	}

	if !used && !unused {
		return lbUtils.OP_FILTER_NOP, nil
	}

	if used {
		return lbUtils.OP_FILTER_USED, nil
	}

	return lbUtils.OP_FILTER_UNUSED, nil
}
