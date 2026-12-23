package create

import (
	"context"
	"fmt"

	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"
	"github.com/stackitcloud/stackit-cli/internal/pkg/spinner"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/spf13/cobra"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/telemetrylink/client"

	"github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api/wait"

	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
)

const (
	displayNameFlag = "display-name"
	descriptionFlag = "description"
)

type inputModel struct {
	*globalflags.GlobalFlagModel

	DisplayName *string
	Description *string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates a backflush job for the Telemetry Link of the specified project",
		Long:  "Creates a backflush job for the Telemetry Link of the specified project.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a backflush job with the display name "job-1" for the Telemetry Link for the globally set project`,
				`$ stackit beta telemetry-link project backflush-job create --display-name job-1`,
			),
			examples.NewExample(
				`Create a backflush job with a description`,
				`$ stackit beta telemetry-link project backflush-job create --display-name job-1 --description "Backflush job for project"`,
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

			prompt := fmt.Sprintf("Are you sure you want to create a backflush job for the Telemetry Link in project %q?", projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			req := buildRequest(ctx, model, apiClient.DefaultAPI)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("create Telemetry Link backflush job: %w", err)
			}

			// Wait for async operation, if async mode not enabled
			if !model.Async {
				err := spinner.Run(params.Printer, "Creating backflush job", func() error {
					_, err = wait.CreateProjectBackflushJobWaitHandler(ctx, apiClient.DefaultAPI, model.ProjectId, model.Region, resp.Id).WaitWithContext(ctx)
					return err
				})
				if err != nil {
					return fmt.Errorf("wait for Telemetry Link backflush job creation: %w", err)
				}
			}

			return outputResult(params.Printer, model.OutputFormat, projectLabel, model.Async, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().String(displayNameFlag, "", "Display name of the backflush job")
	cmd.Flags().String(descriptionFlag, "", "Description of the backflush job")
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &cliErr.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		DisplayName:     flags.FlagToStringPointer(p, cmd, displayNameFlag),
		Description:     flags.FlagToStringPointer(p, cmd, descriptionFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient telemetrylink.DefaultAPI) telemetrylink.ApiCreateProjectBackflushJobRequest {
	req := apiClient.CreateProjectBackflushJob(ctx, model.ProjectId, model.Region)

	return req.CreateProjectBackflushJobPayload(telemetrylink.CreateProjectBackflushJobPayload{
		DisplayName: model.DisplayName,
		Description: model.Description,
	})
}

func outputResult(p *print.Printer, outputFormat, projectLabel string, async bool, resp *telemetrylink.BackflushJobResponse) error {
	if resp == nil {
		return fmt.Errorf("create Telemetry Link backflush job response is empty")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		operationState := "Created"
		if async {
			operationState = "Triggered creation of"
		}

		p.Outputf("%s backflush job for Telemetry Link in project %q.\n\nID: %s\n", operationState, projectLabel, resp.Id)

		return nil
	})
}
