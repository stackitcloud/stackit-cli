package unset

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"
)

func fixtureFlagValues(mods ...func(flagValues map[string]bool)) map[string]bool {
	flagValues := map[string]bool{
		asyncFlag:        true,
		outputFormatFlag: true,
		projectIdFlag:    true,
		verbosityFlag:    true,
		assumeYesFlag:    true,

		sessionTimeLimitFlag:                             true,
		identityProviderCustomWellKnownConfigurationFlag: true,
		identityProviderCustomClientIdFlag:               true,
		allowedUrlDomainFlag:                             true,

		authorizationCustomEndpointFlag:     true,
		automationCustomEndpointFlag:        true,
		albCustomEndpointFlag:               true,
		albWafCustomEndpointFlag:            true,
		dnsCustomEndpointFlag:               true,
		edgeCustomEndpointFlag:              true,
		loadBalancerCustomEndpointFlag:      true,
		logMeCustomEndpointFlag:             true,
		mariaDBCustomEndpointFlag:           true,
		modelExperimentsCustomEndpointFlag:  true,
		objectStorageCustomEndpointFlag:     true,
		observabilityCustomEndpointFlag:     true,
		openSearchCustomEndpointFlag:        true,
		rabbitMQCustomEndpointFlag:          true,
		redisCustomEndpointFlag:             true,
		resourceManagerCustomEndpointFlag:   true,
		secretsManagerCustomEndpointFlag:    true,
		kmsCustomEndpointFlag:               true,
		serviceAccountCustomEndpointFlag:    true,
		serverBackupCustomEndpointFlag:      true,
		serverOsUpdateCustomEndpointFlag:    true,
		runCommandCustomEndpointFlag:        true,
		scfCustomEndpointFlag:               true,
		sfsCustomEndpointFlag:               true,
		skeCustomEndpointFlag:               true,
		sqlServerFlexCustomEndpointFlag:     true,
		iaasAlphaCustomEndpointFlag:         true,
		iaasCustomEndpointFlag:              true,
		tokenCustomEndpointFlag:             true,
		intakeCustomEndpointFlag:            true,
		logsCustomEndpointFlag:              true,
		telemetryRouterCustomEndpointFlag:   true,
		cdnCustomEndpointFlag:               true,
		vpnCustomEndpointFlag:               true,
		containerRegistryCustomEndpointFlag: true,
		telemetryLinkCustomEndpointFlag:     true,
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		Async:        true,
		OutputFormat: true,
		ProjectId:    true,
		Verbosity:    true,
		AssumeYes:    true,

		SessionTimeLimit:               true,
		IdentityProviderCustomEndpoint: true,
		IdentityProviderCustomClientID: true,
		AllowedUrlDomain:               true,

		AuthorizationCustomEndpoint:     true,
		AutomationCustomEndpoint:        true,
		AlbCustomEndpoint:               true,
		AlbWafCustomEndpoint:            true,
		DNSCustomEndpoint:               true,
		EdgeCustomEndpoint:              true,
		LoadBalancerCustomEndpoint:      true,
		LogMeCustomEndpoint:             true,
		MariaDBCustomEndpoint:           true,
		ModelExperimentsCustomEndpoint:  true,
		ObjectStorageCustomEndpoint:     true,
		ObservabilityCustomEndpoint:     true,
		OpenSearchCustomEndpoint:        true,
		RabbitMQCustomEndpoint:          true,
		RedisCustomEndpoint:             true,
		ResourceManagerCustomEndpoint:   true,
		SecretsManagerCustomEndpoint:    true,
		KMSCustomEndpoint:               true,
		ServiceAccountCustomEndpoint:    true,
		ServerBackupCustomEndpoint:      true,
		ServerOsUpdateCustomEndpoint:    true,
		RunCommandCustomEndpoint:        true,
		ScfCustomEndpoint:               true,
		SfsCustomEndpoint:               true,
		SKECustomEndpoint:               true,
		SQLServerFlexCustomEndpoint:     true,
		IaaSAlphaCustomEndpoint:         true,
		IaaSCustomEndpoint:              true,
		TokenCustomEndpoint:             true,
		IntakeCustomEndpoint:            true,
		LogsCustomEndpoint:              true,
		TelemetryRouterCustomEndpoint:   true,
		CDNCustomEndpoint:               true,
		VpnCustomEndpoint:               true,
		ContainerRegistryCustomEndpoint: true,
		TelemetryLinkCustomEndpoint:     true,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description   string
		flagValues    map[string]bool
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
			description: "no values",
			flagValues:  map[string]bool{},
			isValid:     true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Async = false
				model.OutputFormat = false
				model.ProjectId = false
				model.Verbosity = false
				model.AssumeYes = false

				model.SessionTimeLimit = false
				model.IdentityProviderCustomEndpoint = false
				model.IdentityProviderCustomClientID = false
				model.AllowedUrlDomain = false

				model.AuthorizationCustomEndpoint = false
				model.AutomationCustomEndpoint = false
				model.AlbCustomEndpoint = false
				model.AlbWafCustomEndpoint = false
				model.DNSCustomEndpoint = false
				model.EdgeCustomEndpoint = false
				model.LoadBalancerCustomEndpoint = false
				model.LogMeCustomEndpoint = false
				model.MariaDBCustomEndpoint = false
				model.ModelExperimentsCustomEndpoint = false
				model.ObjectStorageCustomEndpoint = false
				model.ObservabilityCustomEndpoint = false
				model.OpenSearchCustomEndpoint = false
				model.RabbitMQCustomEndpoint = false
				model.RedisCustomEndpoint = false
				model.ResourceManagerCustomEndpoint = false
				model.SecretsManagerCustomEndpoint = false
				model.KMSCustomEndpoint = false
				model.ServiceAccountCustomEndpoint = false
				model.ServerBackupCustomEndpoint = false
				model.ServerOsUpdateCustomEndpoint = false
				model.RunCommandCustomEndpoint = false
				model.ScfCustomEndpoint = false
				model.SfsCustomEndpoint = false
				model.SKECustomEndpoint = false
				model.SQLServerFlexCustomEndpoint = false
				model.IaaSAlphaCustomEndpoint = false
				model.IaaSCustomEndpoint = false
				model.TokenCustomEndpoint = false
				model.IntakeCustomEndpoint = false
				model.LogsCustomEndpoint = false
				model.TelemetryRouterCustomEndpoint = false
				model.CDNCustomEndpoint = false
				model.VpnCustomEndpoint = false
				model.ContainerRegistryCustomEndpoint = false
				model.TelemetryLinkCustomEndpoint = false
			}),
		},
		{
			description: "project id empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[projectIdFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ProjectId = false
			}),
		},
		{
			description: "output format empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[outputFormatFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.OutputFormat = false
			}),
		},
		{
			description: "identity provider custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[identityProviderCustomWellKnownConfigurationFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.IdentityProviderCustomEndpoint = false
			}),
		},
		{
			description: "identity provider custom client id empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[identityProviderCustomClientIdFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.IdentityProviderCustomClientID = false
			}),
		},
		{
			description: "allowed url domain empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[allowedUrlDomainFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.AllowedUrlDomain = false
			}),
		},
		{
			description: "observability custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[observabilityCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ObservabilityCustomEndpoint = false
			}),
		},
		{
			description: "automation custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[automationCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.AutomationCustomEndpoint = false
			}),
		},
		{
			description: "alb custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[albCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.AlbCustomEndpoint = false
			}),
		},
		{
			description: "alb waf custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[albWafCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.AlbWafCustomEndpoint = false
			}),
		},
		{
			description: "dns custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[dnsCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.DNSCustomEndpoint = false
			}),
		},
		{
			description: "edge custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[edgeCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.EdgeCustomEndpoint = false
			}),
		},
		{
			description: "secrets manager custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[secretsManagerCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.SecretsManagerCustomEndpoint = false
			}),
		},
		{
			description: "kms custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[kmsCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.KMSCustomEndpoint = false
			}),
		},
		{
			description: "container registry custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[containerRegistryCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ContainerRegistryCustomEndpoint = false
			}),
		},
		{
			description: "service account custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[serviceAccountCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ServiceAccountCustomEndpoint = false
			}),
		},
		{
			description: "model experiments custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[modelExperimentsCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ModelExperimentsCustomEndpoint = false
			}),
		},
		{
			description: "scf custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[scfCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ScfCustomEndpoint = false
			}),
		},
		{
			description: "sfs custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[sfsCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.SfsCustomEndpoint = false
			}),
		},
		{
			description: "ske custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[skeCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.SKECustomEndpoint = false
			}),
		},
		{
			description: "resource manager custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[resourceManagerCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ResourceManagerCustomEndpoint = false
			}),
		},
		{
			description: "serverbackup custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[serverBackupCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ServerBackupCustomEndpoint = false
			}),
		},
		{
			description: "serverosupdate custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[serverOsUpdateCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ServerOsUpdateCustomEndpoint = false
			}),
		},
		{
			description: "runcommand custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[runCommandCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.RunCommandCustomEndpoint = false
			}),
		},
		{
			description: "token custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[tokenCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.TokenCustomEndpoint = false
			}),
		},
		{
			description: "logs custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[logsCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.LogsCustomEndpoint = false
			}),
		},
		{
			description: "telemetry router custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[telemetryRouterCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.TelemetryRouterCustomEndpoint = false
			}),
		},
		{
			description: "cdn custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[cdnCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.CDNCustomEndpoint = false
			}),
		},
		{
			description: "vpn custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[vpnCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.VpnCustomEndpoint = false
			}),
		},
		{
			description: "telemetrylink custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[telemetryLinkCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.TelemetryLinkCustomEndpoint = false
			}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()
			cmd := NewCmd(params.CmdParams)

			for flag, value := range tt.flagValues {
				stringBool := fmt.Sprintf("%v", value)

				err := cmd.Flags().Set(flag, stringBool)
				if err != nil {
					if !tt.isValid {
						return
					}

					t.Fatalf("setting flag --%s=%s: %v", flag, stringBool, err)
				}
			}

			err := cmd.ValidateRequiredFlags()
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("error validating flags: %v", err)
			}

			model := parseInput(params.Printer, cmd)

			if !tt.isValid {
				t.Fatalf("did not fail on invalid input")
			}

			diff := cmp.Diff(model, tt.expectedModel)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}
