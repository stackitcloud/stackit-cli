package cmd

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
)

func TestExecuteDuplicateSelector(t *testing.T) {
	var stderr bytes.Buffer

	// Help keeps the test offline even if duplicate detection regresses.
	ok := Execute(&types.CmdParams{
		Printer: print.NewPrinter(nil, io.Discard, &stderr),
		Args:    []string{"image", "list", "--all", "--label-selector", "SKE,flatcar,AMD64", "--label-selector", "ARM64", "--help"},
	})
	if ok || !strings.Contains(stderr.String(), "flag --label-selector may only be specified once") {
		t.Fatalf("success = %v, stderr = %q", ok, stderr.String())
	}
}

func duplicateFlagFixture() *cobra.Command {
	root := &cobra.Command{Use: "root"}
	root.PersistentFlags().StringP("output", "o", "", "")

	list := &cobra.Command{Use: "list", Aliases: []string{"ls"}}
	root.AddCommand(list)

	fs := list.Flags()
	fs.BoolP("all", "a", false, "")
	fs.Int("limit", 0, "")
	fs.String("name", "", "")
	fs.StringSlice("tags", nil, "")
	fs.StringArray("item", nil, "")
	fs.StringToString("labels", nil, "")
	fs.Var(flags.CIDRSliceFlag(), "net", "")
	fs.CountP("verbose", "v", "")

	return root
}

func TestDuplicateFlags(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  string
	}{
		{"ls -aa", "all"},
		{"list -a --all=false", "all"},
		{"list --limit 1 --limit=1", "limit"},
		{"-ojson ls --output yaml", "output"},
		{"-o __complete ls --output yaml", "output"},
		{"ls --unknown -aa", ""},
		{"ls -aa --unknown", "all"},
		{"completion bash -h --no-descriptions --no-descriptions", "no-descriptions"},
		{"list --name= --name private", "name"},
		{"list --name --all -a", ""},
		{"list -o-a -a -- -a --output", ""},
		{"list --tags a --tags b --item=x --item=y -vv", ""},
		{"ls --labels a=b --labels c=d --net 10.0.0.0/8 --net 192.168.0.0/16", ""},
	} {
		t.Run(tt.input, func(t *testing.T) {
			root := duplicateFlagFixture()

			err := checkDuplicateFlags(root, strings.Fields(tt.input))
			if tt.want == "" {
				if err != nil {
					t.Fatal(err)
				}

				return
			}

			if err == nil || err.Error() != "flag --"+tt.want+" may only be specified once" {
				t.Fatalf("expected duplicate --%s, got %v", tt.want, err)
			}
		})
	}
}

func BenchmarkCheckDuplicateFlags(b *testing.B) {
	root := duplicateFlagFixture()
	argv := strings.Fields("-ojson ls --all --tags a --tags b --limit=10")

	for b.Loop() {
		if err := checkDuplicateFlags(root, argv); err != nil {
			b.Fatal(err)
		}
	}
}

func TestExecuteCompletionFlags(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		for _, tt := range []struct {
			flags string
			want  string
		}{
			{"--no-descriptions --no-descriptions=false", "no-descriptions"},
			{"--no-descriptions --region=A --region=B", "region"},
			{"--region=A --region=B --no-descriptions", "region"},
		} {
			input := "completion " + shell + " " + tt.flags
			t.Run(input, func(t *testing.T) {
				var stderr bytes.Buffer

				ok := Execute(&types.CmdParams{
					Printer: print.NewPrinter(nil, io.Discard, &stderr),
					Args:    strings.Fields(input),
				})
				if ok || !strings.Contains(stderr.String(), "flag --"+tt.want+" may only be specified once") {
					t.Fatalf("success = %v, stderr = %q", ok, stderr.String())
				}
			})
		}
	}
}

func TestExecuteCompletionRequest(t *testing.T) {
	for _, request := range []string{cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd} {
		t.Run(request, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			ok := Execute(&types.CmdParams{
				Printer: print.NewPrinter(nil, &stdout, &stderr),
				Args:    []string{request, "image", "list", "--region", "A", "--region", "B", "--la"},
			})
			if !ok || !strings.Contains(stdout.String(), "--label-selector") {
				t.Fatalf("success = %v, stdout = %q, stderr = %q", ok, stdout.String(), stderr.String())
			}
		})
	}
}
