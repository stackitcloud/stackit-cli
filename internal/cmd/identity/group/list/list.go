package list

import (
	"context"
	"fmt"
	"strconv"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	pkgErrors "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/identity/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/spf13/cobra"
	"github.com/stackitcloud/stackit-sdk-go/core/experimental/paginate"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
)

const (
	organizationIdFlag = "organization-id"
	displayNameFlag    = "display-name"
	orderByFlag        = "order-by"
	limitFlag          = "limit"

	defaultPageSize int32 = 100
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	DisplayName    *string
	OrderBy        *string
	PageSize       *int64
	PageToken      *string
	Limit          *int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists all groups",
		Long:  "Lists groups for a specific organization with optional filtering and pagination.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List all groups in organization "xxx"`,
				`$ stackit identity group list --organization-id xxx`,
			),
			examples.NewExample(
				`Filter groups by display name and sort descending`,
				`$ stackit identity group list --organization-id xxx --display-name developers --order-by "displayName desc"`,
			),
			examples.NewExample(
				`List up to 10 groups in JSON format`,
				`$ stackit identity group list --organization-id xxx --limit 10 -o json`,
			),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			groups, err := fetchGroups(ctx, model, apiClient.DefaultAPI)
			if err != nil {
				return fmt.Errorf("list identity groups: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, model.OrganizationId, groups)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().String(displayNameFlag, "", "Filter groups by their display name")
	cmd.Flags().String(orderByFlag, "", `Sort results by a specific field and direction (e.g. "displayName desc")`)
	cmd.Flags().Int64(limitFlag, 0, "Maximum number of entries to list")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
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
		DisplayName:     flags.FlagToStringPointer(p, cmd, displayNameFlag),
		OrderBy:         flags.FlagToStringPointer(p, cmd, orderByFlag),
		Limit:           limit,
	}

	p.DebugInputModel(model)

	return model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) identity.ApiListGroupsRequest {
	req := apiClient.ListGroups(ctx, model.OrganizationId)
	if model.DisplayName != nil {
		req = req.DisplayName(*model.DisplayName)
	}

	if model.OrderBy != nil {
		req = req.OrderBy(*model.OrderBy)
	}

	return req
}

type listGroupsAdapter struct {
	request identity.ApiListGroupsRequest
}

func (a *listGroupsAdapter) PageSize(pageSize int32) *listGroupsAdapter {
	a.request = a.request.PageSize(pageSize)
	return a
}

func (a *listGroupsAdapter) PageToken(pageToken string) *listGroupsAdapter {
	a.request = a.request.PageToken(pageToken)
	return a
}

func (a *listGroupsAdapter) Execute() (listGroupsResponse, error) {
	resp, err := a.request.Execute()
	if err != nil {
		return listGroupsResponse{}, err
	}

	return listGroupsResponse{ListGroupsResponse: resp}, nil
}

type listGroupsResponse struct {
	*identity.ListGroupsResponse
}

func (r listGroupsResponse) GetItems() []identity.Group {
	return r.GetGroups()
}

func fetchGroups(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) ([]identity.Group, error) {
	adapter := &listGroupsAdapter{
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

	var groups []identity.Group
	for group, err := range itemsIter {
		if err != nil {
			return nil, err
		}

		groups = append(groups, group)
	}

	return groups, nil
}

func outputResult(p *print.Printer, outputFormat, organizationId string, groups []identity.Group) error {
	return p.OutputResult(outputFormat, groups, func() error {
		if len(groups) == 0 {
			p.Outputf("No groups found for organization %q\n", organizationId)
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "DISPLAY NAME", "DESCRIPTION", "ORIGIN", "TOP LEVEL", "CREATED AT")

		for _, g := range groups {
			table.AddRow(
				g.GetId(),
				g.GetDisplayName(),
				g.GetDescription(),
				string(g.GetOrigin()),
				strconv.FormatBool(g.GetIsTopLevel()),
				g.GetCreatedAt(),
			)
		}

		if err := table.Display(p); err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
