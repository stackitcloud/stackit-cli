package containerregistry

import (
	"github.com/spf13/cobra"

	"github.com/stackitcloud/stackit-cli/internal/cmd/container-registry/artifactory"
	replicationadapter "github.com/stackitcloud/stackit-cli/internal/cmd/container-registry/replication-adapter"
	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "container-registry",
		Short: "Provides functionality for Container Registry",
		Long:  "Provides functionality for Container Registry.",
		Args:  args.NoArgs,
		Run:   utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(artifactory.NewCmd(params))
	cmd.AddCommand(replicationadapter.NewCmd(params))
}
