// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package config

import (
	"context"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/xpprovider"
)

// At runtime the registry metadata is not parsed: every resource gets an
// empty one, e.g. aws_apigatewayv2_deployment, whose configurator edits
// its first example for code generation. That configurator still runs
// to its end without examples: triggers is removed, api_id referenced.
func TestRuntimeWithoutMetadata(t *testing.T) {
	ctx := context.Background()
	fw, sdk, err := xpprovider.GetProvider(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for scope, get := range map[string]func(context.Context, fwprovider.Provider, *schema.Provider, bool, bool) (*ujconfig.Provider, error){
		"cluster":    GetProvider,
		"namespaced": GetProviderNamespaced,
	} {
		p, err := get(ctx, fw, sdk, false, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Resources) == 0 {
			t.Errorf("%s: got no resources", scope)
		}
		d, ok := p.Resources["aws_apigatewayv2_deployment"]
		if !ok {
			t.Fatalf("%s: aws_apigatewayv2_deployment not configured", scope)
		}
		if _, ok := d.TerraformResource.Schema["triggers"]; ok {
			t.Errorf("%s aws_apigatewayv2_deployment: triggers in schema, want removed", scope)
		}
		if d.References["api_id"].TerraformName != "aws_apigatewayv2_api" {
			t.Errorf("%s aws_apigatewayv2_deployment: api_id reference %+v, want aws_apigatewayv2_api", scope, d.References["api_id"])
		}
		// Configurators may still write docs, e.g. aws_iam_role's
		// assume_role_policy. Examples come from the metadata file only.
		for name, r := range p.Resources {
			if m := r.MetaResource; m == nil || len(m.Examples) != 0 {
				t.Errorf("%s %s: got metadata %+v, want no examples", scope, name, m)
			}
		}
	}
}
