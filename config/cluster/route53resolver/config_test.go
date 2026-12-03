// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package route53resolver

import (
	"sort"
	"testing"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/xpprovider"
)

const emptyProviderSchema = `{"format_version":"1.0","provider_schemas":{"registry.terraform.io/hashicorp/aws":{"resource_schemas":{}}}}`

// TestEndpointCustomDiff computes the diff of an existing Resolver endpoint
// with the Terraform AWS provider's schema and the custom diff configured for
// aws_route53_resolver_endpoint, like upjet's external client, and checks
// which ip_address elements the endpoint's update would associate and
// disassociate.
func TestEndpointCustomDiff(t *testing.T) {
	sp, err := xpprovider.GetProviderSchema(t.Context())
	if err != nil {
		t.Fatalf("GetProviderSchema: %v", err)
	}
	r := &config.Resource{TerraformResource: sp.ResourcesMap["aws_route53_resolver_endpoint"]}
	p := config.NewProvider([]byte(emptyProviderSchema), "aws", "github.com/upbound/provider-aws/v2", nil)
	p.Resources["aws_route53_resolver_endpoint"] = r
	Configure(p)
	p.ConfigureResources()

	observation := endpointParams([]any{
		map[string]any{"subnet_id": "subnet-a", "ip": "10.0.1.10", "ip_id": "rni-a", "ipv6": ""},
		map[string]any{"subnet_id": "subnet-b", "ip": "10.0.2.10", "ip_id": "rni-b", "ipv6": ""},
	})
	observation["id"] = "rslvr-out-example"

	type args struct {
		ipAddress []any
	}
	type want struct {
		associate    []string
		disassociate []string
	}
	cases := map[string]struct {
		reason string
		args   args
		want   want
	}{
		"SubnetOnly": {
			reason: "Elements with only a subnet that match the assigned addresses must not be updated.",
			args: args{ipAddress: []any{
				map[string]any{"subnet_id": "subnet-a"},
				map[string]any{"subnet_id": "subnet-b"},
			}},
			want: want{associate: []string{}, disassociate: []string{}},
		},
		"ExplicitIP": {
			reason: "Elements with the assigned addresses must not be updated.",
			args: args{ipAddress: []any{
				map[string]any{"subnet_id": "subnet-a", "ip": "10.0.1.10"},
				map[string]any{"subnet_id": "subnet-b", "ip": "10.0.2.10"},
			}},
			want: want{associate: []string{}, disassociate: []string{}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			state, cfg := upjetDiffInputs(t, r.TerraformResource, observation, endpointParams(tc.args.ipAddress))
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
			d, err := schema.InternalMap(r.TerraformResource.SchemaMap()).Data(state, diff)
			if err != nil {
				t.Fatalf("\n%s\nData(...): unexpected error: %v", tc.reason, err)
			}
			// The endpoint's update associates n - o and disassociates o - n.
			o, n := d.GetChange("ip_address")
			got := want{
				associate:    subnetIDs(n.(*schema.Set).Difference(o.(*schema.Set))),
				disassociate: subnetIDs(o.(*schema.Set).Difference(n.(*schema.Set))),
			}
			if diff := cmp.Diff(tc.want, got, cmp.AllowUnexported(want{})); diff != "" {
				t.Errorf("\n%s\nip_address update: -want, +got:\n%s", tc.reason, diff)
			}
		})
	}
}

// endpointParams returns the parameters of an endpoint with the given
// ip_address elements.
func endpointParams(ipAddress []any) map[string]any {
	return map[string]any{
		"region":             "us-west-1",
		"name":               "example",
		"direction":          "OUTBOUND",
		"security_group_ids": []any{"sg-1"},
		"ip_address":         ipAddress,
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

// subnetIDs returns the sorted subnet IDs of the given ip_address elements.
func subnetIDs(s *schema.Set) []string {
	ids := make([]string, 0, s.Len())
	for _, v := range s.List() {
		ids = append(ids, v.(map[string]any)["subnet_id"].(string))
	}
	sort.Strings(ids)
	return ids
}
