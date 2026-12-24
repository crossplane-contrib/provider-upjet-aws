// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package appautoscaling

import (
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// Configure adds configurations for the appautoscaling group.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("aws_appautoscaling_target", func(r *config.Resource) {
		r.TerraformCustomDiff = ignoreTagsDiffWithoutARN
	})
}

// ignoreTagsDiffWithoutARN drops the tags and tags_all diff of an existing
// scalable target that has no ARN. Tags are read and written through the ARN,
// and DescribeScalableTargets returns none for targets registered before AWS
// started returning ScalableTargetARN. Without an ARN the observed tags stay
// empty, so the desired tags would show as a diff on every reconcile and
// trigger an Update that cannot change anything, in a tight requeue loop.
func ignoreTagsDiffWithoutARN(diff *terraform.InstanceDiff, state *terraform.InstanceState, _ *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if diff == nil || diff.Destroy || diff.Attributes == nil {
		return diff, nil
	}
	// New targets (no state yet) are created with their tags as usual.
	if state == nil || state.ID == "" || state.Attributes["arn"] != "" {
		return diff, nil
	}
	for k := range diff.Attributes {
		if strings.HasPrefix(k, "tags.") || strings.HasPrefix(k, "tags_all.") {
			delete(diff.Attributes, k)
		}
	}
	return diff, nil
}
