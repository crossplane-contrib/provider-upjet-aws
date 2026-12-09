// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package diffutils

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func tagsDiff(extra map[string]*terraform.ResourceAttrDiff) *terraform.InstanceDiff {
	attrs := map[string]*terraform.ResourceAttrDiff{
		"tags.%":                   {Old: "0", New: "1"},
		"tags.crossplane-kind":     {Old: "", New: "scalabletarget"},
		"tags_all.%":               {Old: "0", New: "1"},
		"tags_all.crossplane-kind": {Old: "", New: "scalabletarget"},
	}
	for k, v := range extra {
		attrs[k] = v
	}
	return &terraform.InstanceDiff{Attributes: attrs}
}

func TestSuppressTagsDiffWithoutARN(t *testing.T) {
	noARN := &terraform.InstanceState{ID: "x", Attributes: map[string]string{"id": "x", "arn": ""}}
	missingARN := &terraform.InstanceState{ID: "x", Attributes: map[string]string{"id": "x"}}
	withARN := &terraform.InstanceState{ID: "x", Attributes: map[string]string{"id": "x", "arn": "arn:aws:application-autoscaling:us-east-1:123:scalable-target/abc"}}
	maxCap := &terraform.ResourceAttrDiff{Old: "1", New: "2"}
	tagsfoo := &terraform.ResourceAttrDiff{Old: "a", New: "b"}

	cases := map[string]struct {
		diff  *terraform.InstanceDiff
		state *terraform.InstanceState
		want  *terraform.InstanceDiff
	}{
		"NilStateCreate":   {diff: tagsDiff(nil), state: nil, want: tagsDiff(nil)},
		"EmptyStateCreate": {diff: tagsDiff(nil), state: &terraform.InstanceState{}, want: tagsDiff(nil)},
		"Destroy": {
			diff:  &terraform.InstanceDiff{Destroy: true, Attributes: tagsDiff(nil).Attributes},
			state: noARN,
			want:  &terraform.InstanceDiff{Destroy: true, Attributes: tagsDiff(nil).Attributes},
		},
		"NilDiff":            {diff: nil, state: noARN, want: nil},
		"ARNPresent":         {diff: tagsDiff(nil), state: withARN, want: tagsDiff(nil)},
		"NoARNTagsOnly":      {diff: tagsDiff(nil), state: noARN, want: &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{}}},
		"MissingARNTagsOnly": {diff: tagsDiff(nil), state: missingARN, want: &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{}}},
		"NoARNTagsAndMaxCapacity": {
			diff:  tagsDiff(map[string]*terraform.ResourceAttrDiff{"max_capacity": maxCap}),
			state: noARN,
			want:  &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{"max_capacity": maxCap}},
		},
		"NoARNTagsLikeKeyKept": {
			diff:  tagsDiff(map[string]*terraform.ResourceAttrDiff{"tagsfoo": tagsfoo, "tags_allfoo": tagsfoo}),
			state: noARN,
			want:  &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{"tagsfoo": tagsfoo, "tags_allfoo": tagsfoo}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := SuppressTagsDiffWithoutARN(tc.diff, tc.state, nil)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("SuppressTagsDiffWithoutARN(...): -want, +got:\n%s", diff)
			}
			if name == "NoARNTagsOnly" && !got.Empty() {
				t.Errorf("expected empty diff, got %v", got)
			}
		})
	}
}
