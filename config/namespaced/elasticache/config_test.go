// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package elasticache

import (
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestDropStaleAuthTokenUpdateStrategy(t *testing.T) {
	type args struct {
		params map[string]any
	}
	type want struct {
		params map[string]any
	}

	cases := map[string]struct {
		reason string
		args   args
		want   want
	}{
		"RotateWithoutToken": {
			reason: "ROTATE without an auth token should be removed",
			args:   args{params: map[string]any{"auth_token_update_strategy": "ROTATE", "description": "d"}},
			want:   want{params: map[string]any{"description": "d"}},
		},
		"RotateWithEmptyToken": {
			reason: "An empty auth token should count as no auth token",
			args:   args{params: map[string]any{"auth_token_update_strategy": "ROTATE", "auth_token": ""}},
			want:   want{params: map[string]any{"auth_token": ""}},
		},
		"RotateWithToken": {
			reason: "ROTATE with an auth token should be kept",
			args:   args{params: map[string]any{"auth_token_update_strategy": "ROTATE", "auth_token": "secret"}},
			want:   want{params: map[string]any{"auth_token_update_strategy": "ROTATE", "auth_token": "secret"}},
		},
		"RotateWithWriteOnlyToken": {
			reason: "ROTATE with a write-only auth token should be kept",
			args:   args{params: map[string]any{"auth_token_update_strategy": "ROTATE", "auth_token_wo": "secret"}},
			want:   want{params: map[string]any{"auth_token_update_strategy": "ROTATE", "auth_token_wo": "secret"}},
		},
		"SetWithoutToken": {
			reason: "SET is never produced by late-initialization and should be left to Terraform's validation",
			args:   args{params: map[string]any{"auth_token_update_strategy": "SET"}},
			want:   want{params: map[string]any{"auth_token_update_strategy": "SET"}},
		},
		"DeleteWithoutToken": {
			reason: "DELETE without an auth token should be kept",
			args:   args{params: map[string]any{"auth_token_update_strategy": "DELETE"}},
			want:   want{params: map[string]any{"auth_token_update_strategy": "DELETE"}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if err := dropStaleAuthTokenUpdateStrategy(nil, tc.args.params); err != nil {
				t.Fatalf("\n%s\ndropStaleAuthTokenUpdateStrategy(...): unexpected error: %v", tc.reason, err)
			}
			if diff := cmp.Diff(tc.want.params, tc.args.params); diff != "" {
				t.Errorf("\n%s\ndropStaleAuthTokenUpdateStrategy(...): -want params, +got params:\n%s", tc.reason, diff)
			}
		})
	}
}

func TestReplicationGroupCustomDiff(t *testing.T) {
	type args struct {
		attrs  map[string]*terraform.ResourceAttrDiff
		config map[string]any
	}
	type want struct {
		attrs []string
	}
	rotateRemoved := &terraform.ResourceAttrDiff{Old: "ROTATE", New: "", NewRemoved: true}

	cases := map[string]struct {
		reason string
		args   args
		want   want
	}{
		"RotateRemovedWithoutToken": {
			reason: "The removal of ROTATE without an auth token should be dropped, other diffs kept",
			args: args{
				attrs: map[string]*terraform.ResourceAttrDiff{
					"auth_token_update_strategy":   rotateRemoved,
					"log_delivery_configuration.#": {Old: "0", New: "1"},
					"security_group_names.#":       {Old: "", New: "0"},
				},
				config: map[string]any{},
			},
			want: want{attrs: []string{"log_delivery_configuration.#"}},
		},
		"RotateRemovedWithToken": {
			reason: "The removal of ROTATE with an auth token should be kept",
			args: args{
				attrs:  map[string]*terraform.ResourceAttrDiff{"auth_token_update_strategy": rotateRemoved},
				config: map[string]any{"auth_token": "secret"},
			},
			want: want{attrs: []string{"auth_token_update_strategy"}},
		},
		"RotateToDelete": {
			reason: "A change from ROTATE to DELETE should be kept",
			args: args{
				attrs:  map[string]*terraform.ResourceAttrDiff{"auth_token_update_strategy": {Old: "ROTATE", New: "DELETE"}},
				config: map[string]any{"auth_token_update_strategy": "DELETE"},
			},
			want: want{attrs: []string{"auth_token_update_strategy"}},
		},
		"SetRemovedWithoutToken": {
			reason: "The removal of SET should be kept",
			args: args{
				attrs:  map[string]*terraform.ResourceAttrDiff{"auth_token_update_strategy": {Old: "SET", New: "", NewRemoved: true}},
				config: map[string]any{},
			},
			want: want{attrs: []string{"auth_token_update_strategy"}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := replicationGroupCustomDiff(&terraform.InstanceDiff{Attributes: tc.args.attrs}, nil, terraform.NewResourceConfigRaw(tc.args.config))
			if err != nil {
				t.Fatalf("\n%s\nreplicationGroupCustomDiff(...): unexpected error: %v", tc.reason, err)
			}
			if diff := cmp.Diff(tc.want.attrs, attributeNames(got)); diff != "" {
				t.Errorf("\n%s\nreplicationGroupCustomDiff(...): -want attributes, +got attributes:\n%s", tc.reason, diff)
			}
		})
	}
}

// attributeNames returns the sorted attribute names of an instance diff.
func attributeNames(d *terraform.InstanceDiff) []string {
	names := make([]string, 0, len(d.Attributes))
	for k := range d.Attributes {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}
