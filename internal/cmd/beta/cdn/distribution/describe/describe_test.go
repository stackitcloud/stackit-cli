package describe

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
	cdn "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"

	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testutils"
)

type testCtxKey struct{}

var (
	testCtx            = context.WithValue(context.Background(), testCtxKey{}, "test")
	testProjectID      = uuid.NewString()
	testDistributionID = uuid.NewString()
	testClient         = &cdn.APIClient{DefaultAPI: &cdn.DefaultAPIService{}}
	testTime           = time.Time{}
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectID,
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			ProjectId: testProjectID,
			Verbosity: globalflags.VerbosityDefault,
		},
		DistributionID: testDistributionID,
		WithWAF:        false,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureResponse(mods ...func(resp *cdn.GetDistributionResponse)) *cdn.GetDistributionResponse {
	response := &cdn.GetDistributionResponse{
		Distribution: cdn.Distribution{
			Config: cdn.Config{
				Backend: cdn.ConfigBackend{
					BucketBackend: &cdn.BucketBackend{
						BucketUrl: "https://example.com",
						Region:    "eu",
						Type:      "bucket",
					},
				},
				BlockedCountries:     []string{},
				BlockedIps:           []string{},
				DefaultCacheDuration: *cdn.NewNullableString(nil),
				LogSink:              nil,
				MonthlyLimitBytes:    *cdn.NewNullableInt64(nil),
				Optimizer:            nil,
				Regions:              []cdn.Region{cdn.REGION_EU},
				Waf:                  cdn.WafConfig{},
			},
			CreatedAt: testTime,
			Domains:   []cdn.Domain{},
			Errors:    nil,
			Id:        testDistributionID,
			ProjectId: testProjectID,
			Status:    cdn.DISTRIBUTIONSTATUS_ACTIVE,
			UpdatedAt: testTime,
			Waf:       nil,
		},
	}
	for _, mod := range mods {
		mod(response)
	}

	return response
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description string
		args        []string
		flags       map[string]string
		isValid     bool
		expected    *inputModel
	}{
		{
			description: "base",
			args:        []string{testDistributionID},
			flags:       fixtureFlagValues(),
			isValid:     true,
			expected:    fixtureInputModel(),
		},
		{
			description: "no args",
			args:        []string{},
			flags:       fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "invalid distribution id",
			args:        []string{"invalid-uuid"},
			flags:       fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "missing project id",
			args:        []string{testDistributionID},
			flags:       map[string]string{},
			isValid:     false,
		},
		{
			description: "invalid project id",
			args:        []string{testDistributionID},
			flags: map[string]string{
				globalflags.ProjectIdFlag: "invalid-uuid",
			},
			isValid: false,
		},
		{
			description: "with WAF",
			args:        []string{testDistributionID},
			flags: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[flagWithWaf] = "true"
			}),
			isValid: true,
			expected: fixtureInputModel(func(model *inputModel) {
				model.WithWAF = true
			}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expected, tt.args, tt.flags, tt.isValid)
		})
	}
}

func TestBuildRequest(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		expected    cdn.ApiGetDistributionRequest
	}{
		{
			description: "base",
			model:       fixtureInputModel(),
			expected:    testClient.DefaultAPI.GetDistribution(testCtx, testProjectID, testDistributionID).WithWafStatus(false),
		},
		{
			description: "with WAF",
			model: fixtureInputModel(func(model *inputModel) {
				model.WithWAF = true
			}),
			expected: testClient.DefaultAPI.GetDistribution(testCtx, testProjectID, testDistributionID).WithWafStatus(true),
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got := buildRequest(testCtx, tt.model, testClient)

			diff := cmp.Diff(got, tt.expected,
				cmp.AllowUnexported(tt.expected, cdn.DefaultAPIService{}),
				cmpopts.EquateComparable(testCtx),
			)
			if diff != "" {
				t.Fatalf("data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		format       string
		distribution *cdn.GetDistributionResponse
		wantErr      bool
		expected     string
	}{
		{
			description: "empty",
			format:      "table",
			wantErr:     true,
		},
		{
			description:  "no errors",
			format:       "table",
			distribution: fixtureResponse(),
			//nolint:staticcheck //you can't use escape sequences in ``-string-literals
			expected: fmt.Sprintf(`
[106;30;1m                           Distribution                           [0m
 ID                        │ %-37s
───────────────────────────┼──────────────────────────────────────
 STATUS                    │ ACTIVE                               
───────────────────────────┼──────────────────────────────────────
 REGIONS                   │ EU                                   
───────────────────────────┼──────────────────────────────────────
 CREATED AT                │ %-37s
───────────────────────────┼──────────────────────────────────────
 UPDATED AT                │ %-37s
───────────────────────────┼──────────────────────────────────────
 PROJECT ID                │ %-37s
───────────────────────────┼──────────────────────────────────────
 BACKEND TYPE              │ BUCKET                               
───────────────────────────┼──────────────────────────────────────
 BUCKET URL                │ https://example.com                  
───────────────────────────┼──────────────────────────────────────
 BUCKET REGION             │ eu                                   
───────────────────────────┼──────────────────────────────────────
 BLOCKED COUNTRIES         │                                      
───────────────────────────┼──────────────────────────────────────
 BLOCKED IPS               │                                      
───────────────────────────┼──────────────────────────────────────
 QUERY STRING VARY ENABLED │ false                                
───────────────────────────┼──────────────────────────────────────
 DEFAULT CACHE DURATION    │                                      
───────────────────────────┼──────────────────────────────────────
 FORWARD HOST HEADER       │ false                                
───────────────────────────┼──────────────────────────────────────
 LOG SINK PUSH URL         │                                      
───────────────────────────┼──────────────────────────────────────
 MONTHLY LIMIT (BYTES)     │                                      
───────────────────────────┼──────────────────────────────────────
 OPTIMIZER ENABLED         │                                      
───────────────────────────┼──────────────────────────────────────
 STRIP RESPONSE COOKIES    │ false                                
───────────────────────────┼──────────────────────────────────────
 TLS 1.0 ENABLED           │ false                                
───────────────────────────┼──────────────────────────────────────
 TLS 1.1 ENABLED           │ false                                

`,
				testDistributionID,
				testTime,
				testTime,
				testProjectID),
		},
		{
			description: "with errors",
			format:      "table",
			distribution: fixtureResponse(
				func(r *cdn.GetDistributionResponse) {
					r.Distribution.Errors = []cdn.StatusError{
						{
							En: "First error message",
						},
						{
							En: "Second error message",
						},
					}
				},
			),
			//nolint:staticcheck //you can't use escape sequences in ``-string-literals
			expected: fmt.Sprintf(`
[106;30;1m                           Distribution                           [0m
 ID                        │ %-37s
───────────────────────────┼──────────────────────────────────────
 STATUS                    │ ACTIVE                               
───────────────────────────┼──────────────────────────────────────
 REGIONS                   │ EU                                   
───────────────────────────┼──────────────────────────────────────
 CREATED AT                │ %-37s
───────────────────────────┼──────────────────────────────────────
 UPDATED AT                │ %-37s
───────────────────────────┼──────────────────────────────────────
 PROJECT ID                │ %-37s
───────────────────────────┼──────────────────────────────────────
 ERRORS                    │ First error message                  
                           │ Second error message                 
───────────────────────────┼──────────────────────────────────────
 BACKEND TYPE              │ BUCKET                               
───────────────────────────┼──────────────────────────────────────
 BUCKET URL                │ https://example.com                  
───────────────────────────┼──────────────────────────────────────
 BUCKET REGION             │ eu                                   
───────────────────────────┼──────────────────────────────────────
 BLOCKED COUNTRIES         │                                      
───────────────────────────┼──────────────────────────────────────
 BLOCKED IPS               │                                      
───────────────────────────┼──────────────────────────────────────
 QUERY STRING VARY ENABLED │ false                                
───────────────────────────┼──────────────────────────────────────
 DEFAULT CACHE DURATION    │                                      
───────────────────────────┼──────────────────────────────────────
 FORWARD HOST HEADER       │ false                                
───────────────────────────┼──────────────────────────────────────
 LOG SINK PUSH URL         │                                      
───────────────────────────┼──────────────────────────────────────
 MONTHLY LIMIT (BYTES)     │                                      
───────────────────────────┼──────────────────────────────────────
 OPTIMIZER ENABLED         │                                      
───────────────────────────┼──────────────────────────────────────
 STRIP RESPONSE COOKIES    │ false                                
───────────────────────────┼──────────────────────────────────────
 TLS 1.0 ENABLED           │ false                                
───────────────────────────┼──────────────────────────────────────
 TLS 1.1 ENABLED           │ false                                

`, testDistributionID,
				testTime,
				testTime,
				testProjectID),
		},
		{
			description: "full",
			format:      "table",
			distribution: fixtureResponse(
				func(r *cdn.GetDistributionResponse) {
					r.Distribution.Waf = &cdn.DistributionWaf{
						EnabledRules: []cdn.WafStatusRuleBlock{
							{Id: "rule-id-1"},
							{Id: "rule-id-2"},
						},
						DisabledRules: []cdn.WafStatusRuleBlock{
							{Id: "rule-id-3"},
							{Id: "rule-id-4"},
						},
						LogOnlyRules: []cdn.WafStatusRuleBlock{
							{Id: "rule-id-5"},
							{Id: "rule-id-6"},
						},
					}
					r.Distribution.Config.Backend = cdn.ConfigBackend{
						HttpBackend: &cdn.HttpBackend{
							OriginUrl: "https://origin.example.com",
							OriginRequestHeaders: map[string]string{
								"X-Custom-Header": "CustomValue",
							},
							Geofencing: map[string][]string{
								"origin1.example.com": {"US", "CA"},
								"origin2.example.com": {"FR", "DE"},
							},
						},
					}
					r.Distribution.Config.BlockedCountries = []string{"US", "CN"}
					r.Distribution.Config.BlockedIps = []string{"127.0.0.1"}
					r.Distribution.Config.CacheConfig = cdn.CacheConfig{
						CacheKeyHeaders:           []string{"Accept-Encoding"},
						QueryStringVaryEnabled:    true,
						QueryStringVaryParameters: []string{"page", "sort"},
					}
					r.Distribution.Config.DefaultCacheDuration = *cdn.NewNullableString(new("P1DT2H30M"))
					r.Distribution.Config.ForwardHostHeader = true
					r.Distribution.Config.Labels = &map[string]string{"env": "prod", "team": "cdn"}
					r.Distribution.Config.LogSink = &cdn.ConfigLogSink{
						LokiLogSink: &cdn.LokiLogSink{
							PushUrl: "https://logs.example.com",
						},
					}
					monthlyLimit := int64(104857600)
					r.Distribution.Config.MonthlyLimitBytes = *cdn.NewNullableInt64(&monthlyLimit)
					r.Distribution.Config.Optimizer = &cdn.Optimizer{
						Enabled: true,
					}
					r.Distribution.Config.Redirects = &cdn.RedirectConfig{
						Rules: []cdn.RedirectRule{
							{
								Description:        new("Old shop redirect"),
								Enabled:            new(true),
								Matchers:           []cdn.Matcher{{Values: []string{"/old/*"}}},
								RuleMatchCondition: new(cdn.MATCHCONDITION_ALL),
								StatusCode:         cdn.REDIRECTRULESTATUSCODE__301,
								TargetUrl:          "https://example.com/new",
							},
							{
								Matchers:   []cdn.Matcher{{Values: []string{"/legacy/*"}}},
								StatusCode: cdn.REDIRECTRULESTATUSCODE__302,
								TargetUrl:  "https://example.com/v2",
							},
						},
					}
					r.Distribution.Config.StripResponseCookies = true
					r.Distribution.Config.Tls = cdn.TlsConfig{
						EnableTls10: true,
						EnableTls11: false,
					}
					r.Distribution.Config.Waf = cdn.WafConfig{
						Mode:               cdn.WAFMODE_ENABLED,
						Type:               cdn.WAFTYPE_FREE,
						ParanoiaLevel:      new(cdn.WAFPARANOIALEVEL_L2),
						AllowedHttpMethods: []string{"GET", "POST"},
						EnabledRuleIds:     []string{"rule-id-1"},
					}
				}),
			//nolint:staticcheck //you can't use escape sequences in ``-string-literals
			expected: fmt.Sprintf(`
[106;30;1m                             Distribution                            [0m
 ID                           │ %-37s
──────────────────────────────┼──────────────────────────────────────
 STATUS                       │ ACTIVE                               
──────────────────────────────┼──────────────────────────────────────
 REGIONS                      │ EU                                   
──────────────────────────────┼──────────────────────────────────────
 CREATED AT                   │ %-37s
──────────────────────────────┼──────────────────────────────────────
 UPDATED AT                   │ %-37s
──────────────────────────────┼──────────────────────────────────────
 PROJECT ID                   │ %-37s
──────────────────────────────┼──────────────────────────────────────
 BACKEND TYPE                 │ HTTP                                 
──────────────────────────────┼──────────────────────────────────────
 HTTP ORIGIN URL              │ https://origin.example.com           
──────────────────────────────┼──────────────────────────────────────
 HTTP ORIGIN REQUEST HEADERS  │ X-Custom-Header: CustomValue         
──────────────────────────────┼──────────────────────────────────────
 HTTP GEOFENCING PROPERTIES   │ origin1.example.com: US, CA          
                              │ origin2.example.com: FR, DE          
──────────────────────────────┼──────────────────────────────────────
 BLOCKED COUNTRIES            │ US, CN                               
──────────────────────────────┼──────────────────────────────────────
 BLOCKED IPS                  │ 127.0.0.1                            
──────────────────────────────┼──────────────────────────────────────
 CACHE KEY HEADERS            │ Accept-Encoding                      
──────────────────────────────┼──────────────────────────────────────
 QUERY STRING VARY ENABLED    │ true                                 
──────────────────────────────┼──────────────────────────────────────
 QUERY STRING VARY PARAMETERS │ page, sort                           
──────────────────────────────┼──────────────────────────────────────
 DEFAULT CACHE DURATION       │ P1DT2H30M                            
──────────────────────────────┼──────────────────────────────────────
 FORWARD HOST HEADER          │ true                                 
──────────────────────────────┼──────────────────────────────────────
 LABELS                       │ env=prod, team=cdn                   
──────────────────────────────┼──────────────────────────────────────
 LOG SINK PUSH URL            │ https://logs.example.com             
──────────────────────────────┼──────────────────────────────────────
 MONTHLY LIMIT (BYTES)        │ 104857600                            
──────────────────────────────┼──────────────────────────────────────
 OPTIMIZER ENABLED            │ true                                 
──────────────────────────────┼──────────────────────────────────────
 STRIP RESPONSE COOKIES       │ true                                 
──────────────────────────────┼──────────────────────────────────────
 TLS 1.0 ENABLED              │ true                                 
──────────────────────────────┼──────────────────────────────────────
 TLS 1.1 ENABLED              │ false                                
──────────────────────────────┼──────────────────────────────────────
 WAF MODE                     │ ENABLED                              
──────────────────────────────┼──────────────────────────────────────
 WAF TYPE                     │ FREE                                 
──────────────────────────────┼──────────────────────────────────────
 WAF PARANOIA LEVEL           │ L2                                   


[106;30;1m                                             Redirects                                             [0m
 TARGET URL              │ STATUS CODE │ ENABLED │ DESCRIPTION       │ MATCH CONDITION │ MATCHERS  
─────────────────────────┼─────────────┼─────────┼───────────────────┼─────────────────┼───────────
 https://example.com/new │         301 │ true    │ Old shop redirect │ ALL             │ /old/*    
 https://example.com/v2  │         302 │ true    │                   │ ANY             │ /legacy/* 


[106;30;1m                       WAF                       [0m
 ALLOWED HTTP METHODS     │ GET, POST            
──────────────────────────┼──────────────────────
 CONFIGURED ENABLED RULES │ rule-id-1            
──────────────────────────┼──────────────────────
 DISABLED RULE IDS        │ rule-id-3, rule-id-4 
──────────────────────────┼──────────────────────
 ENABLED RULE IDS         │ rule-id-1, rule-id-2 
──────────────────────────┼──────────────────────
 LOG-ONLY RULE IDS        │ rule-id-5, rule-id-6 

`, testDistributionID, testTime, testTime, testProjectID),
		},
		{
			description: "waf config without resolved waf status",
			format:      "table",
			distribution: fixtureResponse(func(r *cdn.GetDistributionResponse) {
				r.Distribution.Config.Waf = cdn.WafConfig{
					Mode:               cdn.WAFMODE_LOG_ONLY,
					Type:               cdn.WAFTYPE_FREE,
					AllowedHttpMethods: []string{"GET"},
				}
			}),
			//nolint:staticcheck //you can't use escape sequences in ``-string-literals
			expected: fmt.Sprintf(`
[106;30;1m                           Distribution                           [0m
 ID                        │ %-37s
───────────────────────────┼──────────────────────────────────────
 STATUS                    │ ACTIVE                               
───────────────────────────┼──────────────────────────────────────
 REGIONS                   │ EU                                   
───────────────────────────┼──────────────────────────────────────
 CREATED AT                │ %-37s
───────────────────────────┼──────────────────────────────────────
 UPDATED AT                │ %-37s
───────────────────────────┼──────────────────────────────────────
 PROJECT ID                │ %-37s
───────────────────────────┼──────────────────────────────────────
 BACKEND TYPE              │ BUCKET                               
───────────────────────────┼──────────────────────────────────────
 BUCKET URL                │ https://example.com                  
───────────────────────────┼──────────────────────────────────────
 BUCKET REGION             │ eu                                   
───────────────────────────┼──────────────────────────────────────
 BLOCKED COUNTRIES         │                                      
───────────────────────────┼──────────────────────────────────────
 BLOCKED IPS               │                                      
───────────────────────────┼──────────────────────────────────────
 QUERY STRING VARY ENABLED │ false                                
───────────────────────────┼──────────────────────────────────────
 DEFAULT CACHE DURATION    │                                      
───────────────────────────┼──────────────────────────────────────
 FORWARD HOST HEADER       │ false                                
───────────────────────────┼──────────────────────────────────────
 LOG SINK PUSH URL         │                                      
───────────────────────────┼──────────────────────────────────────
 MONTHLY LIMIT (BYTES)     │                                      
───────────────────────────┼──────────────────────────────────────
 OPTIMIZER ENABLED         │                                      
───────────────────────────┼──────────────────────────────────────
 STRIP RESPONSE COOKIES    │ false                                
───────────────────────────┼──────────────────────────────────────
 TLS 1.0 ENABLED           │ false                                
───────────────────────────┼──────────────────────────────────────
 TLS 1.1 ENABLED           │ false                                
───────────────────────────┼──────────────────────────────────────
 WAF MODE                  │ LOG_ONLY                             
───────────────────────────┼──────────────────────────────────────
 WAF TYPE                  │ FREE                                 


[106;30;1m             WAF            [0m
 ALLOWED HTTP METHODS │ GET 

`, testDistributionID, testTime, testTime, testProjectID),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()
			if err := outputResult(params.Printer, tt.format, tt.distribution); (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}

			diff := cmp.Diff(params.Out.String(), tt.expected)
			if diff != "" {
				t.Fatalf("outputResult() output mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
