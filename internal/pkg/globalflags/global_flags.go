package globalflags

import (
	"fmt"

	"github.com/stackitcloud/stackit-cli/internal/pkg/config"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	AsyncFlag     = "async"
	AssumeYesFlag = "assume-yes"
	ProjectIdFlag = "project-id"
	RegionFlag    = "region"

	DebugVerbosity   = string(print.DebugLevel)
	InfoVerbosity    = string(print.InfoLevel)
	WarningVerbosity = string(print.WarningLevel)
	ErrorVerbosity   = string(print.ErrorLevel)

	VerbosityDefault = InfoVerbosity
)

var (
	OutputFormatFlag = flags.StringEnumFlag(
		"output-format",
		[]string{print.JSONOutputFormat, print.PrettyOutputFormat, print.NoneOutputFormat, print.YAMLOutputFormat},
		"Output format,",
		flags.StringEnumIgnoreCase[string](),
		flags.StringEnumShortHand[string]("o"),
	)
	VerbosityFlag = flags.StringEnumFlag(
		"verbosity",
		[]string{DebugVerbosity, InfoVerbosity, WarningVerbosity, ErrorVerbosity},
		"Verbosity of the CLI,",
		flags.StringEnumDefaultValue(VerbosityDefault),
		flags.StringEnumIgnoreCase[string](),
	)
)

type GlobalFlagModel struct {
	Async        bool
	AssumeYes    bool
	OutputFormat string
	ProjectId    string
	Region       string
	Verbosity    string
}

// Configure registers global flags and binds them to the global Viper instance.
// Temporary wrapper during STACKITCLI-568 viper isolation; migrate callers to
// ConfigureWithViper and remove once all callers are migrated.
func Configure(flagSet *pflag.FlagSet) error {
	return ConfigureWithViper(flagSet, viper.GetViper())
}

// ConfigureWithViper registers global flags and binds them to the provided Viper instance.
// Temporary helper during STACKITCLI-568 viper isolation; once all callers are migrated,
// this will replace Configure.
func ConfigureWithViper(flagSet *pflag.FlagSet, v *viper.Viper) error {
	flagSet.VarP(flags.UUIDFlag(), ProjectIdFlag, "p", "Project ID")

	err := v.BindPFlag(config.ProjectIdKey, flagSet.Lookup(ProjectIdFlag))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", ProjectIdFlag, err)
	}

	OutputFormatFlag.Register(flagSet)

	err = v.BindPFlag(config.OutputFormatKey, flagSet.Lookup(OutputFormatFlag.Name()))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", OutputFormatFlag.Name(), err)
	}

	flagSet.Bool(AsyncFlag, false, "If set, runs the command asynchronously")

	err = v.BindPFlag(config.AsyncKey, flagSet.Lookup(AsyncFlag))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", AsyncFlag, err)
	}

	flagSet.BoolP(AssumeYesFlag, "y", false, "If set, skips all confirmation prompts")

	err = v.BindPFlag(config.AssumeYesKey, flagSet.Lookup(AssumeYesFlag))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", AssumeYesFlag, err)
	}

	VerbosityFlag.Register(flagSet)

	err = v.BindPFlag(config.VerbosityKey, flagSet.Lookup(VerbosityFlag.Name()))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", VerbosityFlag.Name(), err)
	}

	flagSet.String(RegionFlag, "", "Target region for region-specific requests")

	err = v.BindPFlag(config.RegionKey, flagSet.Lookup(RegionFlag))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", RegionFlag, err)
	}

	return nil
}

// Parse reads global flag values from the global Viper instance.
// Temporary wrapper during STACKITCLI-568 viper isolation; migrate callers to
// ParseWithViper and remove once all callers are migrated.
func Parse(p *print.Printer, cmd *cobra.Command) *GlobalFlagModel {
	return ParseWithViper(p, cmd, viper.GetViper())
}

// ParseWithViper reads global flag values from the provided Viper instance.
// Temporary helper during STACKITCLI-568 viper isolation; once all callers are migrated,
// this will replace Parse.
func ParseWithViper(_ *print.Printer, _ *cobra.Command, v *viper.Viper) *GlobalFlagModel {
	return &GlobalFlagModel{
		Async:        v.GetBool(config.AsyncKey),
		AssumeYes:    v.GetBool(config.AssumeYesKey),
		OutputFormat: v.GetString(config.OutputFormatKey),
		ProjectId:    v.GetString(config.ProjectIdKey),
		Region:       v.GetString(config.RegionKey),
		Verbosity:    v.GetString(config.VerbosityKey),
	}
}
