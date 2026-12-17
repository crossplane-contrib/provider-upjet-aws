// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

// Package secretversion reconciles Secrets Manager versions from Kubernetes Secrets.
package secretversion

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/controller"
	"github.com/crossplane/upjet/v2/pkg/terraform"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/xpprovider"
	"k8s.io/apimachinery/pkg/util/sets"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// NewConnector keeps Upjet's async reconciler and scopes the version update
// behavior to the input managed by this SecretVersion.
func NewConnector(kube client.Client, store *controller.OperationTrackerStore, setup terraform.SetupFn, cfg *config.Resource, opts ...controller.TerraformPluginSDKAsyncOption) managed.ExternalConnector {
	return managed.ExternalConnectorFn(func(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
		_, field := source(mg)
		c := controller.NewTerraformPluginSDKAsyncConnector(kube, store, setup, withVersionUpdates(cfg, field), opts...)
		ec, err := c.Connect(ctx, mg)
		if err != nil {
			return nil, err
		}
		policies := sets.New(mg.GetManagementPolicies()...)
		if policies.Has(xpv2.ManagementActionUpdate) && !policies.HasAny(xpv2.ManagementActionLateInitialize, xpv2.ManagementActionAll) {
			return &versionClient{ExternalClient: ec, kube: kube}, nil
		}
		return ec, nil
	})
}

// Crossplane normally persists the new external name on late initialization.
// When that action is disabled, persist just the annotation so a restart does
// not resume reconciliation against the previous version.
type versionClient struct {
	managed.ExternalClient
	kube client.Client
}

func (v *versionClient) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	previous := meta.GetExternalName(mg)
	obs, err := v.ExternalClient.Observe(ctx, mg)
	if err != nil || previous == meta.GetExternalName(mg) || previous == "" {
		return obs, err
	}
	before := mg.DeepCopyObject().(client.Object)
	meta.SetExternalName(before, previous)
	after := mg.DeepCopyObject().(client.Object)
	if err := v.kube.Patch(ctx, after, client.MergeFromWithOptions(before, client.MergeFromWithOptimisticLock{})); err != nil {
		return obs, fmt.Errorf("cannot record new secret version: %w", err)
	}
	mg.SetResourceVersion(after.GetResourceVersion())
	return obs, nil
}

func withVersionUpdates(cfg *config.Resource, field string) *config.Resource {
	if field == "" || cfg.TerraformResource.CreateWithoutTimeout == nil || cfg.TerraformResource.UpdateWithoutTimeout == nil {
		return cfg
	}
	// The SDK schema is shared by controllers. Never patch its handlers in place.
	local := *cfg
	r := *cfg.TerraformResource
	local.TerraformResource = &r
	if field == "secret_binary" {
		configureBinaryRead(&local)
	}
	local.TerraformCustomDiff = func(diff *tf.InstanceDiff, state *tf.InstanceState, _ *tf.ResourceConfig) (*tf.InstanceDiff, error) {
		if diff == nil || diff.Destroy || state == nil || state.Empty() {
			return diff, nil
		}
		// Terraform replaces a version on a value change. Only relax that
		// one field. Upjet must still refuse a change of parent secret.
		if a := diff.Attributes[field]; changedValue(a) {
			a.RequiresNew = false
		}
		return diff, nil
	}
	r.UpdateWithoutTimeout = func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		if !d.HasChange(field) {
			return cfg.TerraformResource.UpdateWithoutTimeout(ctx, d, meta)
		}
		// Upjet resolves a missing Secret or key to an empty string. The
		// SDK can report this as an in-place change and its create handler
		// would send PutSecretValue without either value field.
		if _, ok := d.GetOk(field); !ok {
			return diag.Errorf("cannot publish a secret version: %s is missing or empty", field)
		}
		// The SDK create handler calls PutSecretValue, waits for propagation
		// and records the new secretID|versionID for the next Observe. Never
		// run Delete on the previous version or copy AWS-assigned stages.
		if d.GetRawConfig().GetAttr("version_stages").IsNull() {
			if err := d.Set("version_stages", nil); err != nil {
				return diag.FromErr(err)
			}
		}
		d.MarkNewResource()
		return r.CreateWithoutTimeout(ctx, d, meta)
	}
	return &local
}

// Only allow a change between two known values of the same kind. Keep
// replacement protection for removals and switches between input types.
func changedValue(a *tf.ResourceAttrDiff) bool {
	return a != nil && !a.NewComputed && !a.NewRemoved && a.New != "" && a.Old != "" && a.New != a.Old
}

// Terraform's Base64EncodeOnce represents both the byte "a" and the literal
// bytes "YQ==" as "YQ==". Compare canonical base64 on both sides so a change
// in either direction is detected and line wrapping is ignored.
func configureBinaryRead(cfg *config.Resource) {
	cfg.TerraformConfigurationInjector = func(_ map[string]any, params map[string]any) error {
		input, _ := params["secret_binary"].(string)
		if input == "" {
			return nil
		}
		decoded, err := base64.StdEncoding.DecodeString(input)
		if err != nil {
			return nil // Leave invalid inputs to the provider's validation.
		}
		params["secret_binary"] = base64.StdEncoding.EncodeToString(decoded)
		return nil
	}

	read := cfg.TerraformResource.ReadWithoutTimeout
	cfg.TerraformResource.ReadWithoutTimeout = func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		diags := read(ctx, d, meta)
		if _, ok := d.GetOk("secret_binary"); !ok || d.Id() == "" || len(diags) != 0 {
			return diags
		}
		encoded, err := binaryVersionValue(ctx, d, meta.(*xpprovider.AWSClient))
		if err != nil {
			return diag.FromErr(err)
		}
		return diag.FromErr(d.Set("secret_binary", encoded))
	}
}

// A version's bytes are immutable. Upjet sets RawState after observation,
// so only a new version or a cold cache needs a second, version-pinned read.
// The regular Terraform read still refreshes stages and checks for deletion.
func binaryVersionValue(ctx context.Context, d *schema.ResourceData, aws *xpprovider.AWSClient) (string, error) {
	if state := d.GetRawState(); !state.IsNull() && state.IsKnown() {
		id, value := state.GetAttr("id"), state.GetAttr("secret_binary")
		if id.IsKnown() && !id.IsNull() && id.AsString() == d.Id() && value.IsKnown() && !value.IsNull() {
			return value.AsString(), nil
		}
	}
	id, version, ok := strings.Cut(d.Id(), "|")
	if !ok {
		return "", fmt.Errorf("cannot identify secret version for binary comparison")
	}
	value, err := aws.SecretsManagerClient(ctx).GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{SecretId: &id, VersionId: &version})
	if err != nil {
		return "", fmt.Errorf("cannot verify binary secret version: %w", err)
	}
	return base64.StdEncoding.EncodeToString(value.SecretBinary), nil
}
