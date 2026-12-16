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
	testCtx    = context.WithValue(context.Background(), testCtxKey{}, "foo")
	testClient = &identity.APIClient{DefaultAPI: &identity.DefaultAPIService{}}
	testOrgId  = uuid.NewString()
	testUserId = uuid.NewString()
)

func fixtureArgValues(mods ...func(argValues []string)) []string {
	argValues := []string{
		testUserId,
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
		UserId:         testUserId,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *identity.ApiGetUserRequest)) identity.ApiGetUserRequest {
	request := testClient.DefaultAPI.GetUser(testCtx, testOrgId, testUserId)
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
		expectedRequest identity.ApiGetUserRequest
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
				cmp.AllowUnexported(identity.ApiGetUserRequest{}),
				cmpopts.IgnoreFields(identity.ApiGetUserRequest{}, "ctx", "ApiService"),
			)
			if diff != "" {
				t.Errorf("request mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	newSampleUser := func() *identity.User {
		sampleUser := identity.NewUserWithDefaults()
		sampleUser.SetId(testUserId)
		sampleUser.SetDisplayName("Jane Doe")
		sampleUser.SetEmail("jane.doe@stackit.cloud")
		sampleUser.SetOrigin(identity.ORIGIN_STACKIT)

		return sampleUser
	}

	tests := []struct {
		description  string
		outputFormat string
		user         *identity.User
		isValid      bool
	}{
		{
			description:  "nil user",
			outputFormat: print.PrettyOutputFormat,
			user:         nil,
			isValid:      false,
		},
		{
			description:  "pretty table output",
			outputFormat: print.PrettyOutputFormat,
			user:         newSampleUser(),
			isValid:      true,
		},
		{
			description:  "json output",
			outputFormat: print.JSONOutputFormat,
			user:         newSampleUser(),
			isValid:      true,
		},
		{
			description:  "yaml output",
			outputFormat: print.YAMLOutputFormat,
			user:         newSampleUser(),
			isValid:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()

			err := outputResult(params.Printer, tt.outputFormat, tt.user)
			if tt.isValid && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if !tt.isValid && err == nil {
				t.Errorf("expected error but got none")
			}
		})
	}
}
