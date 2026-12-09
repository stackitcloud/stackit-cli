package testutils

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
)

// TestParseInput centralizes the logic to test a combination of inputs (arguments, flags) for a cobra command.
// Temporary wrapper during STACKITCLI-568 viper isolation; migrate callers to
// TestParseInputWithViper and remove once all callers are migrated.
func TestParseInput[T any](t *testing.T, cmdFactory func(*types.CmdParams) *cobra.Command, parseInputFunc func(*print.Printer, *cobra.Command, []string) (T, error), expectedModel T, argValues []string, flagValues map[string]string, isValid bool) {
	t.Helper()
	TestParseInputWithAdditionalFlags(t, cmdFactory, parseInputFunc, expectedModel, argValues, flagValues, map[string][]string{}, isValid)
}

// TestParseInputWithViper centralizes the logic to test a combination of inputs (arguments, flags)
// for a cobra command using an isolated Viper instance on CmdParams.
// Temporary helper during STACKITCLI-568 viper isolation; once all commands accept *types.CmdParams
// in parseInput, this will replace TestParseInput.
func TestParseInputWithViper[T any](t *testing.T, cmdFactory func(*types.CmdParams) *cobra.Command, parseInputFunc func(*types.CmdParams, *cobra.Command, []string) (T, error), expectedModel T, argValues []string, flagValues map[string]string, isValid bool) {
	t.Helper()
	testParseInputWithOptions(t, cmdFactory, parseInputFunc, expectedModel, argValues, flagValues, map[string][]string{}, isValid, nil, viper.New())
}

// TestParseInputWithAdditionalFlags centralizes the logic to test a combination of inputs (arguments, flags) for a cobra command.
// It allows to pass multiple instances of a single flag to the cobra command using the `additionalFlagValues` parameter.
func TestParseInputWithAdditionalFlags[T any](t *testing.T, cmdFactory func(*types.CmdParams) *cobra.Command, parseInputFunc func(*print.Printer, *cobra.Command, []string) (T, error), expectedModel T, argValues []string, flagValues map[string]string, additionalFlagValues map[string][]string, isValid bool) {
	TestParseInputWithOptions(t, cmdFactory, parseInputFunc, expectedModel, argValues, flagValues, additionalFlagValues, isValid, nil)
}

type Resettable interface {
	Reset()
}

func TestParseInputWithOptions[T any](t *testing.T, cmdFactory func(*types.CmdParams) *cobra.Command, parseInputFunc func(*print.Printer, *cobra.Command, []string) (T, error), expectedModel T, argValues []string, flagValues map[string]string, additionalFlagValues map[string][]string, isValid bool, testingOptions []TestingOption) {
	t.Helper()
	testParseInputWithOptions(
		t,
		cmdFactory,
		func(params *types.CmdParams, cmd *cobra.Command, args []string) (T, error) {
			return parseInputFunc(params.Printer, cmd, args)
		},
		expectedModel,
		argValues,
		flagValues,
		additionalFlagValues,
		isValid,
		testingOptions,
		viper.GetViper(),
	)
}

func testParseInputWithOptions[T any](t *testing.T, cmdFactory func(*types.CmdParams) *cobra.Command, parseInputFunc func(*types.CmdParams, *cobra.Command, []string) (T, error), expectedModel T, argValues []string, flagValues map[string]string, additionalFlagValues map[string][]string, isValid bool, testingOptions []TestingOption, v *viper.Viper) {
	t.Helper()

	opts := Option{}
	for _, option := range testingOptions {
		err := option(&opts)
		if err != nil {
			t.Errorf("Configuring testing options: %v", err)
			return
		}
	}

	params := testparams.NewTestParams()
	params.Viper = v
	cmd := cmdFactory(params.CmdParams)

	err := globalflags.ConfigureWithViper(cmd.Flags(), params.Viper)
	if err != nil {
		t.Fatalf("configure global flags: %v", err)
	}

	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		if flag.Value == nil {
			return
		}
		// StringEnum and StringEnumSlice Flags are stateful singletons. During tests we reset their state.
		if r, ok := flag.Value.(Resettable); ok {
			r.Reset()
		}
	})

	// set regular flag values
	for flag, value := range flagValues {
		err := cmd.Flags().Set(flag, value)
		if err != nil {
			if !isValid {
				return
			}

			t.Fatalf("setting flag --%s=%s: %v", flag, value, err)
		}
	}

	// set additional flag values
	for flag, values := range additionalFlagValues {
		for _, value := range values {
			err := cmd.Flags().Set(flag, value)
			if err != nil {
				if !isValid {
					return
				}

				t.Fatalf("setting flag --%s=%s: %v", flag, value, err)
			}
		}
	}

	if cmd.PreRun != nil {
		// can be used for dynamic flag configuration
		cmd.PreRun(cmd, argValues)
	}

	if cmd.PreRunE != nil {
		err := cmd.PreRunE(cmd, argValues)
		if err != nil {
			if !isValid {
				return
			}

			t.Fatalf("error in PreRunE: %v", err)
		}
	}

	err = cmd.ValidateArgs(argValues)
	if err != nil {
		if !isValid {
			return
		}

		t.Fatalf("error validating args: %v", err)
	}

	err = cmd.ValidateRequiredFlags()
	if err != nil {
		if !isValid {
			return
		}

		t.Fatalf("error validating flags: %v", err)
	}

	err = cmd.ValidateFlagGroups()
	if err != nil {
		if !isValid {
			return
		}

		t.Fatalf("error validating flags: %v", err)
	}

	model, err := parseInputFunc(params.CmdParams, cmd, argValues)
	if err != nil {
		if !isValid {
			return
		}

		t.Fatalf("error parsing input: %v", err)
	}

	if !isValid {
		t.Fatalf("did not fail on invalid input")
	}

	diff := cmp.Diff(expectedModel, model, opts.cmpOptions...)
	if diff != "" {
		t.Fatalf("Data does not match (-expected, +actual): %s", diff)
	}
}
