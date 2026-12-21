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
)

type testCtxKey struct{}

var (
	testCtx              = context.WithValue(context.Background(), testCtxKey{}, "foo")
	testClient           = &identity.APIClient{DefaultAPI: &identity.DefaultAPIService{}}
	testOrgId            = uuid.NewString()
	testGroupId          = uuid.NewString()
	testUserId           = uuid.NewString()
	testNestedGroupId    = uuid.NewString()
	testServiceAccountId = uuid.NewString()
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
		userIdsFlag:        testUserId,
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
		UserIds:        []string{testUserId},
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixturePayload(mods ...func(payload *identity.UpdateGroupMembersPayload)) identity.UpdateGroupMembersPayload {
	var payload identity.UpdateGroupMembersPayload
	payload.SetMembers([]identity.UpdateMemberRequest{
		*identity.NewUpdateMemberRequest(testUserId, identity.UPDATEMEMBERREQUESTTYPE_USER),
	})

	for _, mod := range mods {
		mod(&payload)
	}

	return payload
}

func fixtureRequest(mods ...func(request *identity.ApiUpdateGroupMembersRequest)) identity.ApiUpdateGroupMembersRequest {
	request := testClient.DefaultAPI.UpdateGroupMembers(testCtx, testOrgId, testGroupId).UpdateGroupMembersPayload(fixturePayload())
	for _, mod := range mods {
		mod(&request)
	}

	return request
}

func fixtureResponse(mods ...func(resp *identity.ListMembersResponse)) *identity.ListMembersResponse {
	member := identity.NewMember()
	member.SetId(testUserId)
	member.SetType(identity.MEMBERTYPE_USER)

	resp := identity.NewListMembersResponse([]identity.Member{*member}, 1)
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
			description: "all member types specified",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[groupIdsFlag] = testNestedGroupId
				flagValues[serviceAccountIdsFlag] = testServiceAccountId
				flagValues[userIdsFlag] = testUserId
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.GroupIds = []string{testNestedGroupId}
				model.ServiceAccountIds = []string{testServiceAccountId}
				model.UserIds = []string{testUserId}
			}),
		},
		{
			description: "no member flags specified",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, userIdsFlag)
			}),
			isValid: false,
		},
		{
			description: "invalid user-ids uuid",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[userIdsFlag] = "not-a-uuid"
			}),
			isValid: false,
		},
		{
			description: "invalid group-ids uuid",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[groupIdsFlag] = "not-a-uuid"
			}),
			isValid: false,
		},
		{
			description: "invalid service-account-ids uuid",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[serviceAccountIdsFlag] = "not-a-uuid"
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
			description: "invalid group-id arg uuid",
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
		expectedRequest identity.ApiUpdateGroupMembersRequest
	}{
		{
			description:     "base request",
			model:           fixtureInputModel(),
			expectedRequest: fixtureRequest(),
		},
		{
			description: "all member types",
			model: fixtureInputModel(func(model *inputModel) {
				model.GroupIds = []string{testNestedGroupId}
				model.ServiceAccountIds = []string{testServiceAccountId}
			}),
			expectedRequest: fixtureRequest(func(request *identity.ApiUpdateGroupMembersRequest) {
				*request = request.UpdateGroupMembersPayload(fixturePayload(func(payload *identity.UpdateGroupMembersPayload) {
					payload.SetMembers([]identity.UpdateMemberRequest{
						*identity.NewUpdateMemberRequest(testUserId, identity.UPDATEMEMBERREQUESTTYPE_USER),
						*identity.NewUpdateMemberRequest(testNestedGroupId, identity.UPDATEMEMBERREQUESTTYPE_GROUP),
						*identity.NewUpdateMemberRequest(testServiceAccountId, identity.UPDATEMEMBERREQUESTTYPE_SERVICE_ACCOUNT),
					})
				}))
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			actual := buildRequest(testCtx, tt.model, testClient.DefaultAPI)

			diff := cmp.Diff(
				tt.expectedRequest,
				actual,
				cmp.AllowUnexported(identity.ApiUpdateGroupMembersRequest{}),
				cmpopts.IgnoreFields(identity.ApiUpdateGroupMembersRequest{}, "ctx", "ApiService"),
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
		resp         *identity.ListMembersResponse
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
