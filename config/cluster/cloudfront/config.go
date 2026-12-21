// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package cloudfront

import (
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/config/conversion"

	"github.com/upbound/provider-aws/v2/config/cluster/common"
)

// Configure adds configurations for the cloudfront group.
func Configure(p *config.Provider) { //nolint:gocyclo
	p.AddResourceConfigurator("aws_cloudfront_distribution", func(r *config.Resource) {
		r.UseAsync = true
		delete(r.References, "origin.domain_name")
		r.References["anycast_ip_list_id"] = config.Reference{
			TerraformName: "aws_cloudfront_anycast_ip_list",
		}
		// Temporary edit until example generation pipeline fix
		for i, exp := range r.MetaResource.Examples {
			if exp.Name == "s3_distribution" {
				r.MetaResource.Examples = append(r.MetaResource.Examples[:i], r.MetaResource.Examples[i+1:]...)
				break
			}
		}
	})

	// Setting the field as sensitive to be able to pass the content from a k8s secret
	p.AddResourceConfigurator("aws_cloudfront_function", func(r *config.Resource) {
		r.TerraformResource.Schema["code"].Sensitive = true
		// Resolve key_value_store_associations from KeyValueStore ARNs.
		r.References["key_value_store_associations"] = config.Reference{
			TerraformName: "aws_cloudfront_key_value_store",
			Extractor:     common.PathARNExtractor,
		}
	})

	// Setting the field as sensitive to be able to pass the content from a k8s secret
	p.AddResourceConfigurator("aws_cloudfront_public_key", func(r *config.Resource) {
		r.TerraformResource.Schema["encoded_key"].Sensitive = true
	})

	p.AddResourceConfigurator("aws_cloudfront_key_group", func(r *config.Resource) {
		r.References["items"] = config.Reference{
			TerraformName:     "aws_cloudfront_public_key",
			RefFieldName:      "ItemRefs",
			SelectorFieldName: "ItemSelector",
		}
	})

	p.AddResourceConfigurator("aws_cloudfront_realtime_log_config", func(r *config.Resource) {
		r.References["endpoint.kinesis_stream_config.stream_arn"] = config.Reference{
			TerraformName: "aws_kinesis_stream",
			Extractor:     common.PathTerraformIDExtractor,
		}
	})

	p.AddResourceConfigurator("aws_cloudfront_origin_request_policy", func(r *config.Resource) {
		// name is exposed in v1beta2 since the switch to IdentifierFromProvider,
		// but v1beta1 (the storage version) omits it. Preserve it through an
		// annotation when converting to v1beta1 so that it is not lost.
		for _, path := range []string{"spec.forProvider.name", "spec.initProvider.name", "status.atProvider.name"} {
			r.Conversions = append(r.Conversions,
				conversion.NewNewlyIntroducedFieldConversion("v1beta1", "v1beta2", path, conversion.FromAnnotation),
				conversion.NewNewlyIntroducedFieldConversion("v1beta2", "v1beta1", path, conversion.ToAnnotation))
		}
	})

	p.AddResourceConfigurator("aws_cloudfront_vpc_origin", func(r *config.Resource) {
		r.AddSingletonListConversion("vpc_origin_endpoint_config", "vpcOriginEndpointConfig")
		r.AddSingletonListConversion("vpc_origin_endpoint_config[*].origin_ssl_protocols", "vpcOriginEndpointConfig[*].originSslProtocols")
	})
}
