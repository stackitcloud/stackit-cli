package create

import (
	"context"
	"strconv"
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

var testName = "test-name"
var testPlanId = "planId"
var testRoutingType = vpn.ROUTINGTYPE_POLICY_BASED
var testAvailabilityZoneTunnel1 = "eu01-1"
var testAvailabilityZoneTunnel2 = "eu01-2"
var testBgpLocalAsn = 64512
var testBgpOverrideAdvertisedRoutes = "10.10.10.10/32"
var testPredefinedNetworkPrefix = "10.0.0.0/28"
var testRoutingTableId = uuid.NewString()

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		globalflags.RegionFlag:    testRegion,

		availabilityZoneTunnel1Flag:     testAvailabilityZoneTunnel1,
		availabilityZoneTunnel2Flag:     testAvailabilityZoneTunnel2,
		bgpLocalAsnFlag:                 strconv.Itoa(testBgpLocalAsn),
		bgpOverrideAdvertisedRoutesFlag: testBgpOverrideAdvertisedRoutes,
		displayNameFlag:                 testName,
		labelsFlag:                      "foo=bar",
		planIdFlag:                      testPlanId,
		predefinedNetworkPrefixFlag:     testPredefinedNetworkPrefix,
		routingTableIdFlag:              testRoutingTableId,
		routingTypeFlag.Name():          string(testRoutingType),
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			ProjectId: testProjectId,
			Verbosity: globalflags.VerbosityDefault,
			Region:    testRegion,
		},
		DisplayName: testName,
		AvailabilityZone: vpn.CreateGatewayPayloadAvailabilityZones{
			Tunnel1: testAvailabilityZoneTunnel1,
			Tunnel2: testAvailabilityZoneTunnel2,
		},
		Bgp: &vpn.BGPGatewayConfig{
			LocalAsn: int64(testBgpLocalAsn),
			OverrideAdvertisedRoutes: []string{
				testBgpOverrideAdvertisedRoutes,
			},
		},
		Labels: &map[string]string{
			"foo": "bar",
		},
		NetworkConfig: &vpn.NetworkConfig{
			PredefinedNetworkPrefix: new(testPredefinedNetworkPrefix),
			RoutingTableId:          new(testRoutingTableId),
		},
		PlanId:      testPlanId,
		RoutingType: testRoutingType,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *vpn.ApiCreateGatewayRequest)) vpn.ApiCreateGatewayRequest {
	request := testClient.DefaultAPI.CreateGateway(testCtx, testProjectId, testRegion)

	request = request.CreateGatewayPayload(fixturePayload())
	for _, mod := range mods {
		mod(&request)
	}

	return request
}

func fixturePayload(mods ...func(request *vpn.CreateGatewayPayload)) vpn.CreateGatewayPayload {
	payload := vpn.CreateGatewayPayload{
		AvailabilityZones: vpn.CreateGatewayPayloadAvailabilityZones{
			Tunnel1: testAvailabilityZoneTunnel1,
			Tunnel2: testAvailabilityZoneTunnel2,
		},
		Bgp: &vpn.BGPGatewayConfig{
			LocalAsn: int64(testBgpLocalAsn),
			OverrideAdvertisedRoutes: []string{
				testBgpOverrideAdvertisedRoutes,
			},
		},
		DisplayName: testName,
		Labels: &map[string]string{
			"foo": "bar",
		},
		NetworkConfig: &vpn.NetworkConfig{
			PredefinedNetworkPrefix: new(testPredefinedNetworkPrefix),
			RoutingTableId:          new(testRoutingTableId),
		},
		PlanId:      testPlanId,
		RoutingType: testRoutingType,
	}
	for _, mod := range mods {
		mod(&payload)
	}

	return payload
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
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "required only",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, labelsFlag)
				delete(flagValues, bgpLocalAsnFlag)
				delete(flagValues, bgpOverrideAdvertisedRoutesFlag)
				delete(flagValues, predefinedNetworkPrefixFlag)
				delete(flagValues, routingTableIdFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Labels = nil
				model.Bgp = nil
				model.NetworkConfig = nil
			}),
		},
		{
			description: "predefined network prefix only",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, routingTableIdFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.NetworkConfig.RoutingTableId = nil
			}),
		},
		{
			description: "routing table id only",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, predefinedNetworkPrefixFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.NetworkConfig.PredefinedNetworkPrefix = nil
			}),
		},
		{
			description: "invalid predefined network prefix",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[predefinedNetworkPrefixFlag] = "not-a-cidr"
			}),
			isValid: false,
		},
		{
			description: "invalid routing table id",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[routingTableIdFlag] = "not-a-uuid"
			}),
			isValid: false,
		},
		{
			description: "multiple labels",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[labelsFlag] = "label1=foo,label2=bar"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Labels = &map[string]string{
					"label1": "foo",
					"label2": "bar",
				}
			}),
		},
		{
			description: "multiple advertised routes comma-separated",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[bgpOverrideAdvertisedRoutesFlag] = "10.10.10.10/32,10.20.20.20/32"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Bgp.OverrideAdvertisedRoutes = []string{
					"10.10.10.10/32",
					"10.20.20.20/32",
				}
			}),
		},
		{
			description: "missing required display name",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, displayNameFlag)
			}),
			isValid: false,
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
		expectedRequest vpn.ApiCreateGatewayRequest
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
				cmp.AllowUnexported(vpn.NullableString{}),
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
		async        bool
		projectLabel string
		item         *vpn.GatewayResponse
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name:    "empty",
			args:    args{},
			wantErr: false,
		},
		{
			name: "set empty response",
			args: args{
				item: &vpn.GatewayResponse{},
			},
			wantErr: false,
		},
	}
	params := testparams.NewTestParams()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := outputResult(params.Printer, tt.args.outputFormat, tt.args.async, tt.args.projectLabel, tt.args.item); (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
