package update

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"

	modelexperiments "github.com/stackitcloud/stackit-sdk-go/services/modelexperiments/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

type testCtxKey struct{}

const (
	testRegion = "eu01"
	testName   = "example"
)

var (
	testCtx        = context.WithValue(context.Background(), testCtxKey{}, "foo")
	testClient     = &modelexperiments.APIClient{DefaultAPI: modelexperiments.DefaultAPIServiceMock{}}
	testProjectId  = uuid.NewString()
	testInstanceId = uuid.NewString()
)

func fixtureFlagValues(mods ...func(map[string]string)) map[string]string {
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
	argValues := []string{testInstanceId}
	for _, mod := range mods {
		mod(argValues)
	}

	return argValues
}

func fixtureInputModel(mods ...func(*inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			ProjectId: testProjectId,
			Region:    testRegion,
			Verbosity: globalflags.VerbosityDefault,
		},
		InstanceId: testInstanceId,
	}

	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(*modelexperiments.ApiPartialUpdateInstanceRequest)) modelexperiments.ApiPartialUpdateInstanceRequest {
	request := testClient.DefaultAPI.PartialUpdateInstance(testCtx, testProjectId, testRegion, testInstanceId)

	payload := modelexperiments.PartialUpdateInstancePayload{
		Name: utils.Ptr(testName),
	}

	request = request.PartialUpdateInstancePayload(payload)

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
			description: "name",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = testName
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Name = utils.Ptr(testName)
			}),
		},
		{
			description: "description",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[descriptionFlag] = "team tracking server"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Description = utils.Ptr("team tracking server")
			}),
		},
		{
			description: "labels",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[labelsFlag] = "env=prod,team=ml"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				labels := map[string]*string{
					"env":  utils.Ptr("prod"),
					"team": utils.Ptr("ml"),
				}
				model.Labels = &labels
			}),
		},
		{
			description: "retention",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[retentionFlag] = "30d"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Retention = utils.Ptr("30d")
			}),
		},
		{
			description: "no update flags",
			argValues:   fixtureArgValues(),
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "no values",
			argValues:   []string{},
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "no arg values",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = testName
			}),
			isValid: false,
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
				flagValues[nameFlag] = testName
			}),
			isValid: false,
		},
		{
			description: "project id invalid",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[globalflags.ProjectIdFlag] = "invalid-uuid"
				flagValues[nameFlag] = testName
			}),
			isValid: false,
		},
		{
			description: "project id invalid 1",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[globalflags.ProjectIdFlag] = ""
				flagValues[nameFlag] = testName
			}),
			isValid: false,
		},
		{
			description: "instance id invalid",
			argValues:   []string{"invalid-uuid"},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = testName
			}),
			isValid: false,
		},
		{
			description: "instance id missing",
			argValues:   []string{""},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = testName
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
		expectedRequest modelexperiments.ApiPartialUpdateInstanceRequest
	}{
		{
			description: "name",
			model: fixtureInputModel(func(model *inputModel) {
				model.Name = utils.Ptr(testName)
			}),
			expectedRequest: fixtureRequest(),
		},
		{
			description: "description",
			model: fixtureInputModel(func(model *inputModel) {
				model.Description = utils.Ptr("team tracking server")
			}),
			expectedRequest: func() modelexperiments.ApiPartialUpdateInstanceRequest {
				request := testClient.DefaultAPI.PartialUpdateInstance(testCtx, testProjectId, testRegion, testInstanceId)

				request = request.PartialUpdateInstancePayload(modelexperiments.PartialUpdateInstancePayload{Description: utils.Ptr("team tracking server")})

				return request
			}(),
		},
		{
			description: "labels",
			model: fixtureInputModel(func(model *inputModel) {
				labels := map[string]*string{
					"env":  utils.Ptr("prod"),
					"team": utils.Ptr("ml"),
				}
				model.Labels = &labels
			}),
			expectedRequest: func() modelexperiments.ApiPartialUpdateInstanceRequest {
				request := testClient.DefaultAPI.PartialUpdateInstance(testCtx, testProjectId, testRegion, testInstanceId)

				labels := map[string]*string{
					"env":  utils.Ptr("prod"),
					"team": utils.Ptr("ml"),
				}

				return request.PartialUpdateInstancePayload(modelexperiments.PartialUpdateInstancePayload{Labels: &labels})
			}(),
		},
		{
			description: "retention",
			model: fixtureInputModel(func(model *inputModel) {
				model.Retention = utils.Ptr("30d")
			}),
			expectedRequest: func() modelexperiments.ApiPartialUpdateInstanceRequest {
				request := testClient.DefaultAPI.PartialUpdateInstance(testCtx, testProjectId, testRegion, testInstanceId)

				request = request.PartialUpdateInstancePayload(modelexperiments.PartialUpdateInstancePayload{DeletedExperimentRetention: utils.Ptr("30d")})

				return request
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			request := buildRequest(testCtx, tt.model, testClient)

			diff := cmp.Diff(request, tt.expectedRequest, cmp.AllowUnexported(tt.expectedRequest), cmpopts.EquateComparable(testCtx))

			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		name    string
		resp    *modelexperiments.PartialUpdateInstanceResponse
		wantErr bool
	}{
		{
			name:    "nil response",
			resp:    nil,
			wantErr: true,
		},
		{
			name: "empty instance",
			resp: &modelexperiments.PartialUpdateInstanceResponse{
				Instance: modelexperiments.Instance{},
			},
			wantErr: false,
		},
	}

	params := testparams.NewTestParams()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := outputResult(params.Printer, fixtureInputModel(), tt.resp); (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
