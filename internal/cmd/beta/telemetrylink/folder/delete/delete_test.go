package delete

import (
	"context"
	"testing"

	"github.com/spf13/cobra"
	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
)

const (
	testRegion = "eu01"
)

type testCtxKey struct{}

var (
	testCtx      = context.WithValue(context.Background(), testCtxKey{}, "foo")
	testClient   = &telemetrylink.APIClient{DefaultAPI: &telemetrylink.DefaultAPIService{}}
	testFolderId = uuid.NewString()
)

// Flags
func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.RegionFlag: testRegion,
		folderIdFlag:           testFolderId,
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
			Region:    testRegion,
			Verbosity: globalflags.VerbosityDefault,
		},
		FolderId: testFolderId,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

// Request
func fixtureFolderRequest(mods ...func(request *telemetrylink.ApiDeleteFolderTelemetryLinkRequest)) telemetrylink.ApiDeleteFolderTelemetryLinkRequest {
	request := testClient.DefaultAPI.DeleteFolderTelemetryLink(testCtx, testFolderId, testRegion)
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
	}{
		{
			description:   "base",
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "no values provided",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "folder id missing (required)",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, folderIdFlag)
			}),
			isValid: false,
		},
		{
			description: "folder id invalid 1",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[folderIdFlag] = ""
			}),
			isValid: false,
		},
		{
			description: "folder id invalid 2",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[folderIdFlag] = "invalid-uuid"
			}),
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, func(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
				return parseInput(p, cmd)
			}, tt.expectedModel, nil, tt.flagValues, tt.isValid)
		})
	}
}

func TestBuildRequest(t *testing.T) {
	tests := []struct {
		description     string
		model           *inputModel
		expectedRequest telemetrylink.ApiDeleteFolderTelemetryLinkRequest
	}{
		{
			description:     "base case",
			model:           fixtureInputModel(),
			expectedRequest: fixtureFolderRequest(),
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
