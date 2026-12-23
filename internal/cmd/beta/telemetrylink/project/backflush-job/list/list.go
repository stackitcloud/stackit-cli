package list

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/stackitcloud/stackit-sdk-go/core/experimental/paginate"
	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/services/telemetrylink/client"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

const (
	limitFlag = "limit"

	// maxPageSize is the maximum number of items the API returns per page.
	maxPageSize = 100
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	Limit *int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists all backflush jobs for the Telemetry Link of the specified project",
		Long:  "Lists all backflush jobs for the Telemetry Link of the specified project.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Lists all backflush jobs of the Telemetry Link for the globally set project`,
				"$ stackit beta telemetry-link project backflush-job list",
			),
			examples.NewExample(
				`Lists all backflush jobs in JSON format`,
				"$ stackit beta telemetry-link project backflush-job list --output-format json",
			),
			examples.NewExample(
				`Lists up to 10 backflush jobs`,
				"$ stackit beta telemetry-link project backflush-job list --limit 10",
			),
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

			projectLabel, err := projectname.GetProjectName(ctx, params.Printer, params.CliVersion, cmd)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

				projectLabel = model.ProjectId
			}

			items, err := fetchBackflushJobs(ctx, model, apiClient.DefaultAPI)
			if err != nil {
				return err
			}

			return outputResult(params.Printer, model.OutputFormat, items, projectLabel)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Int64(limitFlag, 0, "Maximum number of entries to list")
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &cliErr.ProjectIdError{}
	}

	limit := flags.FlagToInt64Pointer(p, cmd, limitFlag)
	if limit != nil && *limit < 1 {
		return nil, &cliErr.FlagValidationError{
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

func buildRequest(ctx context.Context, model *inputModel, apiClient telemetrylink.DefaultAPI) telemetrylink.ApiListProjectBackflushJobsRequest {
	return apiClient.ListProjectBackflushJobs(ctx, model.ProjectId, model.Region)
}

// listBackflushJobsResponse adapts telemetrylink.ListBackflushJobsResponse to paginate.Response,
// since the generated type names its list field after the resource (AIP-158) instead of "Items".
type listBackflushJobsResponse struct {
	*telemetrylink.ListBackflushJobsResponse
}

func (r listBackflushJobsResponse) GetItems() []telemetrylink.BackflushJobResponse {
	return r.GetBackflushJobs()
}

// listBackflushJobsAdapter adapts telemetryrouter.ApiListAccessTokensRequest to paginate.Request.
type listBackflushJobsAdapter struct {
	request telemetrylink.ApiListProjectBackflushJobsRequest
}

func (a *listBackflushJobsAdapter) PageSize(pageSize int32) *listBackflushJobsAdapter {
	a.request = a.request.PageSize(pageSize)
	return a
}

func (a *listBackflushJobsAdapter) PageToken(pageToken string) *listBackflushJobsAdapter {
	a.request = a.request.PageToken(pageToken)
	return a
}

func (a *listBackflushJobsAdapter) Execute() (listBackflushJobsResponse, error) {
	resp, err := a.request.Execute()
	if err != nil {
		return listBackflushJobsResponse{}, err
	}

	return listBackflushJobsResponse{resp}, nil
}

func fetchBackflushJobs(ctx context.Context, model *inputModel, apiClient telemetrylink.DefaultAPI) ([]telemetrylink.BackflushJobResponse, error) {
	opts := []paginate.Option{paginate.WithPageSize(maxPageSize)}
	if model.Limit != nil {
		opts = append(opts, paginate.WithLimit(int(*model.Limit))) // nolint:gosec // bounded by prior validation, cannot overflow int
	}

	request := &listBackflushJobsAdapter{request: buildRequest(ctx, model, apiClient)}

	items, err := paginate.All(request, opts...)
	if err != nil {
		return nil, fmt.Errorf("list backflush jobs for Telemetry Link: %w", err)
	}

	if items == nil {
		items = []telemetrylink.BackflushJobResponse{}
	}

	return items, nil
}

func outputResult(p *print.Printer, outputFormat string, jobs []telemetrylink.BackflushJobResponse, projectLabel string) error {
	return p.OutputResult(outputFormat, jobs, func() error {
		if len(jobs) == 0 {
			p.Outputf("No jobs found for Telemetry Link in the project %q\n", projectLabel)
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "DISPLAY NAME", "STATUS", "CREATE TIME")

		for _, job := range jobs {
			table.AddRow(
				job.Id,
				utils.PtrString(job.DisplayName),
				job.Status,
				utils.ConvertTimePToDateTimeString(&job.CreateTime),
			)
			table.AddSeparator()
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
