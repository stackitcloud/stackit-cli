package describe

import (
	"context"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
	vpn "github.com/stackitcloud/stackit-sdk-go/services/vpn/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"
)

type testCtxKey struct{}

var testCtx = context.WithValue(context.Background(), testCtxKey{}, "foo")
var testClient = &vpn.APIClient{DefaultAPI: &vpn.DefaultAPIService{}}

var testProjectId = uuid.NewString()
var testRegion = "eu01"

var testGatewayId = uuid.NewString()

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		globalflags.RegionFlag:    testRegion,
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureArgValues(mods ...func(argValues []string)) []string {
	argValues := []string{
		testGatewayId,
	}
	for _, mod := range mods {
		mod(argValues)
	}

	return argValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			ProjectId: testProjectId,
			Verbosity: globalflags.VerbosityDefault,
			Region:    testRegion,
		},
		GatewayId: testGatewayId,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *vpn.ApiGetGatewayRequest)) vpn.ApiGetGatewayRequest {
	request := testClient.DefaultAPI.GetGateway(testCtx, testProjectId, testRegion, testGatewayId)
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
			argValues:     fixtureArgValues(),
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "no values",
			argValues:   []string{},
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "no arg values",
			argValues:   []string{},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "no flag values",
			argValues:   fixtureArgValues(),
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "project id missing",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, globalflags.ProjectIdFlag)
			}),
			isValid: false,
		},
		{
			description: "project id invalid 1",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[globalflags.ProjectIdFlag] = ""
			}),
			isValid: false,
		},
		{
			description: "project id invalid 2",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[globalflags.ProjectIdFlag] = "invalid-uuid"
			}),
			isValid: false,
		},
		{
			description: "gateway id invalid 1",
			argValues:   []string{""},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "gateway id invalid 2",
			argValues:   []string{"invalid-uuid"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestBuildRequest(t *testing.T) {
	tests := []struct {
		description     string
		model           *inputModel
		expectedRequest vpn.ApiGetGatewayRequest
	}{
		{
			description:     "base",
			model:           fixtureInputModel(),
			expectedRequest: fixtureRequest(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			request := buildRequest(testCtx, tt.model, testClient)

			diff := cmp.Diff(request, tt.expectedRequest,
				cmp.AllowUnexported(tt.expectedRequest, vpn.DefaultAPIService{}),
				cmpopts.EquateComparable(testCtx),
			)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	type args struct {
		outputFormat string
		gatewayId    string
		projectLabel string
		gateway      *vpn.GatewayResponse
	}

	tests := []struct {
		name               string
		args               args
		wantErr            bool
		wantOutputContains []string
		wantOutputOmits    []string
	}{
		{
			name:    "empty",
			args:    args{},
			wantErr: false,
		},
		{
			name: "set empty response",
			args: args{
				gateway: &vpn.GatewayResponse{},
			},
			wantErr: false,
			wantOutputOmits: []string{
				"Predefined Network Prefix",
				"Routing Table ID",
				"BGP Local ASN",
				"BGP Override Advertised Routes",
			},
		},
		{
			name: "with network config and bgp",
			args: args{
				gateway: &vpn.GatewayResponse{
					Id:          new("gw-1"),
					DisplayName: "test-gw",
					NetworkConfig: &vpn.NetworkConfig{
						PredefinedNetworkPrefix: new("10.0.0.0/28"),
						RoutingTableId:          new("rt-123"),
					},
					Bgp: &vpn.BGPGatewayConfig{
						LocalAsn:                 64512,
						OverrideAdvertisedRoutes: []string{"10.10.0.0/16", "10.20.0.0/16"},
					},
				},
			},
			wantErr: false,
			wantOutputContains: []string{
				"Predefined Network Prefix",
				"10.0.0.0/28",
				"Routing Table ID",
				"rt-123",
				"BGP Local ASN",
				"64512",
				"BGP Override Advertised Routes",
				"10.10.0.0/16, 10.20.0.0/16",
			},
		},
		{
			name: "with bgp without override routes",
			args: args{
				gateway: &vpn.GatewayResponse{
					Bgp: &vpn.BGPGatewayConfig{
						LocalAsn: 65001,
					},
				},
			},
			wantErr: false,
			wantOutputContains: []string{
				"BGP Local ASN",
				"65001",
			},
			wantOutputOmits: []string{
				"BGP Override Advertised Routes",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := testparams.NewTestParams()

			if err := outputResult(params.Printer, tt.args.outputFormat, tt.args.gatewayId, tt.args.projectLabel, tt.args.gateway); (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}

			out := params.Out.String()
			for _, want := range tt.wantOutputContains {
				if !strings.Contains(out, want) {
					t.Errorf("expected output to contain %q, got:\n%s", want, out)
				}
			}

			for _, omit := range tt.wantOutputOmits {
				if strings.Contains(out, omit) {
					t.Errorf("expected output to omit %q, got:\n%s", omit, out)
				}
			}
		})
	}
}
