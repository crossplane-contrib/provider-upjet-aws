// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package lakeformation

import (
	"testing"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/xpprovider"
)

const emptyProviderSchema = `{"format_version":"1.0","provider_schemas":{"registry.terraform.io/hashicorp/aws":{"resource_schemas":{}}}}`

// TestResourceLFTagsCustomDiff computes the diff of an existing
// aws_lakeformation_resource_lf_tags with the Terraform AWS provider's schema
// and the custom diff configured for it, like upjet's external client.
func TestResourceLFTagsCustomDiff(t *testing.T) {
	sp, err := xpprovider.GetProviderSchema(t.Context())
	if err != nil {
		t.Fatalf("GetProviderSchema: %v", err)
	}
	res := sp.ResourcesMap["aws_lakeformation_resource_lf_tags"]
	// The provider resolves the schema lazily; upjet reads Schema directly.
	res.Schema = res.SchemaMap()
	r := &config.Resource{
		TerraformResource: res,
		References:        config.References{},
	}
	p := config.NewProvider([]byte(emptyProviderSchema), "aws", "github.com/upbound/provider-aws/v2", nil)
	p.Resources["aws_lakeformation_resource_lf_tags"] = r
	Configure(p)
	p.ConfigureResources()

	observation := map[string]any{
		"id":         "1",
		"region":     "us-west-1",
		"catalog_id": "123456789012",
		"database": []any{
			map[string]any{"catalog_id": "123456789012", "name": "example"},
		},
		"lf_tag": []any{
			map[string]any{"catalog_id": "123456789012", "key": "module", "value": "orders"},
		},
	}

	type args struct {
		lfTag map[string]any
	}
	type want struct {
		changed     bool
		requiresNew bool
	}
	cases := map[string]struct {
		reason string
		args   args
		want   want
	}{
		"CatalogIDUnset": {
			reason: "An lf_tag element that leaves catalog_id to the API must not be replaced.",
			args:   args{lfTag: map[string]any{"key": "module", "value": "orders"}},
			want:   want{},
		},
		"CatalogIDSet": {
			reason: "An lf_tag element with the assigned catalog_id must not be replaced.",
			args:   args{lfTag: map[string]any{"catalog_id": "123456789012", "key": "module", "value": "orders"}},
			want:   want{},
		},
		"ValueChanged": {
			reason: "A changed value must still replace the element.",
			args:   args{lfTag: map[string]any{"key": "module", "value": "sales"}},
			want:   want{changed: true, requiresNew: true},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			state, cfg := upjetDiffInputs(t, r.TerraformResource, observation, resourceLFTagsParams(tc.args.lfTag))
			// The provider's CustomizeDiff interceptors need a client.
			// Computing a diff makes no AWS API calls.
			diff, err := schema.InternalMap(r.TerraformResource.SchemaMap()).Diff(t.Context(), state, cfg, r.TerraformResource.CustomizeDiff, &xpprovider.AWSClient{}, false)
			if err != nil {
				t.Fatalf("\n%s\nDiff(...): unexpected error: %v", tc.reason, err)
			}
			diff, err = r.TerraformCustomDiff(diff, state, cfg)
			if err != nil {
				t.Fatalf("\n%s\nTerraformCustomDiff(...): unexpected error: %v", tc.reason, err)
			}
			got := want{
				changed:     diff != nil && !diff.Empty(),
				requiresNew: diff != nil && diff.RequiresNew(),
			}
			if diff := cmp.Diff(tc.want, got, cmp.AllowUnexported(want{})); diff != "" {
				t.Errorf("\n%s\ndiff: -want, +got:\n%s", tc.reason, diff)
			}
		})
	}
}

// resourceLFTagsParams returns the parameters of a resource with the given
// lf_tag element.
func resourceLFTagsParams(lfTag map[string]any) map[string]any {
	return map[string]any{
		"region":     "us-west-1",
		"catalog_id": "123456789012",
		"database": []any{
			map[string]any{"catalog_id": "123456789012", "name": "example"},
		},
		"lf_tag": []any{lfTag},
	}
}

// upjetDiffInputs returns the state and the config upjet's external client
// passes to the diff: the state is reconstructed from the observation and
// carries the raw values the provider's CustomizeDiff functions read.
func upjetDiffInputs(t *testing.T, res *schema.Resource, observation, params map[string]any) (*terraform.InstanceState, *terraform.ResourceConfig) {
	t.Helper()
	block := res.CoreConfigSchema()
	rawConfig, err := schema.JSONMapToStateValue(params, block)
	if err != nil {
		t.Fatalf("JSONMapToStateValue(params): %v", err)
	}
	stateValue, err := schema.JSONMapToStateValue(observation, block)
	if err != nil {
		t.Fatalf("JSONMapToStateValue(observation): %v", err)
	}
	s, err := res.ShimInstanceStateFromValue(stateValue)
	if err != nil {
		t.Fatalf("ShimInstanceStateFromValue: %v", err)
	}
	s.RawPlan = stateValue
	s.RawState = stateValue
	s.RawConfig = rawConfig
	return s, terraform.NewResourceConfigRaw(params)
}
