package beta

import (
	"fmt"

	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/alb"
	albwaf "github.com/stackitcloud/stackit-cli/internal/cmd/beta/alb-waf"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/cdn"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/edge"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/intake"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/modelexperiments"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/scf"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetryrouter"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/volume"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/vpn"
	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "beta",
		Short: "Contains beta STACKIT CLI commands",
		Long: fmt.Sprintf("%s\n%s",
			"Contains beta STACKIT CLI commands.",
			"The commands under this group are still in a beta state, and functionality may be incomplete or have breaking changes."),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
		Example: examples.Build(
			examples.NewExample(
				"See the currently available beta commands",
				"$ stackit beta --help"),
			examples.NewExample(
				"Execute a beta command",
				"$ stackit beta MY_COMMAND"),
		),
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(volume.NewCmd(params))
	cmd.AddCommand(alb.NewCmd(params))
	cmd.AddCommand(albwaf.NewCmd(params))
	cmd.AddCommand(edge.NewCmd(params))
	cmd.AddCommand(intake.NewCmd(params))
	cmd.AddCommand(modelexperiments.NewCmd(params))
	cmd.AddCommand(scf.NewCmd(params))
	cmd.AddCommand(cdn.NewCmd(params))
	cmd.AddCommand(vpn.NewCmd(params))
	cmd.AddCommand(telemetrylink.NewCmd(params))
	cmd.AddCommand(telemetryrouter.NewCmd(params))
}
