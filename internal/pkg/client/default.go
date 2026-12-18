package client

import (
	"fmt"

	"github.com/spf13/viper"
	"github.com/stackitcloud/stackit-sdk-go/core/config"
	authorization "github.com/stackitcloud/stackit-sdk-go/services/authorization/v2api"
	resourcemanager "github.com/stackitcloud/stackit-sdk-go/services/resourcemanager/v0api"

	cliConfig "github.com/stackitcloud/stackit-cli/internal/pkg/config"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
)

type DefaultClientFactory struct {
	AuthConfig config.ConfigurationOption
	Printer    *print.Printer
	UserAgent  string
}

func (f *DefaultClientFactory) defaultConfigOptions(customEndpoint string) []config.ConfigurationOption {
	apiClientConfigOptions := []config.ConfigurationOption{
		f.AuthConfig,
		config.WithUserAgent(f.UserAgent),
	}

	if customEndpoint != "" {
		apiClientConfigOptions = append(apiClientConfigOptions, config.WithEndpoint(customEndpoint))
	}

	if f.Printer.IsVerbosityDebug() {
		apiClientConfigOptions = append(apiClientConfigOptions,
			config.WithMiddleware(print.RequestResponseCapturer(f.Printer)),
		)
	}

	return apiClientConfigOptions
}

func (f *DefaultClientFactory) NewResourceManagerV0Client() (resourcemanager.DefaultAPI, error) {
	apiClientConfigOptions := f.defaultConfigOptions(viper.GetString(cliConfig.ResourceManagerEndpointKey))

	apiClient, err := resourcemanager.NewAPIClient(apiClientConfigOptions...)
	if err != nil {
		return nil, fmt.Errorf("configuring resourcemanager v0 client: %w. This is an error related to the provider configuration, not to the action configuration", err)
	}

	return apiClient.DefaultAPI, nil
}

func (f *DefaultClientFactory) NewAuthorizationV2Client() (authorization.DefaultAPI, error) {
	apiClientConfigOptions := f.defaultConfigOptions(viper.GetString(cliConfig.AuthorizationCustomEndpointKey))

	apiClient, err := authorization.NewAPIClient(apiClientConfigOptions...)
	if err != nil {
		return nil, fmt.Errorf("configuring authorization v2 client: %w. This is an error related to the provider configuration, not to the action configuration", err)
	}

	return apiClient.DefaultAPI, nil
}
