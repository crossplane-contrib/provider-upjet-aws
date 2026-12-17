// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package diffutils

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestSSMDocumentVersionDiffSkipsOtherChanges(t *testing.T) {
	existing := &terraform.InstanceState{ID: "doc", Attributes: map[string]string{"latest_version": "3"}}
	cases := map[string]struct {
		state            *terraform.InstanceState
		destroy, replace bool
		field            string
	}{
		"Create":   {state: &terraform.InstanceState{}, field: "content"},
		"Destroy":  {state: existing, field: "content", destroy: true},
		"Replace":  {state: existing, field: "content", replace: true},
		"TagsOnly": {state: existing, field: "tags.env"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			diff := terraform.NewInstanceDiff()
			diff.Destroy = tc.destroy
			diff.Attributes["default_version"] = &terraform.ResourceAttrDiff{NewComputed: true}
			diff.Attributes["latest_version"] = &terraform.ResourceAttrDiff{NewComputed: true}
			diff.Attributes[tc.field] = &terraform.ResourceAttrDiff{New: "v2", RequiresNew: tc.replace}
			want := snapshotAttributes(diff)
			got, err := SSMDocumentVersionDiff(diff, tc.state, nil)
			if err != nil {
				t.Fatal(err)
			}
			if delta := cmp.Diff(want, snapshotAttributes(got)); delta != "" {
				t.Errorf("unexpected diff changes (-want +got):\n%s", delta)
			}
		})
	}
}
