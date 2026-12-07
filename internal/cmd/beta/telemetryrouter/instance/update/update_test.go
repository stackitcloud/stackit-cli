package update

import (
	"context"
	"testing"

	telemetryrouter "github.com/stackitcloud/stackit-sdk-go/services/telemetryrouter/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
)

type testCtxKey struct{}

const (
	testRegion = "eu01"
)

var (
	testCtx        = context.WithValue(context.Background(), testCtxKey{}, "foo")
	testClient     = &telemetryrouter.APIClient{DefaultAPI: &telemetryrouter.DefaultAPIService{}}
	testProjectId  = uuid.NewString()
	testInstanceId = uuid.NewString()
)

func fixtureArgValues(mods ...func(argValues []string)) []string {
	argValues := []string{
		testInstanceId,
	}
	for _, mod := range mods {
		mod(argValues)
	}

	return argValues
}

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		globalflags.RegionFlag:    testRegion,
		displayNameFlag:           "name",
		descriptionFlag:           "Example",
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
			Region:    testRegion,
			Verbosity: globalflags.VerbosityDefault,
		},
		InstanceId:  testInstanceId,
		DisplayName: new("name"),
		Description: new("Example"),
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *telemetryrouter.ApiPartialUpdateTelemetryRouterRequest)) telemetryrouter.ApiPartialUpdateTelemetryRouterRequest {
	request := testClient.DefaultAPI.PartialUpdateTelemetryRouter(testCtx, testProjectId, testRegion, testInstanceId)

	request = request.PartialUpdateTelemetryRouterPayload(telemetryrouter.PartialUpdateTelemetryRouterPayload{
		DisplayName: new("name"),
		Description: new("Example"),
	})
	for _, mod := range mods {
		mod(&request)
	}

	return request
}

var (
	testConfigFilterAttribute1 = telemetryrouter.ConfigFilterAttributes{
		Key:     "http.method",
		Level:   telemetryrouter.CONFIGFILTERLEVEL_RESOURCE,
		Matcher: telemetryrouter.CONFIGFILTERMATCHER_EQUAL,
		Values:  []string{"GET", "HEAD"},
	}
	testConfigFilterAttribute2 = telemetryrouter.ConfigFilterAttributes{
		Key:     "http.status",
		Level:   telemetryrouter.CONFIGFILTERLEVEL_LOG_RECORD,
		Matcher: telemetryrouter.CONFIGFILTERMATCHER_NOT_EQUAL,
		Values:  []string{"500"},
	}
)

// addAdditionalProperties returns a copy of attr with a non-nil AdditionalProperties map, as
// produced by json.Unmarshal on the generated SDK type (used for --filter JSON test fixtures).
func addAdditionalProperties(attr *telemetryrouter.ConfigFilterAttributes) telemetryrouter.ConfigFilterAttributes {
	withProperties := *attr
	withProperties.AdditionalProperties = map[string]interface{}{}
	return withProperties
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description          string
		argValues            []string
		flagValues           map[string]string
		primaryFlagValues    []string
		additionalFlagValues map[string][]string
		isValid              bool
		expectedModel        *inputModel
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
			description: "required flags only (no values to update)",
			argValues:   fixtureArgValues(),
			flagValues: map[string]string{
				globalflags.ProjectIdFlag: testProjectId,
				globalflags.RegionFlag:    testRegion,
			},
			isValid: false,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{
					ProjectId: testProjectId,
					Verbosity: globalflags.VerbosityDefault,
				},
				InstanceId: testInstanceId,
			},
		},
		{
			description: "update all fields",
			argValues:   fixtureArgValues(),
			flagValues: map[string]string{
				globalflags.ProjectIdFlag: testProjectId,
				globalflags.RegionFlag:    testRegion,
				displayNameFlag:           "display-name",
				descriptionFlag:           "description",
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{
					ProjectId: testProjectId,
					Region:    testRegion,
					Verbosity: globalflags.VerbosityDefault,
				},
				InstanceId:  testInstanceId,
				DisplayName: new("display-name"),
				Description: new("description"),
			},
		},
		{
			description: "labels only",
			argValues:   fixtureArgValues(),
			flagValues: map[string]string{
				globalflags.ProjectIdFlag: testProjectId,
				globalflags.RegionFlag:    testRegion,
				labelsFlag:                "env=prod,team=sre",
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{
					ProjectId: testProjectId,
					Region:    testRegion,
					Verbosity: globalflags.VerbosityDefault,
				},
				InstanceId: testInstanceId,
				Labels:     &map[string]string{"env": "prod", "team": "sre"},
			},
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
			description: "instance id invalid 1",
			argValues:   []string{""},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "instance id invalid 2",
			argValues:   []string{"invalid-uuid"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "filter JSON produces expected ConfigFilterPatch",
			argValues:   fixtureArgValues(),
			flagValues:  fixtureFlagValues(),
			additionalFlagValues: map[string][]string{
				filterFlag: {
					`{"attributes": [` +
						`{"key": "http.method", "level": "resource", "matcher": "=", "values": ["GET", "HEAD"]},` +
						`{"key": "http.status", "level": "logRecord", "matcher": "!=", "values": ["500"]}` +
						`]}`,
				},
			},
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Filter = &telemetryrouter.ConfigFilterPatch{
					Attributes: []telemetryrouter.ConfigFilterAttributes{
						addAdditionalProperties(&testConfigFilterAttribute1),
						addAdditionalProperties(&testConfigFilterAttribute2),
					},
					AdditionalProperties: map[string]interface{}{},
				}
			}),
		},
		{
			description: "invalid filter JSON produces a parseInput error",
			argValues:   fixtureArgValues(),
			flagValues:  fixtureFlagValues(),
			additionalFlagValues: map[string][]string{
				filterFlag: {`{"attributes": [`},
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInputWithAdditionalFlags(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.additionalFlagValues, tt.isValid)
		})
	}
}

func TestBuildRequest(t *testing.T) {
	tests := []struct {
		description     string
		model           *inputModel
		expectedRequest telemetryrouter.ApiPartialUpdateTelemetryRouterRequest
	}{
		{
			description:     "base",
			model:           fixtureInputModel(),
			expectedRequest: fixtureRequest(),
		},
		{
			description: "required fields only",
			model: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{
					ProjectId: testProjectId,
					Region:    testRegion,
					Verbosity: globalflags.VerbosityDefault,
				},
				InstanceId: testInstanceId,
			},
			expectedRequest: testClient.DefaultAPI.PartialUpdateTelemetryRouter(testCtx, testProjectId, testRegion, testInstanceId).
				PartialUpdateTelemetryRouterPayload(telemetryrouter.PartialUpdateTelemetryRouterPayload{}),
		},
		{
			description: "description only leaves display name and filter unset",
			model: fixtureInputModel(func(model *inputModel) {
				model.DisplayName = nil
			}),
			expectedRequest: fixtureRequest().PartialUpdateTelemetryRouterPayload(telemetryrouter.PartialUpdateTelemetryRouterPayload{
				Description: new("Example"),
			}),
		},
		{
			description: "filter disabled only",
			model: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{
					ProjectId: testProjectId,
					Region:    testRegion,
					Verbosity: globalflags.VerbosityDefault,
				},
				InstanceId: testInstanceId,
				Filter:     &telemetryrouter.ConfigFilterPatch{Disabled: new(true)},
			},
			expectedRequest: fixtureRequest().PartialUpdateTelemetryRouterPayload(telemetryrouter.PartialUpdateTelemetryRouterPayload{
				Filter: &telemetryrouter.ConfigFilterPatch{Disabled: new(true)},
			}),
		},
		{
			description: "with filter attributes",
			model: fixtureInputModel(func(model *inputModel) {
				model.Filter = &telemetryrouter.ConfigFilterPatch{
					Attributes: []telemetryrouter.ConfigFilterAttributes{testConfigFilterAttribute1, testConfigFilterAttribute2},
				}
			}),
			expectedRequest: fixtureRequest().PartialUpdateTelemetryRouterPayload(telemetryrouter.PartialUpdateTelemetryRouterPayload{
				DisplayName: new("name"),
				Description: new("Example"),
				Filter: &telemetryrouter.ConfigFilterPatch{
					Attributes: []telemetryrouter.ConfigFilterAttributes{testConfigFilterAttribute1, testConfigFilterAttribute2},
				},
			}),
		},
		{
			description: "with labels",
			model: fixtureInputModel(func(model *inputModel) {
				model.Labels = &map[string]string{"env": "prod"}
			}),
			expectedRequest: fixtureRequest().PartialUpdateTelemetryRouterPayload(telemetryrouter.PartialUpdateTelemetryRouterPayload{
				DisplayName:    new("name"),
				Description:    new("Example"),
				ResourceLabels: &map[string]string{"env": "prod"},
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			request := buildRequest(testCtx, tt.model, testClient.DefaultAPI)

			diff := cmp.Diff(request, tt.expectedRequest,
				cmp.AllowUnexported(tt.expectedRequest),
				cmpopts.EquateComparable(testCtx, telemetryrouter.DefaultAPIService{}),
			)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		async        bool
		instance     *telemetryrouter.TelemetryRouterResponse
		wantErr      bool
	}{
		{
			description: "nil response",
			instance:    nil,
			wantErr:     true,
		},
		{
			description: "default output",
			instance:    &telemetryrouter.TelemetryRouterResponse{},
			wantErr:     false,
		},
		{
			description: "async output",
			instance:    &telemetryrouter.TelemetryRouterResponse{},
			async:       true,
			wantErr:     false,
		},
		{
			description:  "json output",
			instance:     &telemetryrouter.TelemetryRouterResponse{},
			outputFormat: print.JSONOutputFormat,
			wantErr:      false,
		},
		{
			description:  "yaml output",
			instance:     &telemetryrouter.TelemetryRouterResponse{},
			outputFormat: print.YAMLOutputFormat,
			wantErr:      false,
		},
	}

	params := testparams.NewTestParams()

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.async, "label", tt.instance)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
