package update

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
	cdn "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

const testCacheDuration = "P1DT12H"

type testCtxKey struct{}

var testCtx = context.WithValue(context.Background(), testCtxKey{}, "foo")
var testClient = &cdn.APIClient{DefaultAPI: &cdn.DefaultAPIService{}}
var testProjectId = uuid.NewString()
var testDistributionID = uuid.NewString()

const (
	testMonthlyLimitBytes int64 = 1048576
	testPwFile                  = "pw.txt"
	testPw                      = "file-pw"
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
	}
	for _, m := range mods {
		m(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			Verbosity: globalflags.VerbosityDefault,
			ProjectId: testProjectId,
		},
		DistributionID: testDistributionID,
		Regions:        nil,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(payload *cdn.PatchDistributionPayload)) cdn.ApiPatchDistributionRequest {
	req := testClient.DefaultAPI.PatchDistribution(testCtx, testProjectId, testDistributionID)
	if payload := fixturePayload(mods...); payload != nil {
		req = req.PatchDistributionPayload(*fixturePayload(mods...))
	}

	return req
}

func fixturePayload(mods ...func(payload *cdn.PatchDistributionPayload)) *cdn.PatchDistributionPayload {
	payload := cdn.NewPatchDistributionPayload()

	payload.Config = &cdn.ConfigPatch{}
	for _, m := range mods {
		m(payload)
	}

	return payload
}

func TestParseInput(t *testing.T) {
	type testCase struct {
		description string
		argValues   []string
		flagValues  map[string]string
		stdin       string
		isValid     bool
		expected    *inputModel
	}

	tests := []testCase{
		{
			description: "base",
			argValues:   []string{testDistributionID},
			flagValues:  fixtureFlagValues(),
			isValid:     true,
			expected:    fixtureInputModel(),
		},
		{
			description: "distribution id missing",
			argValues:   []string{},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "invalid distribution id",
			argValues:   []string{"invalid-uuid"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "project id missing",
			argValues:   []string{testDistributionID},
			flagValues:  fixtureFlagValues(func(flagValues map[string]string) { delete(flagValues, globalflags.ProjectIdFlag) }),
			isValid:     false,
		},
		{
			description: "invalid distribution id",
			argValues:   []string{"invalid-uuid"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "both backends",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagHTTP] = "true"
					flagValues[flagBucket] = "true"
				},
			),
			isValid: false,
		},
		{
			description: "max config without backend",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagRegions.Name()] = "EU,US"
					flagValues[flagBlockedCountries] = "DE,AT,CH"
					flagValues[flagBlockedIPs] = "127.0.0.1,10.0.0.8"
					flagValues[flagCacheKeyHeaders] = "Accept-Encoding,X-Custom"
					flagValues[flagCacheQueryStringVary] = "true"
					flagValues[flagCacheQueryStringVaryParameters] = "page,sort"
					flagValues[flagDefaultCacheDuration] = "P1DT12H"
					flagValues[flagForwardHostHeader] = "true"
					flagValues[flagLabels] = "env=prod"
					flagValues[flagLabelsToRemove] = "old-key"
					flagValues[flagLoki] = "true"
					flagValues[flagLokiUsername] = "loki-user"
					flagValues[flagLokiPassword] = "@" + testPwFile
					flagValues[flagLokiPushURL] = "https://loki.example.com"
					flagValues[flagMonthlyLimitBytes] = fmt.Sprintf("%d", testMonthlyLimitBytes)
					flagValues[flagOptimizer] = "true"
					flagValues[flagRedirects] = `{"rules":[{"matchers":[{"values":["/old/*"]}],"statusCode":301,"targetUrl":"https://example.com/new"}]}`
					flagValues[flagStripResponseCookies] = "true"
					flagValues[flagTLSEnable10] = "true"
					flagValues[flagTLSEnable11] = "false"
					flagValues[flagWAF] = `{"mode":"LOG_ONLY","paranoiaLevel":"L2"}`
				},
			),
			isValid: true,
			expected: fixtureInputModel(
				func(model *inputModel) {
					model.Regions = []cdn.Region{cdn.REGION_EU, cdn.REGION_US}
					model.BlockedCountries = []string{"DE", "AT", "CH"}
					model.BlockedIPs = []string{"127.0.0.1", "10.0.0.8"}
					model.CacheConfig = &cdn.CacheConfigPatch{
						CacheKeyHeaders:           []string{"Accept-Encoding", "X-Custom"},
						QueryStringVaryEnabled:    new(true),
						QueryStringVaryParameters: []string{"page", "sort"},
					}
					model.DefaultCacheDuration = "P1DT12H"
					model.ForwardHostHeader = new(true)
					model.Labels = &map[string]*string{
						"env":     new("prod"),
						"old-key": nil,
					}
					model.Loki = &lokiInputModel{
						Username: "loki-user",
						PushURL:  "https://loki.example.com",
						Password: testPw,
					}
					model.MonthlyLimitBytes = utils.Ptr(testMonthlyLimitBytes)
					model.Optimizer = utils.Ptr(true)
					model.Redirects = &cdn.RedirectConfig{
						Rules: []cdn.RedirectRule{
							{
								Matchers:             []cdn.Matcher{{Values: []string{"/old/*"}, AdditionalProperties: map[string]any{}}},
								StatusCode:           cdn.REDIRECTRULESTATUSCODE__301,
								TargetUrl:            "https://example.com/new",
								AdditionalProperties: map[string]any{},
							},
						},
						AdditionalProperties: map[string]any{},
					}
					model.StripResponseCookies = new(true)
					model.TLS = &cdn.TlsConfigPatch{
						EnableTls10: new(true),
						EnableTls11: new(false),
					}
					model.WAF = &cdn.WafConfigPatch{
						Mode:                 new(cdn.WAFMODE_LOG_ONLY),
						ParanoiaLevel:        new(cdn.WAFPARANOIALEVEL_L2),
						AdditionalProperties: map[string]any{},
					}
				},
			),
		},
		{
			description: "loki password explicit stdin",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagLoki] = "true"
				flagValues[flagLokiUsername] = "loki-user"
				flagValues[flagLokiPassword] = "-"
				flagValues[flagLokiPushURL] = "https://loki.example.com"
			}),
			stdin:   "stdin-pw\n",
			isValid: true,
			expected: fixtureInputModel(func(model *inputModel) {
				model.Loki = &lokiInputModel{
					Username: "loki-user",
					PushURL:  "https://loki.example.com",
					Password: "stdin-pw",
				}
			}),
		},
		{
			// Deprecated compatibility behavior; remove this case when automatic prompting is removed in 2027-04 (STACKITCLI-549).
			description: "loki password implicit stdin",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagLoki] = "true"
				flagValues[flagLokiUsername] = "loki-user"
				flagValues[flagLokiPushURL] = "https://loki.example.com"
			}),
			stdin:   "stdin-pw\n",
			isValid: true,
			expected: fixtureInputModel(func(model *inputModel) {
				model.Loki = &lokiInputModel{
					Username: "loki-user",
					PushURL:  "https://loki.example.com",
					Password: "stdin-pw",
				}
			}),
		},
		{
			description: "loki password literal rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagLoki] = "true"
				flagValues[flagLokiUsername] = "loki-user"
				flagValues[flagLokiPushURL] = "https://loki.example.com"
				flagValues[flagLokiPassword] = "top-secret"
			}),
			isValid: false,
		},
		{
			description: "max config http backend",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagHTTP] = "true"
					flagValues[flagHTTPOriginURL] = "https://origin.example.com"
					flagValues[flagHTTPOriginRequestHeaders] = "X-Example-Header: example-value, X-Another-Header: another-value"
					flagValues[flagHTTPGeofencing] = "https://dach.example.com DE,AT,CH"
				},
			),
			isValid: true,
			expected: fixtureInputModel(
				func(model *inputModel) {
					model.HTTP = &httpInputModel{
						OriginURL: "https://origin.example.com",
						OriginRequestHeaders: &map[string]string{
							"X-Example-Header": "example-value",
							"X-Another-Header": "another-value",
						},
						Geofencing: &map[string][]string{
							"https://dach.example.com": {"DE", "AT", "CH"},
						},
					}
				},
			),
		},
		{
			description: "max config bucket backend",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagBucket] = "true"
					flagValues[flagBucketURL] = "https://bucket.example.com"
					flagValues[flagBucketRegion] = "EU"
					flagValues[flagBucketCredentialsAccessKeyID] = "access-key-id"
					flagValues[flagBucketPassword] = "@" + testPwFile
				},
			),
			isValid: true,
			expected: fixtureInputModel(
				func(model *inputModel) {
					model.Bucket = &bucketInputModel{
						URL:         "https://bucket.example.com",
						Region:      "EU",
						AccessKeyID: "access-key-id",
						Password:    testPw,
					}
				},
			),
		},
		{
			description: "bucket password explicit stdin",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagBucket] = "true"
					flagValues[flagBucketURL] = "https://bucket.example.com"
					flagValues[flagBucketRegion] = "EU"
					flagValues[flagBucketCredentialsAccessKeyID] = "access-key-id"
					flagValues[flagBucketPassword] = "-"
				},
			),
			isValid: true,
			stdin:   "stdin-pw\n",
			expected: fixtureInputModel(
				func(model *inputModel) {
					model.Bucket = &bucketInputModel{
						URL:         "https://bucket.example.com",
						Region:      "EU",
						AccessKeyID: "access-key-id",
						Password:    "stdin-pw",
					}
				},
			),
		},
		{
			// Deprecated compatibility behavior; remove this case when automatic prompting is removed in 2027-04 (STACKITCLI-549).
			description: "bucket password implicit stdin",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagBucket] = "true"
					flagValues[flagBucketURL] = "https://bucket.example.com"
					flagValues[flagBucketRegion] = "EU"
					flagValues[flagBucketCredentialsAccessKeyID] = "access-key-id"
				},
			),
			isValid: true,
			stdin:   "stdin-pw\n",
			expected: fixtureInputModel(
				func(model *inputModel) {
					model.Bucket = &bucketInputModel{
						URL:         "https://bucket.example.com",
						Region:      "EU",
						AccessKeyID: "access-key-id",
						Password:    "stdin-pw",
					}
				},
			),
		},
		{
			description: "bucket password literal rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagBucket] = "true"
					flagValues[flagBucketURL] = "https://bucket.example.com"
					flagValues[flagBucketRegion] = "EU"
					flagValues[flagBucketCredentialsAccessKeyID] = "access-key-id"
					flagValues[flagBucketPassword] = "top-secret"
				},
			),
			isValid: false,
		},
		{
			description: "bucket region only",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagBucket] = "true"
				flagValues[flagBucketRegion] = "EU"
			}),
			isValid: true,
			expected: fixtureInputModel(func(model *inputModel) {
				model.Bucket = &bucketInputModel{Region: "EU"}
			}),
		},
		{
			description: "bucket URL only",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagBucket] = "true"
				flagValues[flagBucketURL] = "https://bucket.example.com"
			}),
			isValid: true,
			expected: fixtureInputModel(func(model *inputModel) {
				model.Bucket = &bucketInputModel{URL: "https://bucket.example.com"}
			}),
		},
		{
			description: "Loki push URL only",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagLoki] = "true"
				flagValues[flagLokiPushURL] = "https://loki.example.com"
			}),
			isValid: true,
			expected: fixtureInputModel(func(model *inputModel) {
				model.Loki = &lokiInputModel{PushURL: "https://loki.example.com"}
			}),
		},
		{
			description: "http backend with bucket url rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagHTTP] = "true"
				flagValues[flagHTTPOriginURL] = "https://origin.example.com"
				flagValues[flagBucketURL] = "https://bucket.example.com"
			}),
			isValid: false,
		},
		{
			description: "remove flags",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagRemoveCacheKeyHeaders] = "true"
				flagValues[flagRemoveCacheQueryStringVaryParameters] = "true"
				flagValues[flagRemoveDefaultCacheDuration] = "true"
				flagValues[flagLabelsToRemove] = "k1,k2"
				flagValues[flagRemoveLogSink] = "true"
				flagValues[flagRemoveMonthlyLimitBytes] = "true"
				flagValues[flagRemoveRedirects] = "true"
			}),
			isValid: true,
			expected: fixtureInputModel(func(model *inputModel) {
				model.CacheConfig = &cdn.CacheConfigPatch{
					CacheKeyHeaders:           []string{},
					QueryStringVaryParameters: []string{},
				}
				model.RemoveDefaultCacheDuration = true
				model.Labels = &map[string]*string{"k1": nil, "k2": nil}
				model.RemoveLogSink = true
				model.RemoveMonthlyLimitBytes = true
				model.Redirects = &cdn.RedirectConfig{Rules: []cdn.RedirectRule{}}
			}),
		},
		{
			description: "duplicate keys in remove labels",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagLabelsToRemove] = "k1,k1"
			}),
			isValid: true,
			expected: fixtureInputModel(func(model *inputModel) {
				model.Labels = &map[string]*string{"k1": nil}
			}),
		},
		{
			description: "remove flags explicitly false are no-ops",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagRemoveCacheKeyHeaders] = "false"
				flagValues[flagRemoveCacheQueryStringVaryParameters] = "false"
				flagValues[flagRemoveDefaultCacheDuration] = "false"
				flagValues[flagRemoveLogSink] = "false"
				flagValues[flagRemoveMonthlyLimitBytes] = "false"
				flagValues[flagRemoveRedirects] = "false"
			}),
			isValid:  true,
			expected: fixtureInputModel(),
		},
		{
			description: "label both set and removed",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagLabels] = "env=prod"
				flagValues[flagLabelsToRemove] = "env"
			}),
			isValid: false,
		},
		{
			description: "bucket backend with http origin url rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagBucket] = "true"
				flagValues[flagBucketURL] = "https://bucket.example.com"
				flagValues[flagHTTPOriginURL] = "https://origin.example.com"
			}),
			isValid: false,
		},
		{
			description: "mutually exclusive cache key headers and remove",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagCacheKeyHeaders] = "X-Test"
				flagValues[flagRemoveCacheKeyHeaders] = "true"
			}),
			isValid: false,
		},
		{
			description: "http child flag without http rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagHTTPOriginURL] = "https://origin.example.com"
			}),
			isValid: false,
		},
		{
			description: "mutually exclusive redirects and remove",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagRedirects] = `{"rules":[]}`
				flagValues[flagRemoveRedirects] = "true"
			}),
			isValid: false,
		},
		{
			description: "bucket child flag without bucket rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagBucketRegion] = "EU"
			}),
			isValid: false,
		},
		{
			description: "invalid redirects json",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagRedirects] = `{invalid`
			}),
			isValid: false,
		},
		{
			description: "http and bucket child flags without selectors rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagHTTPOriginURL] = "https://origin.example.com"
				flagValues[flagBucketURL] = "https://bucket.example.com"
			}),
			isValid: false,
		},
		{
			description: "http set to false with http child flag rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagHTTP] = "false"
				flagValues[flagHTTPOriginURL] = "https://origin.example.com"
			}),
			isValid: false,
		},
		{
			description: "loki child flag without loki rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagLokiPushURL] = "https://loki.example.com"
			}),
			isValid: false,
		},
		{
			description: "loki password without username rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagLoki] = "true"
				flagValues[flagLokiPassword] = "@" + testPwFile
			}),
			isValid: false,
		},
		{
			description: "bucket password without access key id rejected",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagBucket] = "true"
				flagValues[flagBucketPassword] = "@" + testPwFile
			}),
			isValid: false,
		},
		{
			description: "invalid waf json",
			argValues:   []string{testDistributionID},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagWAF] = `{invalid`
			}),
			isValid: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, func(params *types.CmdParams) *cobra.Command {
				params.Fs = fstest.MapFS{
					testPwFile: {Data: []byte(testPw)},
				}
				params.Printer.StdIn = strings.NewReader(tt.stdin)

				return NewCmd(params)
			}, parseInput, tt.expected, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestBuildRequest(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		expected    cdn.ApiPatchDistributionRequest
	}{
		{
			description: "base",
			model:       fixtureInputModel(),
			expected:    fixtureRequest(),
		},
		{
			description: "bucket region only",
			model: fixtureInputModel(func(model *inputModel) {
				model.Bucket = &bucketInputModel{Region: "EU"}
			}),
			expected: fixtureRequest(func(payload *cdn.PatchDistributionPayload) {
				payload.Config.Backend = &cdn.ConfigPatchBackend{
					BucketBackendPatch: &cdn.BucketBackendPatch{Type: "bucket", Region: new("EU")},
				}
			}),
		},
		{
			description: "bucket URL only",
			model: fixtureInputModel(func(model *inputModel) {
				model.Bucket = &bucketInputModel{URL: "https://bucket.example.com"}
			}),
			expected: fixtureRequest(func(payload *cdn.PatchDistributionPayload) {
				payload.Config.Backend = &cdn.ConfigPatchBackend{
					BucketBackendPatch: &cdn.BucketBackendPatch{Type: "bucket", BucketUrl: new("https://bucket.example.com")},
				}
			}),
		},
		{
			description: "Loki push URL only",
			model: fixtureInputModel(func(model *inputModel) {
				model.Loki = &lokiInputModel{PushURL: "https://loki.example.com"}
			}),
			expected: fixtureRequest(func(payload *cdn.PatchDistributionPayload) {
				logSink := cdn.LokiLogSinkPatchAsConfigPatchLogSink(&cdn.LokiLogSinkPatch{PushUrl: new("https://loki.example.com")})
				payload.Config.LogSink = *cdn.NewNullableConfigPatchLogSink(&logSink)
			}),
		},
		{
			description: "max without backend",
			model: fixtureInputModel(
				func(model *inputModel) {
					model.Regions = []cdn.Region{cdn.REGION_EU, cdn.REGION_US}
					model.BlockedCountries = []string{"DE", "AT", "CH"}
					model.BlockedIPs = []string{"127.0.0.1", "10.0.0.8"}
					model.CacheConfig = &cdn.CacheConfigPatch{
						CacheKeyHeaders:           []string{"Accept-Encoding"},
						QueryStringVaryEnabled:    new(true),
						QueryStringVaryParameters: []string{"page"},
					}
					model.DefaultCacheDuration = testCacheDuration
					model.ForwardHostHeader = new(true)
					model.Labels = &map[string]*string{"env": new("prod"), "old": nil}
					model.MonthlyLimitBytes = utils.Ptr(testMonthlyLimitBytes)
					model.Loki = &lokiInputModel{
						Password: "loki-pass",
						Username: "loki-user",
						PushURL:  "https://loki.example.com",
					}
					model.Optimizer = utils.Ptr(true)
					model.Redirects = &cdn.RedirectConfig{
						Rules: []cdn.RedirectRule{
							{
								Matchers:   []cdn.Matcher{{Values: []string{"/old/*"}}},
								StatusCode: cdn.REDIRECTRULESTATUSCODE__301,
								TargetUrl:  "https://example.com/new",
							},
						},
					}
					model.StripResponseCookies = new(true)
					model.TLS = &cdn.TlsConfigPatch{EnableTls10: new(true), EnableTls11: new(false)}
					model.WAF = &cdn.WafConfigPatch{Mode: new(cdn.WAFMODE_LOG_ONLY)}
				},
			),
			expected: fixtureRequest(
				func(payload *cdn.PatchDistributionPayload) {
					payload.Config.Regions = []cdn.Region{cdn.REGION_EU, cdn.REGION_US}
					payload.Config.BlockedCountries = []string{"DE", "AT", "CH"}
					payload.Config.BlockedIps = []string{"127.0.0.1", "10.0.0.8"}
					payload.Config.CacheConfig = &cdn.CacheConfigPatch{
						CacheKeyHeaders:           []string{"Accept-Encoding"},
						QueryStringVaryEnabled:    new(true),
						QueryStringVaryParameters: []string{"page"},
					}
					payload.Config.DefaultCacheDuration = *cdn.NewNullableString(utils.Ptr(testCacheDuration))
					payload.Config.ForwardHostHeader = new(true)
					payload.Config.Labels = &map[string]*string{"env": new("prod"), "old": nil}
					monthlyLimitBytes := testMonthlyLimitBytes
					payload.Config.MonthlyLimitBytes = *cdn.NewNullableInt64(&monthlyLimitBytes)
					logSink := cdn.LokiLogSinkPatchAsConfigPatchLogSink(
						&cdn.LokiLogSinkPatch{
							Credentials: cdn.NewLokiLogSinkCredentials("loki-pass", "loki-user"),
							PushUrl:     utils.Ptr("https://loki.example.com"),
						},
					)
					payload.Config.LogSink = *cdn.NewNullableConfigPatchLogSink(&logSink)
					payload.Config.Optimizer = &cdn.OptimizerPatch{
						Enabled: utils.Ptr(true),
					}
					payload.Config.Redirects = &cdn.RedirectConfig{
						Rules: []cdn.RedirectRule{
							{
								Matchers:   []cdn.Matcher{{Values: []string{"/old/*"}}},
								StatusCode: cdn.REDIRECTRULESTATUSCODE__301,
								TargetUrl:  "https://example.com/new",
							},
						},
					}
					payload.Config.StripResponseCookies = new(true)
					payload.Config.Tls = &cdn.TlsConfigPatch{EnableTls10: new(true), EnableTls11: new(false)}
					payload.Config.Waf = &cdn.WafConfigPatch{Mode: new(cdn.WAFMODE_LOG_ONLY)}
				},
			),
		},
		{
			description: "max http backend",
			model: fixtureInputModel(
				func(model *inputModel) {
					model.HTTP = &httpInputModel{
						Geofencing:           &map[string][]string{"https://dach.example.com": {"DE", "AT", "CH"}},
						OriginRequestHeaders: &map[string]string{"X-Example-Header": "example-value", "X-Another-Header": "another-value"},
						OriginURL:            "https://http-backend.example.com",
					}
				}),
			expected: fixtureRequest(
				func(payload *cdn.PatchDistributionPayload) {
					payload.Config.Backend = &cdn.ConfigPatchBackend{
						HttpBackendPatch: &cdn.HttpBackendPatch{
							Geofencing: &map[string][]string{"https://dach.example.com": {"DE", "AT", "CH"}},
							OriginRequestHeaders: &map[string]string{
								"X-Example-Header": "example-value",
								"X-Another-Header": "another-value",
							},
							OriginUrl: utils.Ptr("https://http-backend.example.com"),
							Type:      "http",
						},
					}
				}),
		},
		{
			description: "max bucket backend",
			model: fixtureInputModel(
				func(model *inputModel) {
					model.Bucket = &bucketInputModel{
						URL:         "https://bucket.example.com",
						AccessKeyID: "bucket-access-key-id",
						Password:    "bucket-pass",
						Region:      "EU",
					}
				}),
			expected: fixtureRequest(
				func(payload *cdn.PatchDistributionPayload) {
					payload.Config.Backend = &cdn.ConfigPatchBackend{
						BucketBackendPatch: &cdn.BucketBackendPatch{
							BucketUrl:   utils.Ptr("https://bucket.example.com"),
							Credentials: cdn.NewBucketCredentials("bucket-access-key-id", "bucket-pass"),
							Region:      utils.Ptr("EU"),
							Type:        "bucket",
						},
					}
				}),
		},
		{
			description: "remove nullable and list fields",
			model: fixtureInputModel(func(model *inputModel) {
				model.CacheConfig = &cdn.CacheConfigPatch{
					CacheKeyHeaders:           []string{},
					QueryStringVaryParameters: []string{},
				}
				model.RemoveDefaultCacheDuration = true
				model.RemoveLogSink = true
				model.RemoveMonthlyLimitBytes = true
				model.Redirects = &cdn.RedirectConfig{Rules: []cdn.RedirectRule{}}
			}),
			expected: fixtureRequest(func(payload *cdn.PatchDistributionPayload) {
				payload.Config.CacheConfig = &cdn.CacheConfigPatch{
					CacheKeyHeaders:           []string{},
					QueryStringVaryParameters: []string{},
				}
				payload.Config.SetDefaultCacheDurationNil()
				payload.Config.SetLogSinkNil()
				payload.Config.SetMonthlyLimitBytesNil()
				payload.Config.Redirects = &cdn.RedirectConfig{Rules: []cdn.RedirectRule{}}
			}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			request := buildRequest(testCtx, testClient, tt.model)

			diff := cmp.Diff(request, tt.expected,
				cmp.AllowUnexported(
					cdn.ApiPatchDistributionRequest{},
					cdn.NullableString{},
					cdn.NullableInt64{},
					cdn.NullableConfigPatchLogSink{},
					cdn.DefaultAPIService{},
				),
				cmpopts.EquateComparable(testCtx),
			)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		response     *cdn.PatchDistributionResponse
		expected     string
		wantErr      bool
	}{
		{
			description:  "nil response",
			outputFormat: "table",
			response:     nil,
			wantErr:      true,
		},
		{
			description:  "table output",
			outputFormat: "table",
			response: &cdn.PatchDistributionResponse{
				Distribution: cdn.Distribution{
					Id: "dist-1234",
				},
			},
			expected: fmt.Sprintf("Updated CDN distribution for %q. ID: dist-1234\n", testProjectId),
		},
	}

	params := testparams.NewTestParams()

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if err := outputResult(params.Printer, tt.outputFormat, testProjectId, tt.response); (err != nil) != tt.wantErr {
				t.Fatalf("outputResult: %v", err)
			}

			if params.Out.String() != tt.expected {
				t.Errorf("want:\n%s\ngot:\n%s", tt.expected, params.Out.String())
			}
		})
	}
}
