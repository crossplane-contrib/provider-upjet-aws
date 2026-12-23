// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package diffutils

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// SuppressTagsDiffWithoutARN removes `tags` and `tags_all` changes from the
// diff of an existing resource whose state has no `arn`.
//
// Application Auto Scaling scalable targets registered before 2023-03-20 have
// no ARN, so they cannot be tagged and terraform-provider-aws never reads tags
// for them: refreshed state always has empty tags while the desired tags stay
// in spec, which produces a perpetual tags-only diff and an update loop. See
// the aws_appautoscaling_target registry docs note on such targets and
// https://github.com/hashicorp/terraform-provider-aws/issues/31180 and
// https://github.com/hashicorp/terraform-provider-aws/issues/31839.
// Creates and destroys are left untouched so new targets are still tagged.
func SuppressTagsDiffWithoutARN(diff *terraform.InstanceDiff, state *terraform.InstanceState, _ *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if state == nil || state.Empty() {
		return diff, nil
	}
	if diff == nil || diff.Empty() || diff.Destroy || diff.Attributes == nil {
		return diff, nil
	}
	if state.Attributes["arn"] != "" {
		return diff, nil
	}
	for k := range diff.Attributes {
		if isTagsKey(k, "tags") || isTagsKey(k, "tags_all") {
			delete(diff.Attributes, k)
		}
	}
	return diff, nil
}

func isTagsKey(k, attr string) bool {
	return k == attr || strings.HasPrefix(k, attr+".")
}
