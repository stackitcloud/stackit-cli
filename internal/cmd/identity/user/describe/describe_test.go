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
			params := testparams.NewTestParams()
			cmd := NewCmd(params.CmdParams)

			err := globalflags.Configure(cmd.Flags())
			if err != nil {
				t.Fatalf("configure global flags: %v", err)
			}

			for flag, val := range tt.flagValues {
				if err := cmd.Flags().Set(flag, val); err != nil {
					if !tt.isValid {
						return
					}

					t.Fatalf("setting flag --%s=%s: %v", flag, val, err)
				}
			}

			if err := cmd.Args(cmd, tt.argValues); err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("validating args: %v", err)
			}

			if err := cmd.ValidateRequiredFlags(); err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("validating required flags: %v", err)
			}

			actual, err := parseInput(params.Printer, cmd, tt.argValues)
			if tt.isValid && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !tt.isValid && err == nil {
				t.Fatalf("expected error but got none")
			}

			if tt.isValid {
				if diff := cmp.Diff(tt.expectedModel, actual); diff != "" {
					t.Errorf("model mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestBuildRequest(t *testing.T) {
	model := fixtureInputModel()
	expected := fixtureRequest()
	actual := buildRequest(testCtx, model, testClient.DefaultAPI)

	diff := cmp.Diff(
		expected,
		actual,
		cmp.AllowUnexported(identity.ApiGetUserRequest{}),
		cmpopts.IgnoreFields(identity.ApiGetUserRequest{}, "ctx", "ApiService"),
	)
	if diff != "" {
		t.Errorf("request mismatch (-want +got):\n%s", diff)
	}
}

func TestOutputResult(t *testing.T) {
	sampleUser := identity.NewUserWithDefaults()
	sampleUser.SetId(testUserId)
	sampleUser.SetDisplayName("Jane Doe")
	sampleUser.SetEmail("jane.doe@stackit.cloud")
	sampleUser.SetOrigin(identity.ORIGIN_STACKIT)

	tests := []struct {
		description  string
		outputFormat string
		user         *identity.User
		isValid      bool
	}{
		{
			description:  "nil user",
			outputFormat: "",
			user:         nil,
			isValid:      false,
		},
		{
			description:  "pretty table output",
			outputFormat: print.PrettyOutputFormat,
			user:         sampleUser,
			isValid:      true,
		},
		{
			description:  "json output",
			outputFormat: print.JSONOutputFormat,
			user:         sampleUser,
			isValid:      true,
		},
		{
			description:  "yaml output",
			outputFormat: print.YAMLOutputFormat,
			user:         sampleUser,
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
