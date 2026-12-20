package update

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	pkgErrors "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/identity/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

const (
	groupIdArg = "GROUP_ID"

	organizationIdFlag = "organization-id"
	displayNameFlag    = "display-name"
	descriptionFlag    = "description"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	GroupId        string
	DisplayName    *string
	Description    *string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("update %s", groupIdArg),
		Short: "Updates an Identity group",
		Long:  "Updates a STACKIT Identity group within an organization.",
		Args:  args.SingleArg(groupIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Update the display name of an Identity group`,
				`$ stackit identity group update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "platform-team"`,
			),
			examples.NewExample(
				`Update the description of an Identity group`,
				`$ stackit identity group update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --description "Platform engineering team"`,
			),
			examples.NewExample(
				`Update an Identity group and output the result in JSON format`,
				`$ stackit identity group update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "platform-team" --output-format json`,
			),
		),
		RunE: func(cmd *cobra.Command, inputArgs []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, inputArgs)
			if err != nil {
				return err
			}

			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			prompt := fmt.Sprintf("Are you sure you want to update the Identity group %q?", model.GroupId)
			if err := params.Printer.PromptForConfirmation(prompt); err != nil {
				return err
			}

			req := buildRequest(ctx, model, apiClient.DefaultAPI)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("update identity group: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, model.GroupId, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().String(displayNameFlag, "", "Display name of the group")
	cmd.Flags().String(descriptionFlag, "", "Description of the group")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	groupId := inputArgs[0]

	displayName := flags.FlagToStringPointer(p, cmd, displayNameFlag)
	description := flags.FlagToStringPointer(p, cmd, descriptionFlag)

	if displayName == nil && description == nil {
		return nil, &pkgErrors.EmptyUpdateError{}
	}

	model := &inputModel{
		GlobalFlagModel: globalflags.Parse(p, cmd),
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		GroupId:         groupId,
		DisplayName:     displayName,
		Description:     description,
	}

	p.DebugInputModel(model)

	return model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) identity.ApiUpdateGroupRequest {
	return apiClient.UpdateGroup(ctx, model.OrganizationId, model.GroupId).UpdateGroupPayload(createPayload(model))
}

func createPayload(model *inputModel) identity.UpdateGroupPayload {
	var payload identity.UpdateGroupPayload
	if model.DisplayName != nil {
		payload.SetDisplayName(*model.DisplayName)
	}

	if model.Description != nil {
		payload.SetDescription(*model.Description)
	}

	return payload
}

func outputResult(p *print.Printer, outputFormat, groupId string, resp *identity.UpdateGroupResponse) error {
	if resp == nil {
		return fmt.Errorf("update group response is nil")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Outputf("Updated group %q\n", groupId)
		return nil
	})
}
