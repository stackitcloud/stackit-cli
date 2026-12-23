package create

import (
	"context"
	"testing"

	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
)

const (
	testRegion = "eu01"

	testDisplayName = "display-name"
	testDescription = "description"
)

type testCtxKey struct{}

var (
	testCtx            = context.WithValue(context.Background(), testCtxKey{}, "foo")
	testClient         = &telemetrylink.APIClient{DefaultAPI: &telemetrylink.DefaultAPIService{}}
	testOrganizationId = uuid.NewString()
	testProjectId      = uuid.NewString()
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		globalflags.RegionFlag:    testRegion,
		organizationIdFlag:        testOrganizationId,
		displayNameFlag:           testDisplayName,
		descriptionFlag:           testDescription,
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			Verbosity: globalflags.VerbosityDefault,
			ProjectId: testProjectId,
			Region:    testRegion,
		},
		OrganizationId: testOrganizationId,
		DisplayName:    new(testDisplayName),
		Description:    new(testDescription),
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *telemetrylink.ApiCreateOrganizationBackflushJobRequest)) telemetrylink.ApiCreateOrganizationBackflushJobRequest {
	request := testClient.DefaultAPI.CreateOrganizationBackflushJob(testCtx, testOrganizationId, testRegion)

	request = request.CreateOrganizationBackflushJobPayload(fixturePayload())
	for _, mod := range mods {
		mod(&request)
	}

	return request
}

func fixturePayload(mods ...func(payload *telemetrylink.CreateOrganizationBackflushJobPayload)) telemetrylink.CreateOrganizationBackflushJobPayload {
	payload := telemetrylink.CreateOrganizationBackflushJobPayload{
		DisplayName: new(testDisplayName),
		Description: new(testDescription),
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
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "organization id missing (required)",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, organizationIdFlag)
			}),
			isValid: false,
		},
		{
			description: "organization id invalid 1",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[organizationIdFlag] = ""
			}),
			isValid: false,
		},
		{
			description: "organization id invalid 2",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[organizationIdFlag] = "invalid-uuid"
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
		expectedRequest telemetrylink.ApiCreateOrganizationBackflushJobRequest
	}{
		{
			description:     "base",
			model:           fixtureInputModel(),
			expectedRequest: fixtureRequest(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			request := buildRequest(testCtx, tt.model, testClient.DefaultAPI)

			diff := cmp.Diff(tt.expectedRequest, request,
				cmp.AllowUnexported(tt.expectedRequest, telemetrylink.NullableInt32{}),
				cmpopts.EquateComparable(testCtx, telemetrylink.DefaultAPIService{}),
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
		job          *telemetrylink.BackflushJobResponse
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "base",
			args: args{
				job: new(telemetrylink.BackflushJobResponse{
					Id:          uuid.NewString(),
					DisplayName: new("Job"),
					Description: new("Backflush job"),
					Status:      telemetrylink.BACKFLUSHJOBRESPONSESTATUS_ACTIVE,
				}),
			},
			wantErr: false,
		},
		{
			name: "json output",
			args: args{
				outputFormat: print.JSONOutputFormat,
				job:          new(telemetrylink.BackflushJobResponse{}),
			},
			wantErr: false,
		},
		{
			name: "empty response",
			args: args{
				job: nil,
			},
			wantErr: true,
		},
	}
	params := testparams.NewTestParams()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := outputResult(params.Printer, tt.args.outputFormat, "label", tt.args.async, tt.args.job); (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
