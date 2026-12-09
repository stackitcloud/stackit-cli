package testparams

import (
	"bytes"

	"github.com/spf13/viper"

	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
)

type TestParams struct {
	*types.CmdParams
	In, Out, Err *bytes.Buffer
}

func NewTestParams() *TestParams {
	return newTestParams(viper.GetViper())
}

// NewTestParamsWithViper creates TestParams backed by a fresh, isolated Viper instance.
// Temporary helper during STACKITCLI-568 viper isolation; once all tests are migrated
// off global viper, NewTestParams will use viper.New() directly and this helper will be removed.
func NewTestParamsWithViper() *TestParams {
	return newTestParams(viper.New())
}

func newTestParams(v *viper.Viper) *TestParams {
	in := &bytes.Buffer{}
	out := &bytes.Buffer{}
	err := &bytes.Buffer{}

	return &TestParams{
		&types.CmdParams{
			Printer: print.NewPrinter(
				in, out, err,
			),
			Viper: v,
		},
		in,
		out,
		err,
	}
}
