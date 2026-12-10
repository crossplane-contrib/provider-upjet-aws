// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package redshift

import (
	"encoding/json"
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	awspolicy "github.com/hashicorp/awspolicyequivalence"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/pkg/errors"

	"github.com/upbound/provider-aws/v2/config/cluster/common"
)

// Configure adds configurations for the redshift group.
func Configure(p *config.Provider) { //nolint:gocyclo
	p.AddResourceConfigurator("aws_redshift_cluster", func(r *config.Resource) {
		r.UseAsync = true
		r.Version = "v1beta2"
		r.SetCRDStorageVersion("v1beta1")
		r.ControllerReconcileVersion = "v1beta1" //nolint:staticcheck // still handling the deprecated behavior until rollout
	})
	p.AddResourceConfigurator("aws_redshift_resource_policy", func(r *config.Resource) {
		// The resource policy is used to authorize zero-ETL integrations into a
		// target Redshift data warehouse. The target can be a Redshift
		// Serverless namespace, whose ARN lives in the status, so reference it
		// instead of the auto-injected provisioned cluster reference.
		r.References["resource_arn"] = config.Reference{
			TerraformName: "aws_redshiftserverless_namespace",
			Extractor:     common.PathARNExtractor,
		}
		r.TerraformCustomDiff = resourcePolicyCustomDiff
	})
}

// resourcePolicyCustomDiff removes the policy from the diff when the observed
// and the desired policies differ only in statements whose Resource is the ARN
// the policy is attached to. Redshift stores a statement submitted without a
// Resource with that ARN filled in, so without this the observed policy never
// matches the desired one and the policy is updated on every reconcile.
func resourcePolicyCustomDiff(diff *terraform.InstanceDiff, state *terraform.InstanceState, _ *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if diff == nil || state == nil {
		return diff, nil
	}
	policy := diff.Attributes["policy"]
	resourceARN := state.Attributes["resource_arn"]
	if policy == nil || policy.Old == "" || policy.New == "" || resourceARN == "" {
		return diff, nil
	}

	equivalent, err := equivalentWithoutAttachedResource(policy.Old, policy.New, resourceARN)
	if err != nil {
		return nil, err
	}
	if equivalent {
		delete(diff.Attributes, "policy")
	}
	return diff, nil
}

// equivalentWithoutAttachedResource reports whether the observed and the
// desired policies are equivalent once the Resource of every statement that is
// the given ARN is removed from both.
func equivalentWithoutAttachedResource(observed, desired, resourceARN string) (bool, error) {
	o, err := removeAttachedResource(observed, resourceARN)
	if err != nil {
		return false, errors.Wrap(err, "failed to normalize the observed resource policy")
	}
	d, err := removeAttachedResource(desired, resourceARN)
	if err != nil {
		return false, errors.Wrap(err, "failed to normalize the desired resource policy")
	}
	equivalent, err := awspolicy.PoliciesAreEquivalent(o, d)
	return equivalent, errors.Wrap(err, "failed to compare the observed and the desired resource policies")
}

// removeAttachedResource removes the Resource of every policy statement whose
// Resource is the given ARN.
func removeAttachedResource(policy, resourceARN string) (string, error) {
	var doc map[string]any
	d := json.NewDecoder(strings.NewReader(policy))
	d.UseNumber()
	if err := d.Decode(&doc); err != nil {
		return "", err
	}
	statements, ok := doc["Statement"].([]any)
	if !ok {
		statements = []any{doc["Statement"]}
	}
	for _, s := range statements {
		if statement, ok := s.(map[string]any); ok && isAttachedResource(statement["Resource"], resourceARN) {
			delete(statement, "Resource")
		}
	}
	out, err := json.Marshal(doc)
	return string(out), err
}

// isAttachedResource reports whether a statement Resource, a string or a list
// with a single string, is the given ARN.
func isAttachedResource(resource any, resourceARN string) bool {
	if l, ok := resource.([]any); ok && len(l) == 1 {
		resource = l[0]
	}
	s, ok := resource.(string)
	return ok && s == resourceARN
}
