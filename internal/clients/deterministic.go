// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"
	"iter"
	"maps"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var implicitIdentityAttributes = map[string]bool{
	"account_id": true,
	"region":     true,
}

// HasDeterministicIdentity reports whether the Terraform resource identity of r
// is built only from configurable arguments.
func HasDeterministicIdentity(r *config.Resource) bool {
	if r == nil {
		return false
	}
	if fw, ok := r.TerraformPluginFrameworkResource.(resource.ResourceWithIdentity); ok {
		return hasDeterministicFrameworkIdentity(context.Background(), fw)
	}
	return hasDeterministicSDKIdentity(r.TerraformResource)
}

func hasDeterministicFrameworkIdentity(ctx context.Context, fw resource.ResourceWithIdentity) bool {
	var identity resource.IdentitySchemaResponse
	fw.IdentitySchema(ctx, resource.IdentitySchemaRequest{}, &identity)
	var s resource.SchemaResponse
	fw.Schema(ctx, resource.SchemaRequest{}, &s)
	if identity.Diagnostics.HasError() || s.Diagnostics.HasError() {
		return false
	}
	return onlyArguments(maps.Keys(identity.IdentitySchema.Attributes), func(name string) bool {
		a, ok := s.Schema.Attributes[name]
		return ok && !a.IsComputed()
	})
}

func hasDeterministicSDKIdentity(tr *schema.Resource) bool {
	if tr == nil || tr.Identity == nil || tr.Identity.SchemaFunc == nil {
		return false
	}
	return onlyArguments(maps.Keys(tr.Identity.SchemaFunc()), func(name string) bool {
		s, ok := tr.Schema[name]
		return ok && s != nil && !s.Computed
	})
}

func onlyArguments(identity iter.Seq[string], isArgument func(string) bool) bool {
	n := 0
	for name := range identity {
		n++
		if implicitIdentityAttributes[name] {
			continue
		}
		if name == "id" || !isArgument(name) {
			return false
		}
	}
	return n > 0
}
