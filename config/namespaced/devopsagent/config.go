// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package devopsagent

import (
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/registry"

	"github.com/upbound/provider-aws/v2/config/namespaced/common"
)

const operatorAppRoleARNDoc = "- (Required) ARN of the IAM role that Operator App users assume to access DevOps Agent APIs."

// Configure adds configurations for the devopsagent group.
func Configure(p *config.Provider) { //nolint:gocyclo
	p.AddResourceConfigurator("aws_devopsagent_agent_space", func(r *config.Resource) {
		r.AddSingletonListConversion("operator_app", "operatorApp")
		r.AddSingletonListConversion("operator_app[*].iam", "operatorApp[*].iam")
		r.AddSingletonListConversion("operator_app[*].idc", "operatorApp[*].idc")
		r.AddSingletonListConversion("operator_app[*].idp", "operatorApp[*].idp")
		r.References["operator_app.iam.operator_app_role_arn"] = config.Reference{
			TerraformName: "aws_iam_role",
			Extractor:     common.PathARNExtractor,
		}
		r.References["operator_app.idc.operator_app_role_arn"] = config.Reference{
			TerraformName: "aws_iam_role",
			Extractor:     common.PathARNExtractor,
		}
		r.References["operator_app.idp.operator_app_role_arn"] = config.Reference{
			TerraformName: "aws_iam_role",
			Extractor:     common.PathARNExtractor,
		}
		// operator_app exists only in the upbound fork of the Terraform
		// provider, so the upstream docs do not describe it. Every path is
		// listed, because the suffix match on the "arn" doc would otherwise
		// describe the role and instance ARNs as the Agent Space ARN.
		r.MetaResource.ArgumentDocs["operator_app"] = "- (Optional) Operator App configuration. At least one of iam, idc or idp is required, and more than one authentication flow can be enabled at the same time. The API only supports updating the idp client_secret in place, so changing any other argument of an enabled flow disables and re-enables that flow. Removing the block disables all flows."
		r.MetaResource.ArgumentDocs["operator_app.operator_app_url"] = "- URL of the Operator App."
		r.MetaResource.ArgumentDocs["operator_app.iam"] = "- (Optional) IAM authentication flow."
		r.MetaResource.ArgumentDocs["operator_app.iam.operator_app_role_arn"] = operatorAppRoleARNDoc
		r.MetaResource.ArgumentDocs["operator_app.idc"] = "- (Optional) IAM Identity Center authentication flow."
		r.MetaResource.ArgumentDocs["operator_app.idc.idc_application_arn"] = "- ARN of the IAM Identity Center application created for the Operator App."
		r.MetaResource.ArgumentDocs["operator_app.idc.idc_instance_arn"] = "- (Required) ARN of the IAM Identity Center instance used to create the application."
		r.MetaResource.ArgumentDocs["operator_app.idc.operator_app_role_arn"] = operatorAppRoleARNDoc
		r.MetaResource.ArgumentDocs["operator_app.idp"] = "- (Optional) External identity provider authentication flow."
		r.MetaResource.ArgumentDocs["operator_app.idp.client_id"] = "- (Required) OIDC client ID of the external identity provider application."
		r.MetaResource.ArgumentDocs["operator_app.idp.client_secret"] = "- (Required) OIDC client secret of the external identity provider application. The API does not return the secret."
		r.MetaResource.ArgumentDocs["operator_app.idp.issuer_url"] = "- (Required) OIDC issuer URL of the external identity provider."
		r.MetaResource.ArgumentDocs["operator_app.idp.operator_app_role_arn"] = operatorAppRoleARNDoc
		r.MetaResource.ArgumentDocs["operator_app.idp.provider"] = "- (Required) Name of the external identity provider. Valid values: okta, entra."
		// The block isn't late-initialized, so the spec of an existing
		// AgentSpace doesn't change. Fewer objects need a migration if upstream
		// adds the setting in another shape.
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, "operator_app")
	})

	p.AddResourceConfigurator("aws_devopsagent_asset", func(r *config.Resource) {
		r.AddSingletonListConversion("content", "content")
		r.AddSingletonListConversion("content[*].file", "content[*].file")
		r.AddSingletonListConversion("content[*].file[*].body", "content[*].file[*].body")
		r.AddSingletonListConversion("content[*].source_url", "content[*].sourceUrl")
		r.AddSingletonListConversion("content[*].zip", "content[*].zip")
	})

	p.AddResourceConfigurator("aws_devopsagent_association", func(r *config.Resource) {
		r.AddSingletonListConversion("configuration", "configuration")
		r.AddSingletonListConversion("configuration[*].aws", "configuration[*].aws")
		r.AddSingletonListConversion("configuration[*].source_aws", "configuration[*].sourceAws")
		r.References["agent_space_id"] = config.Reference{
			TerraformName: "aws_devopsagent_agent_space",
			Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("agent_space_id",true)`,
		}
		r.References["configuration.aws.assumable_role_arn"] = config.Reference{
			TerraformName: "aws_iam_role",
			Extractor:     common.PathARNExtractor,
		}
		r.References["configuration.aws.agent_elevated_role_arn"] = config.Reference{
			TerraformName: "aws_iam_role",
			Extractor:     common.PathARNExtractor,
		}
		r.References["configuration.source_aws.assumable_role_arn"] = config.Reference{
			TerraformName: "aws_iam_role",
			Extractor:     common.PathARNExtractor,
		}
		r.References["configuration.source_aws.agent_elevated_role_arn"] = config.Reference{
			TerraformName: "aws_iam_role",
			Extractor:     common.PathARNExtractor,
		}
		// The resource exists only in the upbound fork of the Terraform
		// provider, so the upstream docs have no page to scrape for it.
		r.MetaResource = &registry.Resource{
			Name:        "aws_devopsagent_association",
			Title:       "aws_devopsagent_association",
			SubCategory: "DevOps Agent",
			Description: "Manages an AWS DevOps Agent association between an Agent Space and a service: an AWS monitor account or an AWS source account. " +
				"An association that already exists can't be created again: set its association ID as the external name to manage it. " +
				"The provider needs the aidevops:ListAssociations permission to check for existing associations. " +
				"For account associations, the caller needs iam:PassRole on the assumable and elevated roles, with the iam:PassedToService condition set to aidevops.amazonaws.com.",
			ArgumentDocs: map[string]string{
				"agent_space_id":                                          "- (Required) Identifier of the local Agent Space. Changing this value requires replacement.",
				"association_id":                                          "- Identifier of the association.",
				"configuration":                                           "- (Required) Configuration of the service the Agent Space is associated with. Exactly one of aws or source_aws must be set, and changing which one is set requires replacement.",
				"configuration.aws":                                       "- (Optional) AWS monitor account.",
				"configuration.aws.account_id":                            "- (Required) ID of the AWS account that hosts the Agent Space. Changing this value requires replacement.",
				"configuration.aws.account_type":                          "- (Required) Type of the account. Valid value is monitor. Changing this value requires replacement.",
				"configuration.aws.agent_elevated_role_arn":               "- (Optional) ARN of the IAM role the agent assumes for elevated directed actions. Without it, only non-elevated directed actions are available in the account.",
				"configuration.aws.agent_elevated_role_arn_status":        "- Validation status of agent_elevated_role_arn. The service updates it asynchronously after the role is set. Valid values are pending-confirmation, valid and invalid.",
				"configuration.aws.assumable_role_arn":                    "- (Required) ARN of the IAM role the agent assumes to operate in the account.",
				"configuration.source_aws":                                "- (Optional) AWS source account.",
				"configuration.source_aws.account_id":                     "- (Required) ID of the source AWS account. It must differ from the account that hosts the Agent Space. Changing this value requires replacement.",
				"configuration.source_aws.account_type":                   "- (Required) Type of the account. Valid value is source. Changing this value requires replacement.",
				"configuration.source_aws.agent_elevated_role_arn":        "- (Optional) ARN of the IAM role the agent assumes for elevated directed actions in the source account. Without it, only non-elevated directed actions are available in the account.",
				"configuration.source_aws.agent_elevated_role_arn_status": "- Validation status of agent_elevated_role_arn. The service updates it asynchronously after the role is set. Valid values are pending-confirmation, valid and invalid.",
				"configuration.source_aws.assumable_role_arn":             "- (Required) ARN of the IAM role the agent assumes to operate in the source account.",
				"configuration.source_aws.external_id":                    "- (Optional) External ID the agent passes when assuming the roles in the source account, to prevent the confused deputy problem.",
				"region":                                                  "- (Optional) Region where this resource will be managed. Defaults to the Region set in the provider configuration.",
				"service_id":                                              "- (Required) Identifier of the service. Use aws for account associations. Changing this value requires replacement.",
				"status":                                                  "- Validation status returned by AWS for the association.",
			},
		}
	})
}
