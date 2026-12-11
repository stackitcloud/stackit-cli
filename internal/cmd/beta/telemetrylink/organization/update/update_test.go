package update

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
		DisplayName:       new(testDisplayName),
		Description:       new(testDescription),
		Enabled:           new(true),
		OrganizationId:    testOrganizationId,
		TelemetryRouterId: new(testTelemetryRouterId),
		AccessToken:       new(testAccessToken),
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *telemetrylink.ApiPartialUpdateOrganizationTelemetryLinkRequest)) telemetrylink.ApiPartialUpdateOrganizationTelemetryLinkRequest {
	request := testClient.DefaultAPI.PartialUpdateOrganizationTelemetryLink(testCtx, testOrganizationId, testRegion)
	request = request.PartialUpdateOrganizationTelemetryLinkPayload(telemetrylink.PartialUpdateOrganizationTelemetryLinkPayload{
		DisplayName:       new(testDisplayName),
		Description:       new(testDescription),
		Enabled:           new(true),
		TelemetryRouterId: new(testTelemetryRouterId),
		AccessToken:       new(testAccessToken),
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
				delete(flagValues, displayNameFlag)
				delete(flagValues, telemetryRouterIdFlag)
				delete(flagValues, accessTokenFlag)
				delete(flagValues, enabledFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Description = nil
				model.TelemetryRouterId = nil
				model.AccessToken = nil
				model.Enabled = nil
				model.DisplayName = nil
			}),
		},
		{
			description: "no values provided",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "labels only",
			flagValues: map[string]string{
				globalflags.RegionFlag: testRegion,
				labelsFlag:             "env=prod,team=sre",
				organizationIdFlag:     testOrganizationId,
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{
					Region:    testRegion,
					Verbosity: globalflags.VerbosityDefault,
				},
				OrganizationId: testOrganizationId,
				Labels:         &map[string]*string{"env": new("prod"), "team": new("sre")},
			},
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
			description: "token from explicit stdin",
			stdin:       "stdin-pw\n",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[accessTokenFlag] = "-"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.AccessToken = new("stdin-pw")
			}),
		},
		{
			description: "omitted password is not updated",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, accessTokenFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.AccessToken = nil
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
		expectedRequest telemetrylink.ApiPartialUpdateOrganizationTelemetryLinkRequest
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
				model.DisplayName = nil
				model.Enabled = nil
				model.TelemetryRouterId = nil
				model.AccessToken = nil
			}),
			expectedRequest: fixtureRequest().PartialUpdateOrganizationTelemetryLinkPayload(telemetrylink.PartialUpdateOrganizationTelemetryLinkPayload{
				DisplayName:       nil,
				Description:       nil,
				Enabled:           nil,
				TelemetryRouterId: nil,
				AccessToken:       nil,
			}),
		},
		{
			description: "with labels",
			model: fixtureInputModel(func(model *inputModel) {
				model.Labels = &map[string]*string{"env": new("prod")}
			}),
			expectedRequest: fixtureRequest().PartialUpdateOrganizationTelemetryLinkPayload(telemetrylink.PartialUpdateOrganizationTelemetryLinkPayload{
				DisplayName:       new(testDisplayName),
				Description:       new(testDescription),
				ResourceLabels:    &map[string]*string{"env": new("prod")},
				AccessToken:       new(testAccessToken),
				Enabled:           new(true),
				TelemetryRouterId: new(testTelemetryRouterId),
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
			err := outputResult(params.Printer, tt.model, true, "label", tt.instance)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
