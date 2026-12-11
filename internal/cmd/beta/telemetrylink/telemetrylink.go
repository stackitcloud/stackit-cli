package telemetrylink

import (
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/folder"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/organization"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/project"
	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "telemetry-link",
		Short: "Provides functionality for Telemetry Link",
		Long:  "Provides functionality for Telemetry Link.",
		Args:  args.NoArgs,
		Run:   utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(folder.NewCmd(params))
	cmd.AddCommand(organization.NewCmd(params))
	cmd.AddCommand(project.NewCmd(params))
}
