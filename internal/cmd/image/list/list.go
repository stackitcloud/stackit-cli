package list

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/spf13/cobra"
	iaas "github.com/stackitcloud/stackit-sdk-go/services/iaas/v2api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/iaas/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	LabelSelector *string
	Limit         *int64
	All           *bool
}

const (
	labelSelectorFlag = "label-selector"
	limitFlag         = "limit"
	allFlag           = "all"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists images",
		Long:  "Lists images by their internal ID.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List images in your project`,
				`$ stackit image list`,
			),
			examples.NewExample(
				`List images with label`,
				`$ stackit image list --label-selector ARM64,dev`,
			),
			examples.NewExample(
				`List the first 10 images`,
				`$ stackit image list --limit=10`,
			),
			examples.NewExample(
				`List all images`,
				`$ stackit image list --all`,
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

			// Call API
			request := buildRequest(ctx, model, apiClient)

			response, err := request.Execute()
			if err != nil {
				return fmt.Errorf("list images: %w", err)
			}

			items := response.GetItems()

			// Truncate output
			if model.Limit != nil && len(items) > int(*model.Limit) {
				items = (items)[:*model.Limit]
			}

			if err := outputResult(params.Printer, model.OutputFormat, projectLabel, items); err != nil {
				return fmt.Errorf("output images: %w", err)
			}

			return nil
		},
	}

	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().String(labelSelectorFlag, "", "Filter by label")
	cmd.Flags().Int64(limitFlag, 0, "Limit the output to the first n elements")
	cmd.Flags().Bool(allFlag, false, "List all images available")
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
		LabelSelector:   flags.FlagToStringPointer(p, cmd, labelSelectorFlag),
		Limit:           limit,
		All:             flags.FlagToBoolPointer(p, cmd, allFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *iaas.APIClient) iaas.ApiListImagesRequest {
	request := apiClient.DefaultAPI.ListImages(ctx, model.ProjectId, model.Region)
	if model.LabelSelector != nil {
		request = request.LabelSelector(*model.LabelSelector)
	}

	if model.All != nil {
		request = request.All(*model.All)
	}

	return request
}

func outputResult(p *print.Printer, outputFormat, projectLabel string, items []iaas.Image) error {
	return p.OutputResult(outputFormat, items, func() error {
		if len(items) == 0 {
			p.Outputf("No images found for project %q\n", projectLabel)
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "NAME", "OS", "ARCHITECTURE", "DISTRIBUTION", "VERSION", "SCOPE", "OWNER", "LABELS")

		for i := range items {
			item := items[i]

			var (
				architecture = "n/a"
				os           = "n/a"
				distro       = "n/a"
				version      = "n/a"
				owner        = "n/a"
				scope        = "n/a"
			)
			if cfg := item.Config; cfg != nil {
				if v := cfg.Architecture; v != nil {
					architecture = *v
				}

				if v := cfg.OperatingSystem; v != nil {
					os = *v
				}

				if v := cfg.OperatingSystemDistro; v.IsSet() {
					distro = *v.Get()
				}

				if v := cfg.OperatingSystemVersion; v.IsSet() {
					version = *v.Get()
				}
			}

			if v := item.GetOwner(); v != "" {
				owner = v
			}

			if v := item.GetScope(); v != "" {
				scope = v
			}

			table.AddRow(utils.PtrString(item.Id),
				item.Name,
				os,
				architecture,
				distro,
				version,
				scope,
				owner,
				utils.JoinStringKeysPtr(item.Labels, ","))
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
