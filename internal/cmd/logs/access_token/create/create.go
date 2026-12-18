package create

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	logs "github.com/stackitcloud/stackit-sdk-go/services/logs/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/logs/client"
	logsUtils "github.com/stackitcloud/stackit-cli/internal/pkg/services/logs/utils"

	"github.com/spf13/cobra"
)

const (
	displayNameFlag = "display-name"
	instanceIdFlag  = "instance-id"
	lifetimeFlag    = "lifetime"
	descriptionFlag = "description"
	permissionsFlag = "permissions"
	labelsFlag      = "labels"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	InstanceId  string
	Description *string
	DisplayName string
	Lifetime    *int32
	Permissions []string
	Labels      *map[string]string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates a Logs access token",
		Long:  "Creates a Logs access token.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a access token with the display name "access-token-1" for the instance "xxx" with read and write permissions`,
				`$ stackit logs access-token create --display-name access-token-1 --instance-id xxx --permissions read,write`,
			),
			examples.NewExample(
				`Create a write only access token with a description`,
				`$ stackit logs access-token create --display-name access-token-2 --instance-id xxx --permissions write --description "Access token for service"`,
			),
			examples.NewExample(
				`Create a read only access token which expires in 30 days`,
				`$ stackit logs access-token create --display-name access-token-3 --instance-id xxx --permissions read --lifetime 30`,
			),
			examples.NewExample(
				`Create a read only access token with labels`,
				`$ stackit logs access-token create --display-name access-token-4 --instance-id xxx --permissions read --labels "env=prod,team=sre"`,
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

			projectLabel, err := projectname.GetProjectName(ctx, params.Printer, params.Clients.ResourcemanagerV0Client, cmd)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

				projectLabel = model.ProjectId
			} else if projectLabel == "" {
				projectLabel = model.ProjectId
			}

			instanceLabel, err := logsUtils.GetInstanceName(ctx, apiClient.DefaultAPI, model.ProjectId, model.Region, model.InstanceId)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get instance name: %v", err)

				instanceLabel = model.InstanceId
			}

			prompt := fmt.Sprintf("Are you sure you want to create a access token for the Logs instance %q in the project %q?", instanceLabel, projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("create Logs access-token : %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, instanceLabel, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), instanceIdFlag, "ID of the Logs instance")
	cmd.Flags().String(displayNameFlag, "", "Display name for the access token")
	cmd.Flags().String(descriptionFlag, "", "Description of the access token")
	cmd.Flags().Int32(lifetimeFlag, 0, "Lifetime of the access token in days [1 - 180]")
	cmd.Flags().StringSlice(permissionsFlag, []string{}, `Permissions of the access token ["read" "write"]`)
	cmd.Flags().StringToString(labelsFlag, nil, `Labels in key=value format, separated by commas. Example: --labels "key1=value1,key2=value2".`)

	err := flags.MarkFlagsRequired(cmd, instanceIdFlag, displayNameFlag, permissionsFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &cliErr.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		DisplayName:     flags.FlagToStringValue(p, cmd, displayNameFlag),
		InstanceId:      flags.FlagToStringValue(p, cmd, instanceIdFlag),
		Description:     flags.FlagToStringPointer(p, cmd, descriptionFlag),
		Lifetime:        flags.FlagToInt32Pointer(p, cmd, lifetimeFlag),
		Permissions:     flags.FlagToStringSliceValue(p, cmd, permissionsFlag),
		Labels:          flags.FlagToStringToStringPointer(p, cmd, labelsFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *logs.APIClient) logs.ApiCreateAccessTokenRequest {
	req := apiClient.DefaultAPI.CreateAccessToken(ctx, model.ProjectId, model.Region, model.InstanceId)

	return req.CreateAccessTokenPayload(logs.CreateAccessTokenPayload{
		Description: model.Description,
		DisplayName: model.DisplayName,
		Lifetime:    model.Lifetime,
		Labels:      model.Labels,
		Permissions: utils.Map(model.Permissions, func(t string) logs.PermissionsInner {
			return logs.PermissionsInner(t)
		}),
	})
}

func outputResult(p *print.Printer, outputFormat, instanceLabel string, accessToken *logs.AccessToken) error {
	if accessToken == nil {
		return fmt.Errorf("access token cannot be nil")
	}

	return p.OutputResult(outputFormat, accessToken, func() error {
		p.Outputf("Created access token for Logs instance %q.\n\nID: %s\nToken: %s\n", instanceLabel, accessToken.Id, utils.PtrValue(accessToken.AccessToken))
		return nil
	})
}
