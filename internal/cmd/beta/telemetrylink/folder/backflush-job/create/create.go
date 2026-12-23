package create

import (
	"context"
	"fmt"

	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"

	rmClient "github.com/stackitcloud/stackit-cli/internal/pkg/services/resourcemanager/client"
	rmUtils "github.com/stackitcloud/stackit-cli/internal/pkg/services/resourcemanager/utils"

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
	folderIdFlag    = "folder-id"
)

type inputModel struct {
	*globalflags.GlobalFlagModel

	DisplayName *string
	Description *string
	FolderId    string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates a backflush job for the Telemetry Link of the specified folder",
		Long:  "Creates a backflush job for the Telemetry Link of the specified folder.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a backflush job with the display name "job-1" for the Telemetry Link for the folder with ID "xxx"`,
				`$ stackit beta telemetry-link folder backflush-job create --folder-id xxx --display-name job-1`,
			),
			examples.NewExample(
				`Create a backflush job with a description for the folder with ID "xxx"`,
				`$ stackit beta telemetry-link folder backflush-job create --folder-id xxx --display-name job-1 --description "Backflush job for folder"`,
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

			var folderLabel string

			rmApiClient, err := rmClient.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get folder name: %v", err)
			}

			folderLabel, err = rmUtils.GetFolderName(ctx, rmApiClient.DefaultAPI, model.FolderId)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get folder name: %v", err)

				folderLabel = model.FolderId
			}

			prompt := fmt.Sprintf("Are you sure you want to create a backflush job for the Telemetry Link in folder %q?", folderLabel)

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
					_, err = wait.CreateFolderBackflushJobWaitHandler(ctx, apiClient.DefaultAPI, model.FolderId, model.Region, resp.Id).WaitWithContext(ctx)
					return err
				})
				if err != nil {
					return fmt.Errorf("wait for Telemetry Link backflush job creation: %w", err)
				}
			}

			return outputResult(params.Printer, model.OutputFormat, folderLabel, model.Async, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().String(displayNameFlag, "", "Display name of the backflush job")
	cmd.Flags().String(descriptionFlag, "", "Description of the backflush job")
	cmd.Flags().Var(flags.UUIDFlag(), folderIdFlag, "STACKIT folder ID associated with the Telemetry Link resource")

	err := flags.MarkFlagsRequired(cmd, folderIdFlag)
	cobra.CheckErr(err)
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
		FolderId:        flags.FlagToStringValue(p, cmd, folderIdFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient telemetrylink.DefaultAPI) telemetrylink.ApiCreateFolderBackflushJobRequest {
	req := apiClient.CreateFolderBackflushJob(ctx, model.FolderId, model.Region)

	return req.CreateFolderBackflushJobPayload(telemetrylink.CreateFolderBackflushJobPayload{
		DisplayName: model.DisplayName,
		Description: model.Description,
	})
}

func outputResult(p *print.Printer, outputFormat, folderLabel string, async bool, resp *telemetrylink.BackflushJobResponse) error {
	if resp == nil {
		return fmt.Errorf("create Telemetry Link backflush job response is empty")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		operationState := "Created"
		if async {
			operationState = "Triggered creation of"
		}

		p.Outputf("%s backflush job for Telemetry Link in folder %q.\n\nID: %s\n", operationState, folderLabel, resp.Id)

		return nil
	})
}
