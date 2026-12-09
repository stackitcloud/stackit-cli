package create

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/spf13/cobra"
	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
)

const (
	testRegion      = "eu01"
	testDisplayName = "my-telemetrylink-instance"
	testDescription = "my link description"
	testAccessToken = "test-access-token"
	testTokenFile   = "token.txt"
)

type testCtxKey struct{}

var (
	testCtx               = context.WithValue(context.Background(), testCtxKey{}, "foo")
	testClient            = &telemetrylink.APIClient{DefaultAPI: &telemetrylink.DefaultAPIService{}}
	testOrganizationId    = uuid.NewString()
	testProjectId         = uuid.NewString()
	testTelemetryRouterId = uuid.NewString()
)

// Flags
func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		globalflags.RegionFlag:    testRegion,
		displayNameFlag:           testDisplayName,
		descriptionFlag:           testDescription,
		enabledFlag:               "true",
		organizationIdFlag:        testOrganizationId,
		telemetryRouterIdFlag:     testTelemetryRouterId,
		accessTokenFlag:           "@" + testTokenFile,
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

// Input Model
func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			ProjectId: testProjectId,
			Region:    testRegion,
			Verbosity: globalflags.VerbosityDefault,
		},
		DisplayName:       testDisplayName,
		Description:       new(testDescription),
		Enabled:           new(true),
		OrganizationId:    testOrganizationId,
		TelemetryRouterId: testTelemetryRouterId,
		AccessToken:       testAccessToken,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *telemetrylink.ApiCreateOrUpdateOrganizationTelemetryLinkRequest)) telemetrylink.ApiCreateOrUpdateOrganizationTelemetryLinkRequest {
	request := testClient.DefaultAPI.CreateOrUpdateOrganizationTelemetryLink(testCtx, testOrganizationId, testRegion)
	request = request.CreateOrUpdateOrganizationTelemetryLinkPayload(telemetrylink.CreateOrUpdateOrganizationTelemetryLinkPayload{
		DisplayName:       testDisplayName,
		Description:       new(testDescription),
		Enabled:           new(true),
		TelemetryRouterId: testTelemetryRouterId,
		AccessToken:       testAccessToken,
	})

	for _, mod := range mods {
		mod(&request)
	}

	return request
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description   string
		flagValues    map[string]string
		isValid       bool
		expectedModel *inputModel
		stdin         string
	}{
		{
			description:   "base",
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "optional flags omitted",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, descriptionFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Description = nil
			}),
		},
		{
			description: "no values provided",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "with labels",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[labelsFlag] = "env=prod,team=sre"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Labels = &map[string]string{"env": "prod", "team": "sre"}
			}),
		},
		{
			description: "telemetry router id missing (required)",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, telemetryRouterIdFlag)
			}),
			isValid: false,
		},
		{
			description: "access token missing (required)",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, accessTokenFlag)
			}),
			isValid: false,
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
		{
			description: "display name missing (required)",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, displayNameFlag)
			}),
			isValid: false,
		},
		{
			description: "token from explicit stdin",
			stdin:       "stdin-pw\n",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[accessTokenFlag] = "-"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.AccessToken = "stdin-pw"
			}),
		},
		{
			description: "literal password rejected",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[accessTokenFlag] = "top-secret"
			}),
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, func(params *types.CmdParams) *cobra.Command {
				params.Fs = fstest.MapFS{
					testTokenFile: {Data: []byte(testAccessToken)},
				}
				params.Printer.StdIn = strings.NewReader(tt.stdin)

				return NewCmd(params)
			}, func(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
				return parseInput(p, cmd)
			}, tt.expectedModel, nil, tt.flagValues, tt.isValid)
		})
	}
}

func TestBuildRequest(t *testing.T) {
	tests := []struct {
		description     string
		model           *inputModel
		expectedRequest telemetrylink.ApiCreateOrUpdateOrganizationTelemetryLinkRequest
	}{
		{
			description:     "base case",
			model:           fixtureInputModel(),
			expectedRequest: fixtureRequest(),
		},
		{
			description: "no optional values",
			model: fixtureInputModel(func(model *inputModel) {
				model.Description = nil
			}),
			expectedRequest: fixtureRequest().CreateOrUpdateOrganizationTelemetryLinkPayload(telemetrylink.CreateOrUpdateOrganizationTelemetryLinkPayload{
				DisplayName:       testDisplayName,
				Description:       nil,
				Enabled:           new(true),
				TelemetryRouterId: testTelemetryRouterId,
				AccessToken:       testAccessToken,
			}),
		},
		{
			description: "with labels",
			model: fixtureInputModel(func(model *inputModel) {
				model.Labels = &map[string]string{"env": "prod"}
			}),
			expectedRequest: fixtureRequest().CreateOrUpdateOrganizationTelemetryLinkPayload(telemetrylink.CreateOrUpdateOrganizationTelemetryLinkPayload{
				DisplayName:       testDisplayName,
				Description:       new(testDescription),
				TelemetryRouterId: testTelemetryRouterId,
				AccessToken:       testAccessToken,
				Enabled:           new(true),
				ResourceLabels:    &map[string]string{"env": "prod"},
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			request := buildRequest(testCtx, tt.model, testClient)

			diff := cmp.Diff(tt.expectedRequest, request,
				cmp.AllowUnexported(tt.expectedRequest),
				cmpopts.EquateComparable(testCtx, telemetrylink.DefaultAPIService{}),
			)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		instance    *telemetrylink.TelemetryLinkResponse
		wantErr     bool
	}{
		{
			description: "nil response",
			instance:    nil,
			wantErr:     true,
		},
		{
			description: "model is nil",
			instance:    &telemetrylink.TelemetryLinkResponse{},
			model:       nil,
			wantErr:     true,
		},
		{
			description: "global flag nil",
			instance:    &telemetrylink.TelemetryLinkResponse{},
			model:       &inputModel{GlobalFlagModel: nil},
			wantErr:     true,
		},
		{
			description: "default output",
			instance:    &telemetrylink.TelemetryLinkResponse{},
			model:       &inputModel{GlobalFlagModel: &globalflags.GlobalFlagModel{}},
			wantErr:     false,
		},
		{
			description: "json output",
			instance:    &telemetrylink.TelemetryLinkResponse{},
			model:       &inputModel{GlobalFlagModel: &globalflags.GlobalFlagModel{OutputFormat: print.JSONOutputFormat}},
			wantErr:     false,
		},
		{
			description: "yaml output",
			instance:    &telemetrylink.TelemetryLinkResponse{},
			model:       &inputModel{GlobalFlagModel: &globalflags.GlobalFlagModel{OutputFormat: print.YAMLOutputFormat}},
			wantErr:     false,
		},
	}

	params := testparams.NewTestParams()

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.model, "label", tt.instance)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
