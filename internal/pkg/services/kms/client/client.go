package client

import (
	kms "github.com/stackitcloud/stackit-sdk-go/services/kms/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/config"
	genericclient "github.com/stackitcloud/stackit-cli/internal/pkg/generic-client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
)

func ConfigureClient(params *types.CmdParams) (*kms.APIClient, error) {
	return genericclient.ConfigureClientGeneric(params.Printer, params.CliVersion, params.Viper.GetString(config.KMSCustomEndpointKey), false, kms.NewAPIClient)
}
