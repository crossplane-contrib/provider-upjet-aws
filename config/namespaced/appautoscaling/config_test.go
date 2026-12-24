// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package appautoscaling

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func tagsDiff() *terraform.InstanceDiff {
	return &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
		"tags.%":            {Old: "0", New: "1"},
		"tags.team":         {Old: "", New: "paas"},
		"tags_all.%":        {Old: "0", New: "1"},
		"tags_all.team":     {Old: "", New: "paas"},
		"max_capacity":      {Old: "10", New: "20"},
		"min_capacity":      {Old: "1", New: "2"},
		"suspended_state.#": {Old: "1", New: "1"},
	}}
}

func TestIgnoreTagsDiffWithoutARN(t *testing.T) {
	cases := map[string]struct {
		state    *terraform.InstanceState
		wantTags bool
	}{
		"ExistingWithoutARNDropsTagsDiff": {
			state: &terraform.InstanceState{ID: "service/c/s", Attributes: map[string]string{"arn": ""}},
		},
		"ExistingWithARNKeepsTagsDiff": {
			state:    &terraform.InstanceState{ID: "service/c/s", Attributes: map[string]string{"arn": "arn:aws:application-autoscaling:eu-west-1:123456789012:scalable-target/x"}},
			wantTags: true,
		},
		"NewTargetKeepsTagsDiff": {
			state:    nil,
			wantTags: true,
		},
		"EmptyStateKeepsTagsDiff": {
			state:    &terraform.InstanceState{},
			wantTags: true,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := ignoreTagsDiffWithoutARN(tagsDiff(), tc.state, nil)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			_, hasTags := got.Attributes["tags.team"]
			_, hasAll := got.Attributes["tags_all.%"]
			if hasTags != tc.wantTags || hasAll != tc.wantTags {
				t.Errorf("tags diff present = %v/%v, want %v", hasTags, hasAll, tc.wantTags)
			}
			// other attributes must never be touched
			if got.Attributes["max_capacity"] == nil || got.Attributes["min_capacity"] == nil {
				t.Errorf("non-tag attributes were removed")
			}
		})
	}
	if got, err := ignoreTagsDiffWithoutARN(nil, nil, nil); got != nil || err != nil {
		t.Errorf("nil diff must pass through, got %v, %v", got, err)
	}
}
