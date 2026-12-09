// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package kinesisanalytics2

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/upbound/provider-aws/v2/config/namespaced/common"
)

// Configure adds configurations for the kinesisanalytics2 group.
func Configure(p *config.Provider) { //nolint:gocyclo
	p.AddResourceConfigurator("aws_kinesisanalyticsv2_application", func(r *config.Resource) {
		r.References["application_configuration.application_code_configuration.code_content.s3_content_location.bucket_arn"] = config.Reference{
			TerraformName: "aws_s3_bucket",
			Extractor:     common.PathARNExtractor,
		}
		r.References["service_execution_role"] = config.Reference{
			TerraformName: "aws_iam_role",
			Extractor:     common.PathARNExtractor,
		}
		r.References["application_configuration.sql_application_configuration.reference_data_source.s3_reference_data_source.bucket_arn"] = config.Reference{
			TerraformName: "aws_s3_bucket",
			Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("arn",true)`,
		}
		r.References["application_configuration.sql_application_configuration.input.kinesis_streams_input.resource_arn"] = config.Reference{
			TerraformName: "aws_kinesis_stream",
			Extractor:     common.PathTerraformIDExtractor,
		}
		// application_system_rollback_configuration exists only in the upbound
		// fork of the Terraform provider, so the upstream docs do not describe it.
		r.MetaResource.ArgumentDocs["application_configuration.application_system_rollback_configuration"] = "- (Optional) System rollback configuration for a Flink-based application."
		r.MetaResource.ArgumentDocs["application_configuration.application_system_rollback_configuration.rollback_enabled"] = "- (Required) Whether system rollbacks are enabled for a Flink-based application. When enabled, the service automatically reverts the application to its previous running version if an update fails."
		// The block isn't late-initialized, so the spec of an existing
		// Application doesn't change. Fewer objects need a migration if upstream
		// adds the setting in another shape.
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, "application_configuration.application_system_rollback_configuration")
		// application_maintenance_configuration exists only in the upbound fork
		// too. AWS reports a default window for every Flink application, so the
		// block is not late-initialized.
		r.MetaResource.ArgumentDocs["application_maintenance_configuration"] = "- (Optional) Maintenance window configuration for a Flink-based application."
		r.MetaResource.ArgumentDocs["application_maintenance_configuration.application_maintenance_window_start_time"] = "- (Required) Start time, in UTC, of the daily eight-hour maintenance window, in HH:MM 24-hour format."
		r.MetaResource.ArgumentDocs["application_maintenance_configuration.application_maintenance_window_end_time"] = "- End time of the daily maintenance window."
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, "application_maintenance_configuration")
	})
}
