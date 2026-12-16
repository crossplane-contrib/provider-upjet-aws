// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package diffutils

import (
	"cmp"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// SSMDocumentVersionDiff keeps the version inputs available to the Terraform
// provider's update function. Its CustomizeDiff marks both versions computed
// on content changes, so the SDK would otherwise return empty strings.
func SSMDocumentVersionDiff(diff *terraform.InstanceDiff, state *terraform.InstanceState, _ *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if isNonUpdateDiff(diff, state) || state.Empty() || diff.RequiresNew() || diff.Attributes["content"] == nil {
		return diff, nil
	}

	// UpdateDocument reads default_version, but SSM only accepts the latest
	// version, which may differ from the default on an adopted document.
	if v := diff.Attributes["default_version"]; v != nil && v.NewComputed {
		v.NewComputed = false
		v.New = cmp.Or(state.Attributes["latest_version"], "$LATEST")
	}
	// On DuplicateDocumentContent the provider needs the observed numeric
	// latest_version for UpdateDocumentDefaultVersion.
	if v := diff.Attributes["latest_version"]; v != nil && v.NewComputed {
		delete(diff.Attributes, "latest_version")
	}
	return diff, nil
}
