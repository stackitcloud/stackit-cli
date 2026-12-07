package create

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
	sdkUtils "github.com/stackitcloud/stackit-sdk-go/core/utils"
	cdn "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"
	"k8s.io/utils/ptr"

	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

type testCtxKey struct{}

var testCtx = context.WithValue(context.Background(), testCtxKey{}, "foo")
var testClient = &cdn.APIClient{DefaultAPI: &cdn.DefaultAPIService{}}
var testProjectId = uuid.NewString()

const (
	testRegions = cdn.REGION_EU
	testPwFile  = "pw.txt"
	testPw      = "file-pw"
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		flagRegion.Name():         string(testRegions),
	}
	flagsHTTPBackend()(flagValues)

	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func flagsHTTPBackend() func(flagValues map[string]string) {
	return func(flagValues map[string]string) {
		delete(flagValues, flagBucket)
		delete(flagValues, flagBucketURL)
		delete(flagValues, flagBucketCredentialsAccessKeyID)
		delete(flagValues, flagBucketRegion)
		delete(flagValues, flagBucketPassword)
		flagValues[flagHTTP] = "true"
		flagValues[flagHTTPOriginURL] = "https://http-backend.example.com"
	}
}

func flagsBucketBackend() func(flagValues map[string]string) {
	return func(flagValues map[string]string) {
		delete(flagValues, flagHTTP)
		delete(flagValues, flagHTTPOriginURL)
		delete(flagValues, flagHTTPOriginRequestHeaders)
		delete(flagValues, flagHTTPGeofencing)
		flagValues[flagBucket] = "true"
		flagValues[flagBucketURL] = "https://bucket-backend.example.com"
		flagValues[flagBucketCredentialsAccessKeyID] = "access-key-id"
		flagValues[flagBucketRegion] = "eu"
		flagValues[flagBucketPassword] = "@" + testPwFile
	}
}

func flagsLoki() func(flagValues map[string]string) {
	return func(flagValues map[string]string) {
		flagValues[flagLoki] = "true"
		flagValues[flagLokiPushURL] = "https://loki.example.com"
		flagValues[flagLokiUsername] = "loki-user"
		flagValues[flagLokiPassword] = "@" + testPwFile
	}
}

func flagRegions(regions ...cdn.Region) func(flagValues map[string]string) {
	return func(flagValues map[string]string) {
		if len(regions) == 0 {
			delete(flagValues, flagRegion.Name())
			return
		}

		stringRegions := sdkUtils.EnumSliceToStringSlice(regions)
		flagValues[flagRegion.Name()] = strings.Join(stringRegions, ",")
	}
}

func fixtureModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			ProjectId: testProjectId,
			Verbosity: globalflags.VerbosityDefault,
		},
		Regions: []cdn.Region{testRegions},
	}
	modelHTTPBackend()(model)

	for _, mod := range mods {
		mod(model)
	}

	return model
}

func modelRegions(regions ...cdn.Region) func(model *inputModel) {
	return func(model *inputModel) {
		model.Regions = regions
	}
}

func modelHTTPBackend() func(model *inputModel) {
	return func(model *inputModel) {
		model.Bucket = nil
		model.HTTP = &httpInputModel{
			OriginURL: "https://http-backend.example.com",
		}
	}
}

func modelBucketBackend() func(model *inputModel) {
	return func(model *inputModel) {
		model.HTTP = nil
		model.Bucket = &bucketInputModel{
			URL:         "https://bucket-backend.example.com",
			AccessKeyID: "access-key-id",
			Region:      "eu",
			Password:    testPw,
		}
	}
}

func modelLoki() func(model *inputModel) {
	return func(model *inputModel) {
		model.Loki = &lokiInputModel{
			PushURL:  "https://loki.example.com",
			Username: "loki-user",
			Password: testPw,
		}
	}
}

func fixturePayload(mods ...func(payload *cdn.CreateDistributionPayload)) cdn.CreateDistributionPayload {
	payload := *cdn.NewCreateDistributionPayload(
		cdn.CreateDistributionPayloadBackend{
			HttpBackendCreate: &cdn.HttpBackendCreate{
				Type:      "http",
				OriginUrl: "https://http-backend.example.com",
			},
		},
		[]cdn.Region{testRegions},
	)
	for _, mod := range mods {
		mod(&payload)
	}

	return payload
}

func payloadRegions(regions ...cdn.Region) func(payload *cdn.CreateDistributionPayload) {
	return func(payload *cdn.CreateDistributionPayload) {
		payload.Regions = regions
	}
}

func payloadBucketBackend() func(payload *cdn.CreateDistributionPayload) {
	return func(payload *cdn.CreateDistributionPayload) {
		payload.Backend = cdn.CreateDistributionPayloadBackend{
			BucketBackendCreate: &cdn.BucketBackendCreate{
				Type:      "bucket",
				BucketUrl: "https://bucket-backend.example.com",
				Region:    "eu",
				Credentials: *cdn.NewBucketCredentials(
					"access-key-id",
					testPw,
				),
			},
		}
	}
}

func payloadLoki() func(payload *cdn.CreateDistributionPayload) {
	return func(payload *cdn.CreateDistributionPayload) {
		payload.LogSink = &cdn.CreateDistributionPayloadLogSink{
			LokiLogSinkCreate: &cdn.LokiLogSinkCreate{
				Type:        "loki",
				PushUrl:     "https://loki.example.com",
				Credentials: *cdn.NewLokiLogSinkCredentials(testPw, "loki-user"),
			},
		}
	}
}

func fixtureRequest(mods ...func(payload *cdn.CreateDistributionPayload)) cdn.ApiCreateDistributionRequest {
	req := testClient.DefaultAPI.CreateDistribution(testCtx, testProjectId)
	req = req.CreateDistributionPayload(fixturePayload(mods...))
	return req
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
			flagValues:  fixtureFlagValues(),
			isValid:     true,
			expected:    fixtureModel(),
		},
		{
			description: "project id missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, globalflags.ProjectIdFlag)
			}),
			isValid: false,
		},
		{
			description: "project id invalid 1",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[globalflags.ProjectIdFlag] = ""
			}),
			isValid: false,
		},
		{
			description: "project id invalid 2",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[globalflags.ProjectIdFlag] = "invalid-uuid"
			}),
			isValid: false,
		},
		{
			description: "regions missing",
			flagValues:  fixtureFlagValues(flagRegions()),
			isValid:     false,
		},
		{
			description: "multiple regions",
			flagValues:  fixtureFlagValues(flagRegions(cdn.REGION_EU, cdn.REGION_AF)),
			isValid:     true,
			expected:    fixtureModel(modelRegions(cdn.REGION_EU, cdn.REGION_AF)),
		},
		{
			description: "bucket backend",
			flagValues:  fixtureFlagValues(flagsBucketBackend()),
			isValid:     true,
			expected:    fixtureModel(modelBucketBackend()),
		},
		{
			description: "bucket backend missing url",
			flagValues: fixtureFlagValues(
				flagsBucketBackend(),
				func(flagValues map[string]string) {
					delete(flagValues, flagBucketURL)
				},
			),
			isValid: false,
		},
		{
			description: "bucket backend missing access key id",
			flagValues: fixtureFlagValues(
				flagsBucketBackend(),
				func(flagValues map[string]string) {
					delete(flagValues, flagBucketCredentialsAccessKeyID)
				},
			),
			isValid: false,
		},
		{
			description: "bucket backend missing region",
			flagValues: fixtureFlagValues(
				flagsBucketBackend(),
				func(flagValues map[string]string) {
					delete(flagValues, flagBucketRegion)
				},
			),
			isValid: false,
		},
		{
			description: "bucket backend password explicit stdin",
			flagValues: fixtureFlagValues(
				flagsBucketBackend(),
				func(flagValues map[string]string) {
					flagValues[flagBucketPassword] = "-"
				},
			),
			isValid: true,
			stdin:   "stdin-pw\n",
			expected: fixtureModel(
				modelBucketBackend(),
				func(model *inputModel) {
					model.Bucket.Password = "stdin-pw"
				},
			),
		},
		{
			// Deprecated compatibility behavior; remove this case when automatic prompting is removed in 2027-04 (STACKITCLI-549).
			description: "bucket backend password implicit stdin",
			flagValues: fixtureFlagValues(
				flagsBucketBackend(),
				func(flagValues map[string]string) {
					delete(flagValues, flagBucketPassword)
				},
			),
			isValid: true,
			stdin:   "stdin-pw\n",
			expected: fixtureModel(
				modelBucketBackend(),
				func(model *inputModel) {
					model.Bucket.Password = "stdin-pw"
				},
			),
		},
		{
			description: "bucket backend password literal rejected",
			flagValues: fixtureFlagValues(
				flagsBucketBackend(),
				func(flagValues map[string]string) {
					flagValues[flagBucketPassword] = "top-secret"
				},
			),
			isValid: false,
		},
		{
			description: "http backend missing url",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					delete(flagValues, flagHTTPOriginURL)
				},
			),
			isValid: false,
		},
		{
			description: "http backend with geofencing",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagHTTPGeofencing] = "https://dach.example.com DE,AT,CH"
				},
			),
			isValid: true,
			expected: fixtureModel(
				func(model *inputModel) {
					model.HTTP.Geofencing = &map[string][]string{
						"https://dach.example.com": {"DE", "AT", "CH"},
					}
				},
			),
		},
		{
			description: "http backend with origin request headers",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagHTTPOriginRequestHeaders] = "X-Custom-Header:Value1,X-Another-Header:Value2"
				},
			),
			isValid: true,
			expected: fixtureModel(
				func(model *inputModel) {
					model.HTTP.OriginRequestHeaders = &map[string]string{
						"X-Custom-Header":  "Value1",
						"X-Another-Header": "Value2",
					}
				},
			),
		},
		{
			description: "with blocked countries",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagBlockedCountries] = "DE,AT"
				}),
			isValid: true,
			expected: fixtureModel(
				func(model *inputModel) {
					model.BlockedCountries = []string{"DE", "AT"}
				},
			),
		},
		{
			description: "with blocked IPs",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagBlockedIPs] = "127.0.0.1,10.0.0.8"
				}),
			isValid: true,
			expected: fixtureModel(
				func(model *inputModel) {
					model.BlockedIPs = []string{"127.0.0.1", "10.0.0.8"}
				}),
		},
		{
			description: "with default cache duration",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagDefaultCacheDuration] = "PT1H30M"
				}),
			isValid: true,
			expected: fixtureModel(
				func(model *inputModel) {
					model.DefaultCacheDuration = "PT1H30M"
				}),
		},
		{
			description: "with optimizer",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagOptimizer] = "true"
				}),
			isValid: true,
			expected: fixtureModel(
				func(model *inputModel) {
					model.Optimizer = true
				}),
		},
		{
			description: "with loki",
			flagValues: fixtureFlagValues(
				flagsLoki(),
			),
			isValid: true,
			expected: fixtureModel(
				modelLoki(),
			),
		},
		{
			description: "loki with missing username",
			flagValues: fixtureFlagValues(
				flagsLoki(),
				func(flagValues map[string]string) {
					delete(flagValues, flagLokiUsername)
				},
			),
			isValid: false,
		},
		{
			description: "loki with missing push url",
			flagValues: fixtureFlagValues(
				flagsLoki(),
				func(flagValues map[string]string) {
					delete(flagValues, flagLokiPushURL)
				},
			),
			isValid: false,
		},
		{
			description: "loki password explicit stdin",
			flagValues: fixtureFlagValues(
				flagsLoki(),
				func(flagValues map[string]string) {
					flagValues[flagLokiPassword] = "-"
				},
			),
			isValid: true,
			stdin:   "stdin-pw\n",
			expected: fixtureModel(
				modelLoki(),
				func(model *inputModel) {
					model.Loki.Password = "stdin-pw"
				},
			),
		},
		{
			// Deprecated compatibility behavior; remove this case when automatic prompting is removed in 2027-04 (STACKITCLI-549).
			description: "loki password implicit stdin",
			flagValues: fixtureFlagValues(
				flagsLoki(),
				func(flagValues map[string]string) {
					delete(flagValues, flagLokiPassword)
				},
			),
			isValid: true,
			stdin:   "stdin-pw\n",
			expected: fixtureModel(
				modelLoki(),
				func(model *inputModel) {
					model.Loki.Password = "stdin-pw"
				},
			),
		},
		{description: "loki password literal rejected",
			flagValues: fixtureFlagValues(
				flagsLoki(),
				func(flagValues map[string]string) {
					flagValues[flagLokiPassword] = "top-secret"
				},
			),
			isValid: false,
		},
		{
			description: "with monthly limit bytes",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagMonthlyLimitBytes] = "1073741824" // 1 GiB
				}),
			isValid: true,
			expected: fixtureModel(
				func(model *inputModel) {
					model.MonthlyLimitBytes = new(int64(1073741824))
				}),
		},
		{
			description: "both backends rejected",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagBucket] = "true"
			}),
			isValid: false,
		},
		{
			description: "http backend with bucket url rejected",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagBucketURL] = "https://bucket-backend.example.com"
			}),
			isValid: false,
		},
		{
			description: "http backend with bucket password rejected",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagBucketPassword] = "@" + testPwFile
			}),
			isValid: false,
		},
		{
			description: "bucket backend with http origin url rejected",
			flagValues: fixtureFlagValues(
				flagsBucketBackend(),
				func(flagValues map[string]string) {
					flagValues[flagHTTPOriginURL] = "https://http-backend.example.com"
				},
			),
			isValid: false,
		},
		{
			description: "bucket backend with http geofencing rejected",
			flagValues: fixtureFlagValues(
				flagsBucketBackend(),
				func(flagValues map[string]string) {
					flagValues[flagHTTPGeofencing] = "https://dach.example.com DE"
				},
			),
			isValid: false,
		},
		{
			description: "http set to false rejected",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagHTTP] = "false"
				delete(flagValues, flagHTTPOriginURL)
			}),
			isValid: false,
		},
		{
			description: "bucket set to false rejected",
			flagValues: fixtureFlagValues(
				flagsBucketBackend(),
				func(flagValues map[string]string) {
					flagValues[flagBucket] = "false"
					delete(flagValues, flagBucketURL)
					delete(flagValues, flagBucketCredentialsAccessKeyID)
					delete(flagValues, flagBucketRegion)
					delete(flagValues, flagBucketPassword)
				},
			),
			isValid: false,
		},
		{
			description: "loki child flag without loki rejected",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagLokiPushURL] = "https://loki.example.com"
			}),
			isValid: false,
		},
		{
			description: "loki set to false with loki child flag rejected",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagLoki] = "false"
				flagValues[flagLokiUsername] = "loki-user"
			}),
			isValid: false,
		},
		{
			description: "with cache, headers, labels, redirects, tls, and waf",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagCacheKeyHeaders] = "Accept-Encoding,X-Custom"
					flagValues[flagCacheQueryStringVary] = "true"
					flagValues[flagCacheQueryStringVaryParameters] = "page,sort"
					flagValues[flagForwardHostHeader] = "true"
					flagValues[flagLabels] = "env=prod,team=cdn"
					flagValues[flagRedirects] = `{"rules":[{"matchers":[{"values":["/old/*"]}],"statusCode":301,"targetUrl":"https://example.com/new"}]}`
					flagValues[flagStripResponseCookies] = "true"
					flagValues[flagTLSEnable10] = "true"
					flagValues[flagTLSEnable11] = "false"
					flagValues[flagWAF] = `{"mode":"ENABLED","type":"FREE","enabledRuleIds":["rule-1"]}`
				}),
			isValid: true,
			expected: fixtureModel(
				func(model *inputModel) {
					model.CacheConfig = &cdn.CacheConfigCreate{
						CacheKeyHeaders:           []string{"Accept-Encoding", "X-Custom"},
						QueryStringVaryEnabled:    new(true),
						QueryStringVaryParameters: []string{"page", "sort"},
					}
					model.ForwardHostHeader = new(true)
					model.Labels = &map[string]string{"env": "prod", "team": "cdn"}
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
					model.TLS = &cdn.TlsConfig{EnableTls10: true, EnableTls11: false}
					model.WAF = &cdn.WafConfig{
						Mode:                 cdn.WAFMODE_ENABLED,
						Type:                 cdn.WAFTYPE_FREE,
						EnabledRuleIds:       []string{"rule-1"},
						AdditionalProperties: map[string]any{},
					}
				}),
		},
		{
			description: "invalid redirects json",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagRedirects] = `{invalid`
				}),
			isValid: false,
		},
		{
			description: "invalid waf json",
			flagValues: fixtureFlagValues(
				func(flagValues map[string]string) {
					flagValues[flagWAF] = `{"mode":"ENABLED"}`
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
		expected    cdn.ApiCreateDistributionRequest
	}{
		{
			description: "base",
			model:       fixtureModel(),
			expected:    fixtureRequest(),
		},
		{
			description: "multiple regions",
			model:       fixtureModel(modelRegions(cdn.REGION_AF, cdn.REGION_EU)),
			expected:    fixtureRequest(payloadRegions(cdn.REGION_AF, cdn.REGION_EU)),
		},
		{
			description: "bucket backend",
			model:       fixtureModel(modelBucketBackend()),
			expected:    fixtureRequest(payloadBucketBackend()),
		},
		{
			description: "http backend with geofencing and origin request headers",
			model: fixtureModel(
				func(model *inputModel) {
					model.HTTP.Geofencing = &map[string][]string{
						"https://dach.example.com": {"DE", "AT", "CH"},
					}
					model.HTTP.OriginRequestHeaders = &map[string]string{
						"X-Custom-Header":  "Value1",
						"X-Another-Header": "Value2",
					}
				},
			),
			expected: fixtureRequest(
				func(payload *cdn.CreateDistributionPayload) {
					payload.Backend.HttpBackendCreate.Geofencing = &map[string][]string{
						"https://dach.example.com": {"DE", "AT", "CH"},
					}
					payload.Backend.HttpBackendCreate.OriginRequestHeaders = &map[string]string{
						"X-Custom-Header":  "Value1",
						"X-Another-Header": "Value2",
					}
				},
			),
		},
		{
			description: "with full options",
			model: fixtureModel(
				func(model *inputModel) {
					model.MonthlyLimitBytes = ptr.To[int64](5368709120) // 5 GiB
					model.Optimizer = true
					model.BlockedCountries = []string{"DE", "AT"}
					model.BlockedIPs = []string{"127.0.0.1"}
					model.DefaultCacheDuration = "PT2H"
					model.CacheConfig = &cdn.CacheConfigCreate{
						CacheKeyHeaders:           []string{"Accept-Encoding"},
						QueryStringVaryEnabled:    new(true),
						QueryStringVaryParameters: []string{"page"},
					}
					model.ForwardHostHeader = new(true)
					model.Labels = &map[string]string{"env": "prod"}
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
					model.TLS = &cdn.TlsConfig{EnableTls10: true, EnableTls11: false}
					model.WAF = &cdn.WafConfig{
						Mode:           cdn.WAFMODE_ENABLED,
						Type:           cdn.WAFTYPE_FREE,
						EnabledRuleIds: []string{"rule-1"},
					}
				},
			),
			expected: fixtureRequest(
				func(payload *cdn.CreateDistributionPayload) {
					payload.MonthlyLimitBytes = utils.Ptr[int64](5368709120)
					payload.Optimizer = &cdn.Optimizer{
						Enabled: true,
					}
					payload.BlockedCountries = []string{"DE", "AT"}
					payload.BlockedIps = []string{"127.0.0.1"}
					payload.DefaultCacheDuration = utils.Ptr("PT2H")
					payload.CacheConfig = &cdn.CacheConfigCreate{
						CacheKeyHeaders:           []string{"Accept-Encoding"},
						QueryStringVaryEnabled:    new(true),
						QueryStringVaryParameters: []string{"page"},
					}
					payload.ForwardHostHeader = new(true)
					payload.Labels = &map[string]string{"env": "prod"}
					payload.Redirects = &cdn.RedirectConfig{
						Rules: []cdn.RedirectRule{
							{
								Matchers:   []cdn.Matcher{{Values: []string{"/old/*"}}},
								StatusCode: cdn.REDIRECTRULESTATUSCODE__301,
								TargetUrl:  "https://example.com/new",
							},
						},
					}
					payload.StripResponseCookies = new(true)
					payload.Tls = &cdn.TlsConfig{EnableTls10: true, EnableTls11: false}
					payload.Waf = &cdn.WafConfig{
						Mode:           cdn.WAFMODE_ENABLED,
						Type:           cdn.WAFTYPE_FREE,
						EnabledRuleIds: []string{"rule-1"},
					}
				},
			),
		},
		{
			description: "loki",
			model: fixtureModel(
				modelLoki(),
			),
			expected: fixtureRequest(payloadLoki()),
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			request := buildRequest(testCtx, tt.model, testClient)

			diff := cmp.Diff(request, tt.expected,
				cmp.AllowUnexported(tt.expected, cdn.DefaultAPIService{}),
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
		response     *cdn.CreateDistributionResponse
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
			response: &cdn.CreateDistributionResponse{
				Distribution: cdn.Distribution{
					Id: "dist-1234",
				},
			},
			expected: fmt.Sprintf("Created CDN distribution for %q. ID: dist-1234\n", testProjectId),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()
			if err := outputResult(params.Printer, tt.outputFormat, testProjectId, tt.response); (err != nil) != tt.wantErr {
				t.Fatalf("outputResult: %v", err)
			}

			if params.Out.String() != tt.expected {
				t.Errorf("want:\n%s\ngot:\n%s", tt.expected, params.Out.String())
			}
		})
	}
}
