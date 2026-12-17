// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package config

import (
	"maps"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/xpprovider"

	"github.com/upbound/provider-aws/v2/config/cluster"
	"github.com/upbound/provider-aws/v2/config/namespaced"
)

func TestSSMDocumentVersionDiff(t *testing.T) {
	const emptyProviderSchema = `{"format_version":"1.0","provider_schemas":{"registry.terraform.io/hashicorp/aws":{"resource_schemas":{}}}}`
	sp, err := xpprovider.GetProviderSchema(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Run the registered configurators for each scope with only the Document resource.
	for _, scope := range []string{"cluster", "namespaced"} {
		t.Run(scope, func(t *testing.T) {
			r := &ujconfig.Resource{TerraformResource: sp.ResourcesMap["aws_ssm_document"]}
			p := ujconfig.NewProvider([]byte(emptyProviderSchema), "aws", "github.com/upbound/provider-aws/v2", nil)
			p.Resources["aws_ssm_document"] = r
			if scope == "cluster" {
				for _, configure := range cluster.ProviderConfiguration {
					configure(p)
				}
			} else {
				for _, configure := range namespaced.ProviderConfiguration {
					configure(p)
				}
			}
			p.ConfigureResources()
			if r.TerraformCustomDiff == nil {
				t.Fatal("aws_ssm_document has no custom diff")
			}
			testSSMDocumentUpdate(t, r)
		})
	}
}

func testSSMDocumentUpdate(t *testing.T, r *ujconfig.Resource) {
	const newContent = `{"schemaVersion":"2.2","description":"v2"}`
	base := map[string]any{
		"name":            "example-doc",
		"region":          "us-east-1",
		"document_type":   "Command",
		"document_format": "JSON",
		"content":         `{"schemaVersion":"2.2","description":"v1"}`,
	}
	type args struct {
		latest string
		field  string
		value  any
	}
	type want struct {
		Changed                 bool
		UpdateVersion           string
		DuplicateContentVersion string
	}
	// Without a content change, Terraform still uses the observed default
	// even if the latest version is newer. Keep that behavior explicit.
	unchangedVersions := want{Changed: true, UpdateVersion: "1", DuplicateContentVersion: "3"}
	cases := map[string]struct {
		args args
		want want
	}{
		"FirstUpdate": {
			args: args{latest: "1", field: "content", value: newContent},
			want: want{Changed: true, UpdateVersion: "$LATEST", DuplicateContentVersion: "1"},
		},
		"DefaultBehindLatest": {
			args: args{latest: "3", field: "content", value: newContent},
			want: want{Changed: true, UpdateVersion: "$LATEST", DuplicateContentVersion: "3"},
		},
		"MissingLatest": {
			args: args{field: "content", value: newContent},
			want: want{Changed: true, UpdateVersion: "$LATEST"},
		},
		"TargetTypeOnly": {
			args: args{latest: "3", field: "target_type", value: "/AWS::EC2::Instance"},
			want: unchangedVersions,
		},
		"VersionNameOnly": {
			args: args{latest: "3", field: "version_name", value: "release-2"},
			want: unchangedVersions,
		},
		"DocumentFormatOnly": {
			args: args{latest: "3", field: "document_format", value: "YAML"},
			want: unchangedVersions,
		},
		"AttachmentsSourceOnly": {
			args: args{latest: "3", field: "attachments_source", value: []any{
				map[string]any{"key": "SourceUrl", "values": []any{"s3://example/script.zip"}},
			}},
			want: unchangedVersions,
		},
	}
	res := r.TerraformResource
	sm := schema.InternalMap(res.SchemaMap())
	block := res.CoreConfigSchema()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			params := maps.Clone(base)
			params[tc.args.field] = tc.args.value
			observed := maps.Clone(base)
			observed["id"] = base["name"]
			observed["default_version"] = "1"
			if tc.args.latest != "" {
				observed["latest_version"] = tc.args.latest
			}
			rawConfig, err := schema.JSONMapToStateValue(params, block)
			if err != nil {
				t.Fatal(err)
			}
			rawState, err := schema.JSONMapToStateValue(observed, block)
			if err != nil {
				t.Fatal(err)
			}
			state, err := res.ShimInstanceStateFromValue(rawState)
			if err != nil {
				t.Fatal(err)
			}
			state.RawConfig, state.RawState, state.RawPlan = rawConfig, rawState, rawState
			cfg := terraform.NewResourceConfigRaw(params)
			diff, err := sm.Diff(t.Context(), state, cfg, res.CustomizeDiff, &xpprovider.AWSClient{}, false)
			if err != nil {
				t.Fatal(err)
			}
			diff, err = r.TerraformCustomDiff(diff, state, cfg)
			if err != nil {
				t.Fatal(err)
			}
			data, err := sm.Data(state, diff)
			if err != nil {
				t.Fatal(err)
			}
			got := want{
				Changed:                 data.HasChange(tc.args.field),
				UpdateVersion:           data.Get("default_version").(string),
				DuplicateContentVersion: data.Get("latest_version").(string),
			}
			if delta := cmp.Diff(tc.want, got); delta != "" {
				t.Errorf("SSM document update (-want +got):\n%s", delta)
			}
		})
	}
}
