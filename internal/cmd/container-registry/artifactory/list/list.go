package list

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stackitcloud/stackit-sdk-go/core/experimental/paginate"
	registry "github.com/stackitcloud/stackit-sdk-go/services/registry/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/container-registry/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
)

const (
	limitFlag   = "limit"
	maxPageSize = 100
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	Limit *int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists all Container Registry artifactories",
		Long:  "Lists all Container Registry artifactories.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List all artifactories`,
				"$ stackit container-registry artifactory list"),
			examples.NewExample(
				`List all artifactories in JSON format`,
				"$ stackit container-registry artifactory list --output-format json"),
			examples.NewExample(
				`List up to 10 artifactories`,
				"$ stackit container-registry artifactory list --limit 10"),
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
			artifactories, err := fetchArtifactories(ctx, model, apiClient)
			if err != nil {
				return err
			}

			projectLabel, err := projectname.GetProjectName(ctx, params.Printer, params.Clients.ResourcemanagerV0Client, cmd)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

				projectLabel = model.ProjectId
			}

			return outputResult(params.Printer, model.OutputFormat, projectLabel, artifactories)
		},
	}

	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Int64(limitFlag, 0, "Maximum number of entries to list")
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	limit := flags.FlagToInt64Pointer(p, cmd, limitFlag)
	if limit != nil && *limit < 1 {
		return nil, &errors.FlagValidationError{
			Flag:    limitFlag,
			Details: "must be greater than 0",
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		Limit:           limit,
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *registry.APIClient) registry.ApiListArtifactoriesRequest {
	return apiClient.DefaultAPI.ListArtifactories(ctx, model.ProjectId, model.Region)
}

type artifactoryPageRequest struct {
	req registry.ApiListArtifactoriesRequest
}

type artifactoryPageResponse struct {
	resp *registry.ArtifactoryList
}

func (r *artifactoryPageRequest) PageSize(pageSize int32) *artifactoryPageRequest {
	r.req = r.req.PageSize(pageSize)
	return r
}

func (r *artifactoryPageRequest) PageToken(pageToken string) *artifactoryPageRequest {
	r.req = r.req.NextPageToken(pageToken)
	return r
}

func (r *artifactoryPageRequest) Execute() (*artifactoryPageResponse, error) {
	resp, err := r.req.Execute()
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, fmt.Errorf("empty response")
	}

	return &artifactoryPageResponse{resp: resp}, nil
}

func (r *artifactoryPageResponse) GetItems() []registry.Artifactory {
	if r.resp == nil {
		return nil
	}

	return r.resp.GetArtifactories()
}

func (r *artifactoryPageResponse) GetNextPageToken() string {
	if r.resp == nil {
		return ""
	}

	return r.resp.GetNextPageToken()
}

func fetchArtifactories(ctx context.Context, model *inputModel, apiClient *registry.APIClient) ([]registry.Artifactory, error) {
	req := buildRequest(ctx, model, apiClient)

	opts := []paginate.Option{
		paginate.WithPageSize(maxPageSize),
	}
	if model.Limit != nil {
		opts = append(opts, paginate.WithLimit(int(*model.Limit)))
	}

	items, err := paginate.All(&artifactoryPageRequest{req: req}, opts...)
	if err != nil {
		return nil, fmt.Errorf("get artifactories: %w", err)
	}

	if items == nil {
		items = []registry.Artifactory{}
	}

	return items, nil
}

func outputResult(p *print.Printer, outputFormat, projectLabel string, artifactories []registry.Artifactory) error {
	return p.OutputResult(outputFormat, artifactories, func() error {
		if len(artifactories) == 0 {
			p.Outputf("No artifactories found for project %q\n", projectLabel)
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "NAME", "STATE", "URL")

		for i := range artifactories {
			artifactory := artifactories[i]
			table.AddRow(
				artifactory.Id,
				artifactory.Name,
				string(artifactory.State),
				artifactory.Url,
			)
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
