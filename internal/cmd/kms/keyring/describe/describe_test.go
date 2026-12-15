package describe

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
	kms "github.com/stackitcloud/stackit-sdk-go/services/kms/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

type testCtxKey struct{}

var testCtx = context.WithValue(context.Background(), testCtxKey{}, "foo")
var testClient = &kms.APIClient{DefaultAPI: &kms.DefaultAPIService{}}
var testProjectId = uuid.NewString()
var testKeyRingID = uuid.NewString()
var testTime = time.Time{}

const testRegion = "eu01"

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

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			ProjectId: testProjectId,
			Region:    testRegion,
			Verbosity: globalflags.VerbosityDefault,
		},
		KeyRingID: testKeyRingID,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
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
			argValues:     []string{testKeyRingID},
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
			argValues:   []string{testKeyRingID},
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "invalid key ring id",
			argValues:   []string{"!invalid-uuid"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "missing project id",
			argValues:   []string{testKeyRingID},
			flagValues:  fixtureFlagValues(func(m map[string]string) { delete(m, globalflags.ProjectIdFlag) }),
			isValid:     false,
		},
		{
			description: "invalid project id",
			argValues:   []string{testKeyRingID},
			flagValues:  fixtureFlagValues(func(m map[string]string) { m[globalflags.ProjectIdFlag] = "invalid-uuid" }),
			isValid:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInputWithViper(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestBuildRequest(t *testing.T) {
	got := buildRequest(testCtx, fixtureInputModel(), testClient)
	want := testClient.DefaultAPI.GetKeyRing(testCtx, testProjectId, testRegion, testKeyRingID)

	diff := cmp.Diff(got, want,
		cmp.AllowUnexported(want),
		cmpopts.EquateComparable(testCtx, kms.DefaultAPIService{}),
	)
	if diff != "" {
		t.Fatalf("buildRequest() mismatch (-want +got):\n%s", diff)
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description string
		outputFmt   string
		keyRing     *kms.KeyRing
		wantErr     bool
		expected    string
	}{
		{
			description: "empty",
			outputFmt:   "table",
			wantErr:     true,
		},
		{
			description: "table format",
			outputFmt:   "table",
			keyRing: &kms.KeyRing{
				Id:          testKeyRingID,
				DisplayName: "Test Key Ring",
				CreatedAt:   testTime,
				Description: utils.Ptr("This is a test key ring."),
				State:       kms.KEYRINGSTATE_ACTIVE,
			},
			expected: fmt.Sprintf(`
 ID           │ %-37s
──────────────┼──────────────────────────────────────
 DISPLAY NAME │ Test Key Ring                        
──────────────┼──────────────────────────────────────
 CREATED AT   │ %-37s
──────────────┼──────────────────────────────────────
 STATE        │ active                               
──────────────┼──────────────────────────────────────
 DESCRIPTION  │ This is a test key ring.             

`,
				testKeyRingID,
				testTime,
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()
			if err := outputResult(params.Printer, tt.outputFmt, tt.keyRing); (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}

			diff := cmp.Diff(params.Out.String(), tt.expected)
			if diff != "" {
				t.Fatalf("outputResult() output mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
