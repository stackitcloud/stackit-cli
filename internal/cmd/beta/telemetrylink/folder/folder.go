package folder

import (
	backflushjob "github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/folder/backflush-job"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/folder/create"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/folder/delete"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/folder/describe"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/folder/update"
	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "folder",
		Short: "Provides functionality for Telemetry Link within the folder",
		Long:  "Provides functionality for Telemetry Link within the folder.",
		Args:  args.NoArgs,
		Run:   utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(create.NewCmd(params))
	cmd.AddCommand(update.NewCmd(params))
	cmd.AddCommand(delete.NewCmd(params))
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(backflushjob.NewCmd(params))
}
