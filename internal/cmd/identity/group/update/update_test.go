package update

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
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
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
		displayNameFlag:    "platform-team",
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
		DisplayName:    utils.Ptr("platform-team"),
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixturePayload(mods ...func(payload *identity.UpdateGroupPayload)) identity.UpdateGroupPayload {
	var payload identity.UpdateGroupPayload
	payload.SetDisplayName("platform-team")

	for _, mod := range mods {
		mod(&payload)
	}

	return payload
}

func fixtureRequest(mods ...func(request *identity.ApiUpdateGroupRequest)) identity.ApiUpdateGroupRequest {
	request := testClient.DefaultAPI.UpdateGroup(testCtx, testOrgId, testGroupId).UpdateGroupPayload(fixturePayload())
	for _, mod := range mods {
		mod(&request)
	}

	return request
}

func fixtureResponse(mods ...func(resp *identity.UpdateGroupResponse)) *identity.UpdateGroupResponse {
	resp := &identity.UpdateGroupResponse{}
	resp.SetId(testGroupId)

	for _, mod := range mods {
		mod(resp)
	}

	return resp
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
			description: "all flags specified",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[descriptionFlag] = "Platform engineering team"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Description = utils.Ptr("Platform engineering team")
			}),
		},
		{
			description: "only description specified",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, displayNameFlag)
				flagValues[descriptionFlag] = "Platform engineering team"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.DisplayName = nil
				model.Description = utils.Ptr("Platform engineering team")
			}),
		},
		{
			description: "no update flags specified",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, displayNameFlag)
			}),
			isValid: false,
		},
		{
			description: "missing group-id arg",
			argValues:   []string{},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "invalid group-id uuid",
			argValues:   []string{"not-a-uuid"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "too many args",
			argValues:   []string{testGroupId, "extra-arg"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "missing organization-id",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, organizationIdFlag)
			}),
			isValid: false,
		},
		{
			description: "invalid organization-id uuid",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[organizationIdFlag] = "not-a-uuid"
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
		expectedRequest identity.ApiUpdateGroupRequest
	}{
		{
			description:     "base request",
			model:           fixtureInputModel(),
			expectedRequest: fixtureRequest(),
		},
		{
			description: "with display-name and description",
			model: fixtureInputModel(func(model *inputModel) {
				model.Description = utils.Ptr("Platform engineering team")
			}),
			expectedRequest: fixtureRequest(func(request *identity.ApiUpdateGroupRequest) {
				*request = request.UpdateGroupPayload(fixturePayload(func(payload *identity.UpdateGroupPayload) {
					payload.SetDescription("Platform engineering team")
				}))
			}),
		},
		{
			description: "with only description",
			model: fixtureInputModel(func(model *inputModel) {
				model.DisplayName = nil
				model.Description = utils.Ptr("Platform engineering team")
			}),
			expectedRequest: fixtureRequest(func(request *identity.ApiUpdateGroupRequest) {
				var payload identity.UpdateGroupPayload
				payload.SetDescription("Platform engineering team")
				*request = request.UpdateGroupPayload(payload)
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			actual := buildRequest(testCtx, tt.model, testClient.DefaultAPI)

			diff := cmp.Diff(
				tt.expectedRequest,
				actual,
				cmp.AllowUnexported(identity.ApiUpdateGroupRequest{}),
				cmpopts.IgnoreFields(identity.ApiUpdateGroupRequest{}, "ctx", "ApiService"),
			)
			if diff != "" {
				t.Errorf("request mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		resp         *identity.UpdateGroupResponse
		isValid      bool
	}{
		{
			description:  "nil response",
			outputFormat: "",
			resp:         nil,
			isValid:      false,
		},
		{
			description:  "default output",
			outputFormat: "",
			resp:         fixtureResponse(),
			isValid:      true,
		},
		{
			description:  "pretty output",
			outputFormat: print.PrettyOutputFormat,
			resp:         fixtureResponse(),
			isValid:      true,
		},
		{
			description:  "json output",
			outputFormat: print.JSONOutputFormat,
			resp:         fixtureResponse(),
			isValid:      true,
		},
		{
			description:  "yaml output",
			outputFormat: print.YAMLOutputFormat,
			resp:         fixtureResponse(),
			isValid:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()

			err := outputResult(params.Printer, tt.outputFormat, testGroupId, tt.resp)
			if tt.isValid && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if !tt.isValid && err == nil {
				t.Errorf("expected error but got none")
			}
		})
	}
}
