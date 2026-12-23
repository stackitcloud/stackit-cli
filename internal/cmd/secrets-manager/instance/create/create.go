package create

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	secretsmanager "github.com/stackitcloud/stackit-sdk-go/services/secretsmanager/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/secrets-manager/client"

	"github.com/spf13/cobra"
)

const (
	instanceNameFlag = "name"
	aclFlag          = "acl"

	kmsKeyIdFlag               = "kms-key-id"
	kmsKeyringIdFlag           = "kms-keyring-id"
	kmsKeyVersionFlag          = "kms-key-version"
	kmsServiceAccountEmailFlag = "kms-service-account-email"
)

type inputModel struct {
	*globalflags.GlobalFlagModel

	InstanceName string
	Acls         *[]string

	KmsKeyId               *string
	KmsKeyringId           *string
	KmsKeyVersion          *int64
	KmsServiceAccountEmail *string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates a Secrets Manager instance",
		Long:  "Creates a Secrets Manager instance.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a Secrets Manager instance with name "my-instance"`,
				`$ stackit secrets-manager instance create --name my-instance`),
			examples.NewExample(
				`Create a Secrets Manager instance with name "my-instance" and specify IP range which is allowed to access it`,
				`$ stackit secrets-manager instance create --name my-instance --acl 1.2.3.0/24`),
			examples.NewExample(
				`Create a Secrets Manager instance with name "my-instance" and configure KMS key options`,
				`$ stackit secrets-manager instance create --name my-instance --kms-key-id key-id --kms-keyring-id keyring-id --kms-key-version 1 --kms-service-account-email my-service-account-1234567@sa.stackit.cloud`),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			// Configure API client
			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			projectLabel, err := projectname.GetProjectName(ctx, params.Printer, params.Clients.ResourcemanagerV0Client, cmd)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

				projectLabel = model.ProjectId
			}

			prompt := fmt.Sprintf("Are you sure you want to create a Secrets Manager instance for project %q?", projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API to create instance
			req := buildCreateInstanceRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("create Secrets Manager instance: %w", err)
			}

			instanceId := resp.Id

			// Call API to create ACLs for instance, if ACLs are provided
			if model.Acls != nil {
				updateReq := buildUpdateACLsRequest(ctx, model, instanceId, apiClient)

				err = updateReq.Execute()
				if err != nil {
					return fmt.Errorf(`the Secrets Manager instance was successfully created, but the configuration of the ACLs failed. The default behavior is to have no ACL.

If you want to retry configuring the ACLs, you can do it via: 
  $ stackit secrets-manager instance update %s --acl %s`, instanceId, *model.Acls)
				}
			}

			return outputResult(params.Printer, model.OutputFormat, projectLabel, instanceId, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().StringP(instanceNameFlag, "n", "", "Instance name")
	cmd.Flags().Var(flags.CIDRSliceFlag(), aclFlag, "List of IP networks in CIDR notation which are allowed to access this instance")

	cmd.Flags().String(kmsKeyIdFlag, "", "ID of the KMS key to use for encryption")
	cmd.Flags().String(kmsKeyringIdFlag, "", "ID of the KMS key ring")
	cmd.Flags().Int64(kmsKeyVersionFlag, 0, "Version of the KMS key")
	cmd.Flags().String(kmsServiceAccountEmailFlag, "", "Service account email for KMS access")

	err := flags.MarkFlagsRequired(cmd, instanceNameFlag)
	cobra.CheckErr(err)

	cmd.MarkFlagsRequiredTogether(kmsKeyIdFlag, kmsKeyringIdFlag, kmsKeyVersionFlag, kmsServiceAccountEmailFlag)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &cliErr.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel:        globalFlags,
		InstanceName:           flags.FlagToStringValue(p, cmd, instanceNameFlag),
		Acls:                   flags.FlagToStringSlicePointer(p, cmd, aclFlag),
		KmsKeyId:               flags.FlagToStringPointer(p, cmd, kmsKeyIdFlag),
		KmsKeyringId:           flags.FlagToStringPointer(p, cmd, kmsKeyringIdFlag),
		KmsKeyVersion:          flags.FlagToInt64Pointer(p, cmd, kmsKeyVersionFlag),
		KmsServiceAccountEmail: flags.FlagToStringPointer(p, cmd, kmsServiceAccountEmailFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildCreateInstanceRequest(ctx context.Context, model *inputModel, apiClient *secretsmanager.APIClient) secretsmanager.ApiCreateInstanceRequest {
	req := apiClient.DefaultAPI.CreateInstance(ctx, model.ProjectId)

	payload := secretsmanager.CreateInstancePayload{
		Name: model.InstanceName,
	}

	if model.KmsKeyId != nil && model.KmsKeyringId != nil && model.KmsKeyVersion != nil && model.KmsServiceAccountEmail != nil {
		payload.KmsKey = &secretsmanager.KmsKeyPayload{
			KeyId:               *model.KmsKeyId,
			KeyRingId:           *model.KmsKeyringId,
			KeyVersion:          *model.KmsKeyVersion,
			ServiceAccountEmail: *model.KmsServiceAccountEmail,
		}
	}

	req = req.CreateInstancePayload(payload)

	return req
}

func buildUpdateACLsRequest(ctx context.Context, model *inputModel, instanceId string, apiClient *secretsmanager.APIClient) secretsmanager.ApiUpdateACLsRequest {
	req := apiClient.DefaultAPI.UpdateACLs(ctx, model.ProjectId, instanceId)

	cidrs := make([]secretsmanager.UpdateACLPayload, len(*model.Acls))

	for i, acl := range *model.Acls {
		cidrs[i] = secretsmanager.UpdateACLPayload{Cidr: acl}
	}

	req = req.UpdateACLsPayload(secretsmanager.UpdateACLsPayload{Cidrs: cidrs})

	return req
}

func outputResult(p *print.Printer, outputFormat, projectLabel, instanceId string, instance *secretsmanager.Instance) error {
	if instance == nil {
		return fmt.Errorf("instance is nil")
	}

	return p.OutputResult(outputFormat, instance, func() error {
		p.Outputf("Created instance for project %q. Instance ID: %s\n", projectLabel, instanceId)
		return nil
	})
}
