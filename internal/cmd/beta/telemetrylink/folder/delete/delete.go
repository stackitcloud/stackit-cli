package delete

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api/wait"

	rmUtils "github.com/stackitcloud/stackit-cli/internal/pkg/services/resourcemanager/utils"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	rmClient "github.com/stackitcloud/stackit-cli/internal/pkg/services/resourcemanager/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/telemetrylink/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/spinner"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/spf13/cobra"
	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"
)

const (
	folderIdFlag = "folder-id"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	FolderId string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Deletes the given Telemetry Link within the specified folder",
		Long:  "Deletes the given Telemetry Link within the specified folder.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Delete the Telemetry Link for folder with ID "xxx"`,
				"$ stackit beta telemetry-link folder delete --folder-id xxx"),
		),
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := context.Background()
			model, err := parseInput(params.Printer, cmd)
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
				folderLabel = model.FolderId
			}

			folderLabel, err = rmUtils.GetFolderName(ctx, rmApiClient.DefaultAPI, model.FolderId)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get folder name: %v", err)
			}

			if folderLabel == "" {
				folderLabel = model.FolderId
			}

			prompt := fmt.Sprintf("Are you sure you want to delete the Telemetry Link for folder %q?", folderLabel)
			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			req := buildRequest(ctx, model, apiClient)

			err = req.Execute()
			if err != nil {
				return fmt.Errorf("delete Telemetry Link for folder: %w", err)
			}

			// Wait for async operation, if async mode not enabled
			if !model.Async {
				err := spinner.Run(params.Printer, "Deleting Telemetry Link for folder", func() error {
					_, err = wait.DeleteFolderTelemetryLinkWaitHandler(ctx, apiClient.DefaultAPI, model.FolderId, model.Region).WaitWithContext(ctx)
					return err
				})
				if err != nil {
					return fmt.Errorf("wait for Telemetry Link deletion: %w", err)
				}
			}

			operationState := "Deleted"
			if model.Async {
				operationState = "Triggered deletion of"
			}
			params.Printer.Outputf("%s telemetry link for folder %q. \n", operationState, folderLabel)

			return nil
		},
	}
	configureFlags(cmd)
	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), folderIdFlag, "STACKIT folder ID associated with the Telemetry Link resource")

	err := flags.MarkFlagsRequired(cmd, folderIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.Region == "" {
		return nil, &cliErr.RegionError{}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		FolderId:        flags.FlagToStringValue(p, cmd, folderIdFlag),
	}

	p.DebugInputModel(model)
	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *telemetrylink.APIClient) telemetrylink.ApiDeleteFolderTelemetryLinkRequest {
	return apiClient.DefaultAPI.DeleteFolderTelemetryLink(ctx, model.FolderId, model.Region)
}
