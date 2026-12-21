package list

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stackitcloud/stackit-sdk-go/core/experimental/paginate"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	pkgErrors "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/identity/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

const (
	groupIdArg = "GROUP_ID"

	organizationIdFlag = "organization-id"
	orderByFlag        = "order-by"
	limitFlag          = "limit"

	defaultPageSize int32 = 100
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	GroupId        string
	OrderBy        *string
	Limit          *int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("list %s", groupIdArg),
		Short: "Lists Identity group members",
		Long:  "Lists members of a STACKIT Identity group within an organization with optional sorting.",
		Args:  args.SingleArg(groupIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`List all members of an Identity group`,
				`$ stackit identity group member list "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"`,
			),
			examples.NewExample(
				`List members of an Identity group sorted descending`,
				`$ stackit identity group member list "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --order-by "id desc"`,
			),
			examples.NewExample(
				`List up to 10 members of an Identity group in JSON format`,
				`$ stackit identity group member list "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --limit 10 --output-format json`,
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

			members, err := fetchMembers(ctx, model, apiClient.DefaultAPI)
			if err != nil {
				return fmt.Errorf("list identity group members: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, model.GroupId, members)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().String(orderByFlag, "", `Sort results by field and direction (e.g. "id desc")`)
	cmd.Flags().Int64(limitFlag, 0, "Maximum number of entries to list")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	groupId := inputArgs[0]

	limit := flags.FlagToInt64Pointer(p, cmd, limitFlag)
	if limit != nil && *limit < 1 {
		return nil, &pkgErrors.FlagValidationError{
			Flag:    limitFlag,
			Details: "must be greater than 0",
		}
	}

	model := &inputModel{
		GlobalFlagModel: globalflags.Parse(p, cmd),
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		GroupId:         groupId,
		OrderBy:         flags.FlagToStringPointer(p, cmd, orderByFlag),
		Limit:           limit,
	}

	p.DebugInputModel(model)

	return model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) identity.ApiListGroupMembersRequest {
	req := apiClient.ListGroupMembers(ctx, model.OrganizationId, model.GroupId)
	if model.OrderBy != nil {
		req = req.OrderBy(*model.OrderBy)
	}

	return req
}

type listGroupMembersAdapter struct {
	request identity.ApiListGroupMembersRequest
}

func (a *listGroupMembersAdapter) PageSize(pageSize int32) *listGroupMembersAdapter {
	a.request = a.request.PageSize(pageSize)
	return a
}

func (a *listGroupMembersAdapter) PageToken(pageToken string) *listGroupMembersAdapter {
	a.request = a.request.PageToken(pageToken)
	return a
}

func (a *listGroupMembersAdapter) Execute() (listMembersResponse, error) {
	resp, err := a.request.Execute()
	if err != nil {
		return listMembersResponse{}, err
	}

	return listMembersResponse{ListMembersResponse: resp}, nil
}

type listMembersResponse struct {
	*identity.ListMembersResponse
}

func (r listMembersResponse) GetItems() []identity.Member {
	return r.GetMembers()
}

func fetchMembers(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) ([]identity.Member, error) {
	adapter := &listGroupMembersAdapter{
		request: buildRequest(ctx, model, apiClient),
	}

	itemsIter := paginate.Items(adapter, paginate.WithPageSize(defaultPageSize))
	if model.Limit != nil {
		itemsIter = paginate.Items(
			adapter,
			paginate.WithPageSize(defaultPageSize),
			paginate.WithLimit(int(*model.Limit)),
		)
	}

	var members []identity.Member
	for member, err := range itemsIter {
		if err != nil {
			return nil, err
		}

		members = append(members, member)
	}

	return members, nil
}

func outputResult(p *print.Printer, outputFormat, groupId string, members []identity.Member) error {
	return p.OutputResult(outputFormat, members, func() error {
		if len(members) == 0 {
			p.Outputf("No members found for group %q\n", groupId)
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "TYPE")

		for i := range members {
			m := members[i]
			table.AddRow(
				m.GetId(),
				string(m.GetType()),
			)
		}

		if err := table.Display(p); err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
