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

	organizationIdFlag    = "organization-id"
	userIdsFlag           = "user-ids"
	groupIdsFlag          = "group-ids"
	serviceAccountIdsFlag = "service-account-ids"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId    string
	GroupId           string
	UserIds           []string
	GroupIds          []string
	ServiceAccountIds []string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("update %s", groupIdArg),
		Short: "Updates Identity group members",
		Long:  "Replaces the members of a STACKIT Identity group within an organization.",
		Args:  args.SingleArg(groupIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Set user members for an Identity group`,
				`$ stackit identity group member update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --user-ids "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy"`,
			),
			examples.NewExample(
				`Set users, nested groups, and service accounts as members of an Identity group`,
				`$ stackit identity group member update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --user-ids "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy" --group-ids "zzzzzzzz-zzzz-zzzz-zzzz-zzzzzzzzzzzz" --service-account-ids "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"`,
			),
			examples.NewExample(
				`Update members of an Identity group and output the result in JSON format`,
				`$ stackit identity group member update "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --user-ids "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy" --output-format json`,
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

			prompt := fmt.Sprintf("Are you sure you want to update the members of Identity group %q?", model.GroupId)
			if err := params.Printer.PromptForConfirmation(prompt); err != nil {
				return err
			}

			req := buildRequest(ctx, model, apiClient.DefaultAPI)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("update identity group members: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, model.GroupId, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().StringSlice(userIdsFlag, nil, "User IDs to include as group members")
	cmd.Flags().StringSlice(groupIdsFlag, nil, "Group IDs to include as group members")
	cmd.Flags().StringSlice(serviceAccountIdsFlag, nil, "Service account IDs to include as group members")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func validateUUIDSlice(flagName string, ids []string) error {
	for _, id := range ids {
		if err := utils.ValidateUUID(id); err != nil {
			return &pkgErrors.FlagValidationError{
				Flag:    flagName,
				Details: fmt.Sprintf("invalid UUID %q: %v", id, err),
			}
		}
	}

	return nil
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	groupId := inputArgs[0]

	userIds := flags.FlagToStringSliceValue(p, cmd, userIdsFlag)
	if err := validateUUIDSlice(userIdsFlag, userIds); err != nil {
		return nil, err
	}

	groupIds := flags.FlagToStringSliceValue(p, cmd, groupIdsFlag)
	if err := validateUUIDSlice(groupIdsFlag, groupIds); err != nil {
		return nil, err
	}

	serviceAccountIds := flags.FlagToStringSliceValue(p, cmd, serviceAccountIdsFlag)
	if err := validateUUIDSlice(serviceAccountIdsFlag, serviceAccountIds); err != nil {
		return nil, err
	}

	if len(userIds) == 0 && len(groupIds) == 0 && len(serviceAccountIds) == 0 {
		return nil, &pkgErrors.EmptyUpdateError{}
	}

	model := &inputModel{
		GlobalFlagModel:   globalflags.Parse(p, cmd),
		OrganizationId:    flags.FlagToStringValue(p, cmd, organizationIdFlag),
		GroupId:           groupId,
		UserIds:           userIds,
		GroupIds:          groupIds,
		ServiceAccountIds: serviceAccountIds,
	}

	p.DebugInputModel(model)

	return model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) identity.ApiUpdateGroupMembersRequest {
	return apiClient.UpdateGroupMembers(ctx, model.OrganizationId, model.GroupId).UpdateGroupMembersPayload(createPayload(model))
}

func createPayload(model *inputModel) identity.UpdateGroupMembersPayload {
	members := make([]identity.UpdateMemberRequest, 0, len(model.UserIds)+len(model.GroupIds)+len(model.ServiceAccountIds))

	for _, id := range model.UserIds {
		members = append(members, *identity.NewUpdateMemberRequest(id, identity.UPDATEMEMBERREQUESTTYPE_USER))
	}

	for _, id := range model.GroupIds {
		members = append(members, *identity.NewUpdateMemberRequest(id, identity.UPDATEMEMBERREQUESTTYPE_GROUP))
	}

	for _, id := range model.ServiceAccountIds {
		members = append(members, *identity.NewUpdateMemberRequest(id, identity.UPDATEMEMBERREQUESTTYPE_SERVICE_ACCOUNT))
	}

	var payload identity.UpdateGroupMembersPayload
	payload.SetMembers(members)

	return payload
}

func outputResult(p *print.Printer, outputFormat, groupId string, resp *identity.ListMembersResponse) error {
	if resp == nil {
		return fmt.Errorf("update group members response is nil")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Outputf("Updated members of group %q\n", groupId)
		return nil
	})
}
