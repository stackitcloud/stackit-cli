package list

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
	sdkConfig "github.com/stackitcloud/stackit-sdk-go/core/config"
)

const (
	testRegion = "eu01"
)

type testCtxKey struct{}

var (
	testCtx            = context.WithValue(context.Background(), testCtxKey{}, "foo")
	testClient         = &telemetrylink.APIClient{DefaultAPI: &telemetrylink.DefaultAPIService{}}
	testOrganizationId = uuid.NewString()
	testProjectId      = uuid.NewString()
	testTime           = time.Time{}
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		globalflags.RegionFlag:    testRegion,
		organizationIdFlag:        testOrganizationId,
		limitFlag:                 "10",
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

		Limit: new(int64(10)),
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *telemetrylink.ApiListOrganizationBackflushJobsRequest)) telemetrylink.ApiListOrganizationBackflushJobsRequest {
	request := testClient.DefaultAPI.ListOrganizationBackflushJobs(testCtx, testOrganizationId, testRegion)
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
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "no flag values",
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
		{
			description: "limit invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[limitFlag] = "invalid"
			}),
			isValid: false,
		},
		{
			description: "limit invalid 2",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[limitFlag] = "0"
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
		expectedRequest telemetrylink.ApiListOrganizationBackflushJobsRequest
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

			diff := cmp.Diff(request, tt.expectedRequest,
				cmp.AllowUnexported(tt.expectedRequest),
				cmpopts.EquateComparable(testCtx, telemetrylink.DefaultAPIService{}),
			)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

type testResponse struct {
	statusCode int
	body       telemetrylink.ListBackflushJobsResponse
}

func fixtureTestResponse(mods ...func(resp *testResponse)) testResponse {
	resp := testResponse{
		statusCode: 200,
	}
	for _, mod := range mods {
		mod(&resp)
	}

	return resp
}

func fixtureBackflushJobs(count int) []telemetrylink.BackflushJobResponse {
	jobs := make([]telemetrylink.BackflushJobResponse, count)
	for i := 0; i < count; i++ {
		jobs[i] = telemetrylink.BackflushJobResponse{
			Id:                   fmt.Sprintf("job-%d", i+1),
			DisplayName:          utils.Ptr("testName"),
			Description:          utils.Ptr("testDescription"),
			Status:               telemetrylink.BACKFLUSHJOBRESPONSESTATUS_ACTIVE,
			CreateTime:           testTime,
			AdditionalProperties: map[string]interface{}{},
		}
	}

	return jobs
}

func TestFetchBackflushJobs(t *testing.T) {
	tests := []struct {
		description string
		limit       int64
		responses   []testResponse
		expected    []telemetrylink.BackflushJobResponse
		fails       bool
	}{
		{
			description: "no jobs",
			responses: []testResponse{
				fixtureTestResponse(),
			},
			expected: []telemetrylink.BackflushJobResponse{},
		},
		{
			description: "jobs returned",
			responses: []testResponse{
				fixtureTestResponse(func(resp *testResponse) {
					resp.body.BackflushJobs = fixtureBackflushJobs(3)
				}),
			},
			expected: fixtureBackflushJobs(3),
		},
		{
			description: "API error",
			responses: []testResponse{
				fixtureTestResponse(func(resp *testResponse) {
					resp.statusCode = 500
				}),
			},
			fails: true,
		},
		{
			description: "limit truncates within a single page",
			limit:       2,
			responses: []testResponse{
				fixtureTestResponse(func(resp *testResponse) {
					resp.body.BackflushJobs = fixtureBackflushJobs(5)
				}),
			},
			expected: fixtureBackflushJobs(2),
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			callCount := 0
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				resp := tt.responses[callCount]
				callCount++

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(resp.statusCode)

				bs, err := json.Marshal(resp.body)
				if err != nil {
					t.Fatalf("marshal: %v", err)
				}

				_, err = w.Write(bs)
				if err != nil {
					t.Fatalf("write: %v", err)
				}
			})

			server := httptest.NewServer(handler)
			defer server.Close()

			client, err := telemetrylink.NewAPIClient(
				sdkConfig.WithEndpoint(server.URL),
				sdkConfig.WithoutAuthentication(),
			)
			if err != nil {
				t.Fatalf("failed to create test client: %v", err)
			}

			model := fixtureInputModel(func(m *inputModel) {
				if tt.limit > 0 {
					m.Limit = utils.Ptr(tt.limit)
				} else {
					m.Limit = nil
				}
			})

			got, err := fetchBackflushJobs(testCtx, model, client.DefaultAPI)
			if err != nil {
				if !tt.fails {
					t.Fatalf("fetchBackflushJobs() unexpected error: %v", err)
				}
				return
			}

			if tt.fails {
				t.Fatalf("fetchBackflushJobs() expected error, got none")
			}

			if callCount != len(tt.responses) {
				t.Errorf("fetchBackflushJobs() expected %d calls, got %d", len(tt.responses), callCount)
			}

			diff := cmp.Diff(got, tt.expected, cmpopts.EquateComparable(telemetrylink.NullableTime{}))
			if diff != "" {
				t.Errorf("fetchBackflushJobs() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	type args struct {
		outputFormat  string
		backflushJobs []telemetrylink.BackflushJobResponse
		instanceLabel string
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "base",
			args: args{
				backflushJobs: []telemetrylink.BackflushJobResponse{
					{
						Id:          uuid.NewString(),
						DisplayName: new("Job"),
						Description: new("Description"),
						Status:      telemetrylink.BACKFLUSHJOBRESPONSESTATUS_ACTIVE,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "set empty job",
			args: args{
				backflushJobs: []telemetrylink.BackflushJobResponse{
					{},
				},
			},
			wantErr: false,
		},
		{
			name:    "empty",
			args:    args{},
			wantErr: false,
		},
	}
	params := testparams.NewTestParams()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := outputResult(params.Printer, tt.args.outputFormat, tt.args.backflushJobs, tt.args.instanceLabel); (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
