// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package ec2

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestManagedPrefixListCustomDiff(t *testing.T) {
	entryCount := &terraform.ResourceAttrDiff{Old: "0", New: "1"}
	entryCIDR := &terraform.ResourceAttrDiff{New: "192.0.2.1/32"}
	entryDescription := &terraform.ResourceAttrDiff{}
	maxEntries := &terraform.ResourceAttrDiff{Old: "1", New: "2"}

	type args struct {
		diff *terraform.InstanceDiff
	}
	type want struct {
		diff       bool
		attributes map[string]*terraform.ResourceAttrDiff
	}
	cases := map[string]struct {
		reason string
		args   args
		want   want
	}{
		"EntryChange": {
			reason: "The version that the provider marks unknown for an entry change must be removed from the diff.",
			args: args{
				diff: &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
					"entry.#":                      entryCount,
					"entry.1990400537.cidr":        entryCIDR,
					"entry.1990400537.description": entryDescription,
					"version":                      {Old: "7", NewComputed: true},
				}},
			},
			want: want{
				diff: true,
				attributes: map[string]*terraform.ResourceAttrDiff{
					"entry.#":                      entryCount,
					"entry.1990400537.cidr":        entryCIDR,
					"entry.1990400537.description": entryDescription,
				},
			},
		},
		"NoVersion": {
			reason: "A diff without the version must be kept as it is.",
			args: args{
				diff: &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
					"max_entries": maxEntries,
				}},
			},
			want: want{
				diff: true,
				attributes: map[string]*terraform.ResourceAttrDiff{
					"max_entries": maxEntries,
				},
			},
		},
		"NoAttributes": {
			reason: "A diff without attributes must be kept as it is.",
			args: args{
				diff: &terraform.InstanceDiff{},
			},
			want: want{
				diff: true,
			},
		},
		"NoDiff": {
			reason: "A nil diff must stay nil.",
			want:   want{},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			diff, err := managedPrefixListCustomDiff(tc.args.diff, nil, nil)
			if err != nil {
				t.Fatalf("\n%s\nmanagedPrefixListCustomDiff(...): unexpected error: %v", tc.reason, err)
			}
			got := want{diff: diff != nil}
			if diff != nil {
				got.attributes = diff.Attributes
			}
			if diff := cmp.Diff(tc.want, got, cmp.AllowUnexported(want{})); diff != "" {
				t.Errorf("\n%s\nmanagedPrefixListCustomDiff(...): -want, +got:\n%s", tc.reason, diff)
			}
		})
	}
}
