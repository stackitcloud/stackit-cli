package utils

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"

	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
)

func TestParseGeofencing(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  map[string][]string
	}{
		{
			name:  "empty input",
			input: nil,
			want:  map[string][]string{},
		},
		{
			name: "single entry",
			input: []string{
				"https://example.com US,CA,MX",
			},
			want: map[string][]string{
				"https://example.com": {"US", "CA", "MX"},
			},
		},
		{
			name: "multiple entries",
			input: []string{
				"https://example.com US,CA,MX",
				"https://another.com DE,FR",
			},
			want: map[string][]string{
				"https://example.com": {"US", "CA", "MX"},
				"https://another.com": {"DE", "FR"},
			},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseGeofencing(params.Printer, tt.input)
			if !reflect.DeepEqual(got, &tt.want) {
				t.Errorf("ParseGeofencing() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseOriginRequestHeaders(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  map[string]string
	}{
		{
			name:  "empty input",
			input: nil,
			want:  map[string]string{},
		},
		{
			name: "single entry",
			input: []string{
				"X-Custom-Header: Value1",
			},
			want: map[string]string{
				"X-Custom-Header": "Value1",
			},
		},
		{
			name: "multiple entries",
			input: []string{
				"X-Custom-Header1: Value1",
				"X-Custom-Header2: Value2",
			},
			want: map[string]string{
				"X-Custom-Header1": "Value1",
				"X-Custom-Header2": "Value2",
			},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseOriginRequestHeaders(params.Printer, tt.input)
			if !reflect.DeepEqual(got, &tt.want) {
				t.Errorf("ParseOriginRequestHeaders() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseJSONFlag(t *testing.T) {
	type sample struct {
		Name string `json:"name"`
	}

	tests := []struct {
		name    string
		setFlag bool
		value   string
		want    *sample
		wantErr bool
	}{
		{
			name:    "unset flag returns nil",
			setFlag: false,
			want:    nil,
		},
		{
			name:    "valid json",
			setFlag: true,
			value:   `{"name":"test"}`,
			want:    &sample{Name: "test"},
		},
		{
			name:    "invalid json",
			setFlag: true,
			value:   `{invalid`,
			wantErr: true,
		},
		{
			name:    "null json rejected",
			setFlag: true,
			value:   `null`,
			wantErr: true,
		},
		{
			name:    "empty string rejected",
			setFlag: true,
			value:   ``,
			wantErr: true,
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{}
			cmd.Flags().Var(flags.ReadFromFileFlag(), "test-json", "")

			if tt.setFlag {
				if err := cmd.Flags().Set("test-json", tt.value); err != nil {
					t.Fatalf("set flag: %v", err)
				}
			}

			got, err := ParseJSONFlag[sample](params.Printer, cmd, "test-json")
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseJSONFlag() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseJSONFlag() = %v, want %v", got, tt.want)
			}
		})
	}
}
