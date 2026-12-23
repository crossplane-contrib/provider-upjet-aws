// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package lakeformation

import (
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/upbound/provider-aws/v2/config/diffutils"
	"github.com/upbound/provider-aws/v2/config/namespaced/common"
)

// Configure adds configurations for the lakeformation group.
func Configure(p *config.Provider) { //nolint:gocyclo
	p.AddResourceConfigurator("aws_lakeformation_data_lake_settings", func(r *config.Resource) {
		delete(r.References, "create_database_default_permissions.principal")
		delete(r.References, "create_table_default_permissions.principal")
	})

	p.AddResourceConfigurator("aws_lakeformation_permissions", func(r *config.Resource) {
		delete(r.References, "principal")
		delete(r.References, "table_with_columns.database_name")
	})
	p.AddResourceConfigurator("aws_lakeformation_opt_in", func(r *config.Resource) {
		// Terraform requires it through a block validator, which upjet does not run.
		r.TerraformResource.Schema["principal"].Required = true
		r.TerraformResource.Schema["principal"].Computed = false
		r.TerraformResource.Schema["principal"].Optional = false
		// Read dereferences it and CreateLakeFormationOptIn requires it.
		r.TerraformResource.Schema["resource_data"].Required = true
		r.TerraformResource.Schema["resource_data"].Computed = false
		r.TerraformResource.Schema["resource_data"].Optional = false
		r.References["principal.data_lake_principal_identifier"] = config.Reference{
			TerraformName: "aws_iam_role",
			Extractor:     common.PathARNExtractor,
		}
		r.References["resource_data.database.name"] = config.Reference{
			TerraformName: "aws_glue_catalog_database",
		}
		r.References["resource_data.table.database_name"] = config.Reference{
			TerraformName: "aws_glue_catalog_database",
		}
		r.References["resource_data.table.name"] = config.Reference{
			TerraformName: "aws_glue_catalog_table",
		}
		r.References["resource_data.table_with_columns.database_name"] = config.Reference{
			TerraformName: "aws_glue_catalog_database",
		}
		r.References["resource_data.table_with_columns.name"] = config.Reference{
			TerraformName: "aws_glue_catalog_table",
		}
		r.References["resource_data.data_location.resource_arn"] = config.Reference{
			TerraformName: "aws_lakeformation_resource",
			Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("arn",false)`,
		}

		r.AddSingletonListConversion("condition", "condition")
		r.AddSingletonListConversion("principal", "principal")
		r.AddSingletonListConversion("resource_data", "resourceData")
		r.AddSingletonListConversion("resource_data[*].catalog", "resourceData[*].catalog")
		r.AddSingletonListConversion("resource_data[*].data_cells_filter", "resourceData[*].dataCellsFilter")
		r.AddSingletonListConversion("resource_data[*].data_location", "resourceData[*].dataLocation")
		r.AddSingletonListConversion("resource_data[*].database", "resourceData[*].database")
		r.AddSingletonListConversion("resource_data[*].lf_tag", "resourceData[*].lfTag")
		r.AddSingletonListConversion("resource_data[*].lf_tag_expression", "resourceData[*].lfTagExpression")
		r.AddSingletonListConversion("resource_data[*].lf_tag_policy", "resourceData[*].lfTagPolicy")
		r.AddSingletonListConversion("resource_data[*].table", "resourceData[*].table")
		r.AddSingletonListConversion("resource_data[*].table_with_columns", "resourceData[*].tableWithColumns")
		r.AddSingletonListConversion("resource_data[*].table_with_columns[*].column_wildcard", "resourceData[*].tableWithColumns[*].columnWildcard")
	})
	p.AddResourceConfigurator("aws_lakeformation_lf_tag", func(r *config.Resource) {
		// Required in the external name; Terraform defaults it to the account ID.
		r.TerraformResource.Schema["catalog_id"].Computed = false
		r.TerraformResource.Schema["catalog_id"].Optional = false
	})
	p.AddResourceConfigurator("aws_lakeformation_resource_lf_tags", func(r *config.Resource) {
		r.References["lf_tag.key"] = config.Reference{
			TerraformName: "aws_lakeformation_lf_tag",
			Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("key",false)`,
		}
		r.References["database.name"] = config.Reference{
			TerraformName: "aws_glue_catalog_database",
		}
		r.References["table.database_name"] = config.Reference{
			TerraformName: "aws_glue_catalog_database",
		}
		r.References["table.name"] = config.Reference{
			TerraformName: "aws_glue_catalog_table",
		}
		r.References["table_with_columns.database_name"] = config.Reference{
			TerraformName: "aws_glue_catalog_database",
		}
		r.References["table_with_columns.name"] = config.Reference{
			TerraformName: "aws_glue_catalog_table",
		}
		suppressRehash := diffutils.SuppressComputedOnlySetRehashFor(r, "lf_tag")
		r.TerraformCustomDiff = func(diff *terraform.InstanceDiff, s *terraform.InstanceState, c *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
			// Read never sets the resource blocks, so an unset one is planned as computed and would force replacement.
			if diff != nil && !diff.Destroy && diff.Attributes != nil {
				for _, b := range []string{"database", "table", "table_with_columns"} {
					if d, ok := diff.Attributes[b+".#"]; ok && d.Old == "" && d.New == "" && d.NewComputed {
						delete(diff.Attributes, b+".#")
					}
				}
			}
			return suppressRehash(diff, s, c)
		}
	})
	p.AddResourceConfigurator("aws_lakeformation_resource_lf_tag", func(r *config.Resource) {
		// Terraform requires it through a block validator, which upjet does not run.
		r.TerraformResource.Schema["lf_tag"].Required = true
		r.TerraformResource.Schema["lf_tag"].Computed = false
		r.TerraformResource.Schema["lf_tag"].Optional = false
		r.References["lf_tag.key"] = config.Reference{
			TerraformName: "aws_lakeformation_lf_tag",
			Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("key",false)`,
		}
		r.References["database.name"] = config.Reference{
			TerraformName: "aws_glue_catalog_database",
		}
		r.References["table.database_name"] = config.Reference{
			TerraformName: "aws_glue_catalog_database",
		}
		r.References["table.name"] = config.Reference{
			TerraformName: "aws_glue_catalog_table",
		}
		r.References["table_with_columns.database_name"] = config.Reference{
			TerraformName: "aws_glue_catalog_database",
		}
		r.References["table_with_columns.name"] = config.Reference{
			TerraformName: "aws_glue_catalog_table",
		}
		r.AddSingletonListConversion("database", "database")
		r.AddSingletonListConversion("lf_tag", "lfTag")
		r.AddSingletonListConversion("table", "table")
		r.AddSingletonListConversion("table_with_columns", "tableWithColumns")
		r.AddSingletonListConversion("table_with_columns[*].column_wildcard", "tableWithColumns[*].columnWildcard")
	})
	p.AddResourceConfigurator("aws_lakeformation_lf_tag_expression", func(r *config.Resource) {
		// Read sends it as is; Terraform defaults it to the account ID only in Create.
		r.TerraformResource.Schema["catalog_id"].Required = true
		r.TerraformResource.Schema["catalog_id"].Computed = false
		r.TerraformResource.Schema["catalog_id"].Optional = false
		// Terraform requires it through a block validator, which upjet does not run.
		r.TerraformResource.Schema["expression"].Required = true
		r.TerraformResource.Schema["expression"].Computed = false
		r.TerraformResource.Schema["expression"].Optional = false
		r.References["expression.tag_key"] = config.Reference{
			TerraformName: "aws_lakeformation_lf_tag",
			Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("key",false)`,
		}
	})
	p.AddResourceConfigurator("aws_lakeformation_data_cells_filter", func(r *config.Resource) {
		// Terraform requires it through a block validator, which upjet does not run.
		r.TerraformResource.Schema["table_data"].Required = true
		r.TerraformResource.Schema["table_data"].Computed = false
		r.TerraformResource.Schema["table_data"].Optional = false
		r.References["table_data.database_name"] = config.Reference{
			TerraformName: "aws_glue_catalog_database",
		}
		r.References["table_data.table_name"] = config.Reference{
			TerraformName: "aws_glue_catalog_table",
		}
		r.AddSingletonListConversion("table_data", "tableData")
		r.AddSingletonListConversion("table_data[*].column_wildcard", "tableData[*].columnWildcard")
		r.AddSingletonListConversion("table_data[*].row_filter", "tableData[*].rowFilter")
		r.AddSingletonListConversion("table_data[*].row_filter[*].all_rows_wildcard", "tableData[*].rowFilter[*].allRowsWildcard")
	})
	p.AddResourceConfigurator("aws_lakeformation_identity_center_configuration", func(r *config.Resource) {
		// Read sends it as is; Terraform defaults it to the account ID only in Create.
		r.TerraformResource.Schema["catalog_id"].Required = true
		r.TerraformResource.Schema["catalog_id"].Computed = false
		r.TerraformResource.Schema["catalog_id"].Optional = false
	})
}
