package list

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/stackitcloud/stackit-sdk-go/core/oapierror"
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
	Limit          *int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists Identity users",
		Long:  "Lists STACKIT Identity users within an organization with optional filtering and sorting.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List all Identity users in an organization`,
				`$ stackit identity user list --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"`,
			),
			examples.NewExample(
				`List Identity users filtered by display name and sorted descending`,
				`$ stackit identity user list --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "Jane" --order-by "displayName desc"`,
			),
			examples.NewExample(
				`List up to 10 Identity users in JSON format`,
				`$ stackit identity user list --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --limit 10 --output-format json`,
			),
		),
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd)
			if err != nil {
				return err
			}

			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			users, err := fetchUsers(ctx, model, apiClient.DefaultAPI)
			if err != nil {
				return fmt.Errorf("list identity users: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, model.OrganizationId, users)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().String(displayNameFlag, "", "Filter users by their display name")
	cmd.Flags().String(orderByFlag, "", `Sort results by field and direction (e.g. "displayName desc")`)
	cmd.Flags().Int64(limitFlag, 0, "Maximum number of entries to list")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	orgId := flags.FlagToStringValue(p, cmd, organizationIdFlag)

	limit := flags.FlagToInt64Pointer(p, cmd, limitFlag)
	if limit != nil && *limit < 1 {
		return nil, &pkgErrors.FlagValidationError{
			Flag:    limitFlag,
			Details: "must be greater than 0",
		}
	}

	model := &inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  orgId,
		DisplayName:     flags.FlagToStringPointer(p, cmd, displayNameFlag),
		OrderBy:         flags.FlagToStringPointer(p, cmd, orderByFlag),
		Limit:           limit,
	}

	p.DebugInputModel(model)

	return model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI, pageSize int32, pageToken string) identity.ApiListUsersRequest {
	req := apiClient.ListUsers(ctx, model.OrganizationId)
	if model.DisplayName != nil {
		req = req.DisplayName(*model.DisplayName)
	}

	if model.OrderBy != nil {
		req = req.OrderBy(*model.OrderBy)
	}

	req = req.PageSize(pageSize)
	if pageToken != "" {
		req = req.PageToken(pageToken)
	}

	return req
}

type listUsersFallbackResponse struct {
	NextPageToken string          `json:"next_page_token"`
	TotalSize     int32           `json:"total_size"`
	Users         []identity.User `json:"users"`
}

func fetchUsers(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) ([]identity.User, error) {
	pageSize := defaultPageSize
	if model.Limit != nil && *model.Limit >= 1 && *model.Limit < int64(defaultPageSize) {
		pageSize = int32(*model.Limit)
	}

	var allUsers []identity.User

	var pageToken string

	for {
		req := buildRequest(ctx, model, apiClient, pageSize, pageToken)

		resp, err := req.Execute()
		if err != nil {
			var oapiErr *oapierror.GenericOpenAPIError
			if !errors.As(err, &oapiErr) || oapiErr.StatusCode != http.StatusOK || len(oapiErr.Body) == 0 {
				return nil, err
			}

			var fallback listUsersFallbackResponse
			if unmarshalErr := json.Unmarshal(oapiErr.Body, &fallback); unmarshalErr != nil {
				return nil, err
			}

			resp = identity.NewListUsersResponse(fallback.NextPageToken, fallback.TotalSize, fallback.Users)
		}

		if resp == nil {
			break
		}

		users := resp.GetUsers()
		allUsers = append(allUsers, users...)

		if model.Limit != nil && int64(len(allUsers)) >= *model.Limit {
			allUsers = allUsers[:*model.Limit]
			break
		}

		nextToken := resp.GetNextPageToken()
		if nextToken == "" || nextToken == pageToken || len(users) == 0 {
			break
		}

		pageToken = nextToken
	}

	return allUsers, nil
}

func outputResult(p *print.Printer, outputFormat, organizationId string, users []identity.User) error {
	return p.OutputResult(outputFormat, users, func() error {
		if len(users) == 0 {
			p.Outputf("No users found for organization %q\n", organizationId)
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "DISPLAY NAME", "EMAIL", "ORIGIN")

		for i := range users {
			u := users[i]
			table.AddRow(
				u.GetId(),
				u.GetDisplayName(),
				u.GetEmail(),
				string(u.GetOrigin()),
			)
		}

		if err := table.Display(p); err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
