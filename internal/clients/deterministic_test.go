// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"
	"testing"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type stubFrameworkResource struct {
	s fwschema.Schema
}

func (r stubFrameworkResource) Metadata(_ context.Context, _ resource.MetadataRequest, _ *resource.MetadataResponse) {
}

func (r stubFrameworkResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = r.s
}

func (r stubFrameworkResource) Create(_ context.Context, _ resource.CreateRequest, _ *resource.CreateResponse) {
}

func (r stubFrameworkResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
}

func (r stubFrameworkResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
}

func (r stubFrameworkResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

type stubFrameworkIdentityResource struct {
	stubFrameworkResource
	identity    identityschema.Schema
	schemaErr   bool
	identityErr bool
}

func (r stubFrameworkIdentityResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = r.s
	if r.schemaErr {
		resp.Diagnostics.AddError("schema error", "failed to build schema")
	}
}

func (r stubFrameworkIdentityResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = r.identity
	if r.identityErr {
		resp.Diagnostics.AddError("identity error", "failed to build identity schema")
	}
}

func TestHasDeterministicIdentity(t *testing.T) {
	cases := map[string]struct {
		res  *config.Resource
		want bool
	}{
		"NilResource": {
			res:  nil,
			want: false,
		},
		"EmptyResource": {
			res:  &config.Resource{},
			want: false,
		},
		"SDKNoIdentity": {
			res: &config.Resource{
				TerraformResource: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"bucket": {Type: schema.TypeString, Required: true},
					},
				},
			},
			want: false,
		},
		"SDKNilIdentitySchemaFunc": {
			res: &config.Resource{
				TerraformResource: &schema.Resource{
					Schema:   map[string]*schema.Schema{},
					Identity: &schema.ResourceIdentity{},
				},
			},
			want: false,
		},
		"SDKEmptyIdentity": {
			res: &config.Resource{
				TerraformResource: &schema.Resource{
					Schema: map[string]*schema.Schema{},
					Identity: &schema.ResourceIdentity{
						SchemaFunc: func() map[string]*schema.Schema {
							return map[string]*schema.Schema{}
						},
					},
				},
			},
			want: false,
		},
		"SDKIdentityFromArguments": {
			res: &config.Resource{
				TerraformResource: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"account_id": {Type: schema.TypeString, Computed: true},
						"region":     {Type: schema.TypeString, Optional: true, Computed: true},
						"bucket":     {Type: schema.TypeString, Required: true},
					},
					Identity: &schema.ResourceIdentity{
						SchemaFunc: func() map[string]*schema.Schema {
							return map[string]*schema.Schema{
								"account_id": {Type: schema.TypeString, OptionalForImport: true},
								"region":     {Type: schema.TypeString, OptionalForImport: true},
								"bucket":     {Type: schema.TypeString, RequiredForImport: true},
							}
						},
					},
				},
			},
			want: true,
		},
		"SDKIdentityWithID": {
			res: &config.Resource{
				TerraformResource: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"account_id": {Type: schema.TypeString, Computed: true},
						"region":     {Type: schema.TypeString, Optional: true, Computed: true},
						"id":         {Type: schema.TypeString, Computed: true},
					},
					Identity: &schema.ResourceIdentity{
						SchemaFunc: func() map[string]*schema.Schema {
							return map[string]*schema.Schema{
								"account_id": {Type: schema.TypeString, OptionalForImport: true},
								"region":     {Type: schema.TypeString, OptionalForImport: true},
								"id":         {Type: schema.TypeString, RequiredForImport: true},
							}
						},
					},
				},
			},
			want: false,
		},
		"SDKIdentityWithComputedARN": {
			res: &config.Resource{
				TerraformResource: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"arn":  {Type: schema.TypeString, Computed: true},
						"name": {Type: schema.TypeString, Required: true},
					},
					Identity: &schema.ResourceIdentity{
						SchemaFunc: func() map[string]*schema.Schema {
							return map[string]*schema.Schema{
								"arn": {Type: schema.TypeString, RequiredForImport: true},
							}
						},
					},
				},
			},
			want: false,
		},
		"SDKIdentityWithOptionalComputedAttr": {
			res: &config.Resource{
				TerraformResource: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name_prefix": {Type: schema.TypeString, Optional: true, Computed: true},
					},
					Identity: &schema.ResourceIdentity{
						SchemaFunc: func() map[string]*schema.Schema {
							return map[string]*schema.Schema{
								"name_prefix": {Type: schema.TypeString, RequiredForImport: true},
							}
						},
					},
				},
			},
			want: false,
		},
		"SDKIdentityWithMissingSchemaAttr": {
			res: &config.Resource{
				TerraformResource: &schema.Resource{
					Schema: map[string]*schema.Schema{},
					Identity: &schema.ResourceIdentity{
						SchemaFunc: func() map[string]*schema.Schema {
							return map[string]*schema.Schema{
								"missing": {Type: schema.TypeString, RequiredForImport: true},
							}
						},
					},
				},
			},
			want: false,
		},
		"SDKSingletonIdentity": {
			res: &config.Resource{
				TerraformResource: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"region": {Type: schema.TypeString, Optional: true, Computed: true},
					},
					Identity: &schema.ResourceIdentity{
						SchemaFunc: func() map[string]*schema.Schema {
							return map[string]*schema.Schema{
								"account_id": {Type: schema.TypeString, OptionalForImport: true},
								"region":     {Type: schema.TypeString, OptionalForImport: true},
							}
						},
					},
				},
			},
			want: true,
		},
		"FrameworkNoIdentity": {
			res: &config.Resource{
				TerraformPluginFrameworkResource: stubFrameworkResource{
					s: fwschema.Schema{
						Attributes: map[string]fwschema.Attribute{
							"name": fwschema.StringAttribute{Required: true},
						},
					},
				},
			},
			want: false,
		},
		"FrameworkIdentityFromArguments": {
			res: &config.Resource{
				TerraformPluginFrameworkResource: stubFrameworkIdentityResource{
					stubFrameworkResource: stubFrameworkResource{
						s: fwschema.Schema{
							Attributes: map[string]fwschema.Attribute{
								"account_id": fwschema.StringAttribute{Computed: true},
								"region":     fwschema.StringAttribute{Optional: true, Computed: true},
								"name":       fwschema.StringAttribute{Required: true},
							},
						},
					},
					identity: identityschema.Schema{
						Attributes: map[string]identityschema.Attribute{
							"account_id": identityschema.StringAttribute{OptionalForImport: true},
							"region":     identityschema.StringAttribute{OptionalForImport: true},
							"name":       identityschema.StringAttribute{RequiredForImport: true},
						},
					},
				},
			},
			want: true,
		},
		"FrameworkIdentityWithComputedARN": {
			res: &config.Resource{
				TerraformPluginFrameworkResource: stubFrameworkIdentityResource{
					stubFrameworkResource: stubFrameworkResource{
						s: fwschema.Schema{
							Attributes: map[string]fwschema.Attribute{
								"arn": fwschema.StringAttribute{Computed: true},
							},
						},
					},
					identity: identityschema.Schema{
						Attributes: map[string]identityschema.Attribute{
							"arn": identityschema.StringAttribute{RequiredForImport: true},
						},
					},
				},
			},
			want: false,
		},
		"FrameworkIdentityWithID": {
			res: &config.Resource{
				TerraformPluginFrameworkResource: stubFrameworkIdentityResource{
					stubFrameworkResource: stubFrameworkResource{
						s: fwschema.Schema{
							Attributes: map[string]fwschema.Attribute{
								"id": fwschema.StringAttribute{Computed: true},
							},
						},
					},
					identity: identityschema.Schema{
						Attributes: map[string]identityschema.Attribute{
							"account_id": identityschema.StringAttribute{OptionalForImport: true},
							"id":         identityschema.StringAttribute{RequiredForImport: true},
						},
					},
				},
			},
			want: false,
		},
		"FrameworkSingletonIdentity": {
			res: &config.Resource{
				TerraformPluginFrameworkResource: stubFrameworkIdentityResource{
					stubFrameworkResource: stubFrameworkResource{
						s: fwschema.Schema{
							Attributes: map[string]fwschema.Attribute{},
						},
					},
					identity: identityschema.Schema{
						Attributes: map[string]identityschema.Attribute{
							"account_id": identityschema.StringAttribute{OptionalForImport: true},
							"region":     identityschema.StringAttribute{OptionalForImport: true},
						},
					},
				},
			},
			want: true,
		},
		"FrameworkEmptyIdentity": {
			res: &config.Resource{
				TerraformPluginFrameworkResource: stubFrameworkIdentityResource{
					stubFrameworkResource: stubFrameworkResource{
						s: fwschema.Schema{
							Attributes: map[string]fwschema.Attribute{},
						},
					},
					identity: identityschema.Schema{
						Attributes: map[string]identityschema.Attribute{},
					},
				},
			},
			want: false,
		},
		"FrameworkIdentityDiagnosticsError": {
			res: &config.Resource{
				TerraformPluginFrameworkResource: stubFrameworkIdentityResource{
					stubFrameworkResource: stubFrameworkResource{
						s: fwschema.Schema{
							Attributes: map[string]fwschema.Attribute{
								"name": fwschema.StringAttribute{Required: true},
							},
						},
					},
					identity: identityschema.Schema{
						Attributes: map[string]identityschema.Attribute{
							"name": identityschema.StringAttribute{RequiredForImport: true},
						},
					},
					identityErr: true,
				},
			},
			want: false,
		},
		"FrameworkSchemaDiagnosticsError": {
			res: &config.Resource{
				TerraformPluginFrameworkResource: stubFrameworkIdentityResource{
					stubFrameworkResource: stubFrameworkResource{
						s: fwschema.Schema{
							Attributes: map[string]fwschema.Attribute{
								"name": fwschema.StringAttribute{Required: true},
							},
						},
					},
					identity: identityschema.Schema{
						Attributes: map[string]identityschema.Attribute{
							"name": identityschema.StringAttribute{RequiredForImport: true},
						},
					},
					schemaErr: true,
				},
			},
			want: false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := HasDeterministicIdentity(tc.res)
			if got != tc.want {
				t.Errorf("HasDeterministicIdentity() = %v, want %v", got, tc.want)
			}
		})
	}
}
