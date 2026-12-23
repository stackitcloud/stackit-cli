package describe

import (
	"context"
	"fmt"

	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/telemetrylink/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

const (
	backflushJobIdArg = "BACKFLUSH_JOB_ID"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	BackflushJobId string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("describe %s", backflushJobIdArg),
		Short: "Shows details of a backflush job for the Telemetry Link of the specified project",
		Long:  "Shows details of a backflush job for the Telemetry Link of the specified project.",
		Args:  args.SingleArg(backflushJobIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Show details of a backflush job with ID "xxx" of the Telemetry Link for the globally set project`,
				"$ stackit beta telemetry-link project backflush-job describe xxx",
			),
			examples.NewExample(
				`Show details of a backflush job with ID "xxx" in JSON format`,
				"$ stackit beta telemetry-link project backflush-job describe xxx --output-format json",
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

			// Call API
			req := buildRequest(ctx, model, apiClient.DefaultAPI)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("read Telemetry Link backflush job: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
		},
	}

	return cmd
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	backflushJobId := inputArgs[0]

	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &cliErr.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		BackflushJobId:  backflushJobId,
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient telemetrylink.DefaultAPI) telemetrylink.ApiGetProjectBackflushJobRequest {
	return apiClient.GetProjectBackflushJob(ctx, model.ProjectId, model.Region, model.BackflushJobId)
}

func outputResult(p *print.Printer, outputFormat string, job *telemetrylink.BackflushJobResponse) error {
	if job == nil {
		return fmt.Errorf("backflush job cannot be nil")
	}

	return p.OutputResult(outputFormat, job, func() error {
		table := tables.NewTable()
		table.AddRow("ID", job.Id)
		table.AddSeparator()
		table.AddRow("DISPLAY NAME", utils.PtrString(job.DisplayName))
		table.AddSeparator()
		table.AddRow("DESCRIPTION", utils.PtrString(job.Description))
		table.AddSeparator()
		table.AddRow("STATUS", job.Status)
		table.AddSeparator()
		table.AddRow("CREATE TIME", utils.ConvertTimePToDateTimeString(&job.CreateTime))

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
