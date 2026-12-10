package list

import (
	"context"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
	vpn "github.com/stackitcloud/stackit-sdk-go/services/vpn/v1api"

	"github.com/spf13/cobra"
	sdkConfig "github.com/stackitcloud/stackit-sdk-go/core/config"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

type testCtxKey struct{}

var (
	testCtx       = context.WithValue(context.Background(), testCtxKey{}, "test")
	testProjectId = uuid.NewString()
	testGatewayID = uuid.NewString()
	testClient, _ = vpn.NewAPIClient(
		sdkConfig.WithoutAuthentication(),
	)
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		gatewayIdFlag:             testGatewayID,
	}
	for _, m := range mods {
		m(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			Verbosity: globalflags.VerbosityDefault,
			ProjectId: testProjectId,
		},
		GatewayId: utils.Ptr(testGatewayID),
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *vpn.ApiListGatewayConnectionsRequest)) vpn.ApiListGatewayConnectionsRequest {
	request := testClient.DefaultAPI.ListGatewayConnections(testCtx, testProjectId, "", testGatewayID)
	for _, mod := range mods {
		mod(&request)
	}

	return request
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description   string
		argValues     []string
		flagValues    map[string]string
		isValid       bool
		expectedModel *inputModel
	}{
		{
			description:   "base",
			argValues:     []string{},
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "no flags",
			argValues:   []string{},
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "no project id",
			argValues:   []string{},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, globalflags.ProjectIdFlag)
			}),
			isValid: false,
		},
		{
			description: "no gateway id",
			argValues:   []string{},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, gatewayIdFlag)
			}),
			isValid: false,
		},
		{
			description: "with label selector",
			argValues:   []string{},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[labelSelectorFlag] = "env=prod,team=net"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.LabelSelector = &map[string]string{
					"env":  "prod",
					"team": "net",
				}
			}),
		},
		{
			description: "invalid label selector",
			argValues:   []string{},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[labelSelectorFlag] = "invalid"
			}),
			isValid: false,
		},
		{
			description: "with limit",
			argValues:   []string{},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[limitFlag] = "5"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Limit = new(int64(5))
			}),
		},
		{
			description: "invalid limit 0",
			argValues:   []string{},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[limitFlag] = "0"
			}),
			isValid: false,
		},
		{
			description: "invalid limit negative",
			argValues:   []string{},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[limitFlag] = "-1"
			}),
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, func(printer *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
				return parseInput(printer, cmd)
			}, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestBuildRequest(t *testing.T) {
	tests := []struct {
		description    string
		model          *inputModel
		expectedResult vpn.ApiListGatewayConnectionsRequest
	}{
		{
			description:    "base",
			model:          fixtureInputModel(),
			expectedResult: fixtureRequest(),
		},
		{
			description: "with label selector",
			model: fixtureInputModel(func(model *inputModel) {
				model.LabelSelector = &map[string]string{
					"env":  "prod",
					"team": "net",
				}
			}),
			expectedResult: fixtureRequest(func(request *vpn.ApiListGatewayConnectionsRequest) {
				*request = request.LabelSelector(map[string]string{
					"env":  "prod",
					"team": "net",
				})
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			request, err := buildRequest(testCtx, tt.model, testClient)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			diff := cmp.Diff(request, tt.expectedResult,
				cmp.AllowUnexported(tt.expectedResult),
				cmpopts.IgnoreUnexported(vpn.DefaultAPIService{}),
				cmpopts.EquateComparable(testCtx),
			)
			if diff != "" {
				t.Fatalf("data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		resp        *vpn.ConnectionList
		wantErr     bool
	}{
		{
			description: "empty list",
			model:       fixtureInputModel(),
			resp: &vpn.ConnectionList{
				Connections: []vpn.ConnectionResponse{},
			},
		},
		{
			description: "nil response",
			model:       fixtureInputModel(),
			resp:        nil,
			wantErr:     true,
		},
		{
			description: "nil connections",
			model:       fixtureInputModel(),
			resp: &vpn.ConnectionList{
				Connections: nil,
			},
		},
		{
			description: "with entries",
			model:       fixtureInputModel(),
			resp: &vpn.ConnectionList{
				Connections: []vpn.ConnectionResponse{
					{
						Id:          utils.Ptr("conn-1"),
						DisplayName: "test-conn-1",
						Enabled:     utils.Ptr(true),
						Labels: &map[string]string{
							"env": "prod",
						},
					},
					{
						Id:          utils.Ptr("conn-2"),
						DisplayName: "test-conn-2",
						Enabled:     utils.Ptr(false),
						Labels:      nil,
					},
				},
			},
		},
		{
			description: "with limit truncation",
			model: fixtureInputModel(func(model *inputModel) {
				model.Limit = new(int64(1))
			}),
			resp: &vpn.ConnectionList{
				Connections: []vpn.ConnectionResponse{
					{
						Id:          new("conn-1"),
						DisplayName: "test-conn-1",
						Enabled:     new(true),
					},
					{
						Id:          new("conn-2"),
						DisplayName: "test-conn-2",
						Enabled:     new(false),
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()

			err := outputResult(params.Printer, tt.model, tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}

			if (tt.description == "empty list" || tt.description == "nil connections") && !strings.Contains(params.Err.String(), "No VPN connections found") {
				t.Errorf("expected no-connections message, got stderr %q", params.Err.String())
			}

			if (tt.description == "empty list" || tt.description == "nil connections") && params.Out.Len() != 0 {
				t.Errorf("expected no table output, got %q", params.Out.String())
			}

			if tt.description == "with limit truncation" {
				out := params.Out.String()
				if !strings.Contains(out, "conn-1") || strings.Contains(out, "conn-2") {
					t.Errorf("expected output to contain only conn-1, got:\n%s", out)
				}
			}
		})
	}
}
