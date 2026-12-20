package describe

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"
)

type testCtxKey struct{}

var (
	testCtx     = context.WithValue(context.Background(), testCtxKey{}, "foo")
	testClient  = &identity.APIClient{DefaultAPI: &identity.DefaultAPIService{}}
	testOrgId   = uuid.NewString()
	testGroupId = uuid.NewString()
)

func fixtureArgValues(mods ...func(argValues []string)) []string {
	argValues := []string{
		testGroupId,
	}
	for _, mod := range mods {
		mod(argValues)
	}

	return argValues
}

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrgId,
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
		},
		OrganizationId: testOrgId,
		GroupId:        testGroupId,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *identity.ApiGetGroupRequest)) identity.ApiGetGroupRequest {
	request := testClient.DefaultAPI.GetGroup(testCtx, testOrgId, testGroupId)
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
			description: "no args",
			argValues:   []string{},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "invalid user id",
			argValues:   []string{"not-a-uuid"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "missing organization-id",
			argValues:   fixtureArgValues(),
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "invalid organization-id",
			argValues:   fixtureArgValues(),
			flagValues: map[string]string{
				organizationIdFlag: "invalid-uuid",
			},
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
		expectedRequest identity.ApiGetGroupRequest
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

			diff := cmp.Diff(
				tt.expectedRequest,
				request,
				cmp.AllowUnexported(identity.ApiGetGroupRequest{}),
				cmpopts.IgnoreFields(identity.ApiGetGroupRequest{}, "ctx", "ApiService"),
			)
			if diff != "" {
				t.Errorf("request mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	newSampleGroup := func() *identity.Group {
		sampleGroup := identity.NewGroupWithDefaults()
		sampleGroup.SetId(testGroupId)
		sampleGroup.SetDisplayName("testGroupName")
		sampleGroup.SetDescription("testGroupDescription")
		sampleGroup.SetIsTopLevel(true)
		sampleGroup.SetOrigin(identity.ORIGIN_STACKIT)

		return sampleGroup
	}

	tests := []struct {
		description  string
		outputFormat string
		group        *identity.Group
		isValid      bool
	}{
		{
			description:  "nil group",
			outputFormat: print.PrettyOutputFormat,
			group:        nil,
			isValid:      false,
		},
		{
			description:  "pretty table output",
			outputFormat: print.PrettyOutputFormat,
			group:        newSampleGroup(),
			isValid:      true,
		},
		{
			description:  "json output",
			outputFormat: print.JSONOutputFormat,
			group:        newSampleGroup(),
			isValid:      true,
		},
		{
			description:  "yaml output",
			outputFormat: print.YAMLOutputFormat,
			group:        newSampleGroup(),
			isValid:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()

			err := outputResult(params.Printer, tt.outputFormat, tt.group)
			if tt.isValid && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if !tt.isValid && err == nil {
				t.Errorf("expected error but got none")
			}
		})
	}
}
