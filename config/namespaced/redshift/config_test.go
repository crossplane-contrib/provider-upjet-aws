// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package redshift

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const (
	resourceARN       = "arn:aws:redshift-serverless:eu-central-1:123456789012:namespace/11111111-2222-3333-4444-555555555555"
	attachedResource  = `"` + resourceARN + `"`
	unrelatedResource = `"arn:aws:redshift-serverless:eu-central-1:123456789012:namespace/66666666-7777-8888-9999-000000000000"`
)

// statement returns a statement that lets the account create inbound
// integrations, with the given JSON as its Resource, or without a Resource
// when it is empty.
func statement(effect, resource string) string {
	r := ""
	if resource != "" {
		r = `"Resource":` + resource + `,`
	}
	return `{"Effect":"` + effect + `","Principal":{"AWS":"arn:aws:iam::123456789012:root"},` + r + `"Action":"redshift:CreateInboundIntegration"}`
}

func policy(statements ...string) string {
	s := ""
	for i, st := range statements {
		if i > 0 {
			s += ","
		}
		s += st
	}
	return `{"Version":"2012-10-17","Statement":[` + s + `]}`
}

func TestResourcePolicyCustomDiff(t *testing.T) {
	region := &terraform.ResourceAttrDiff{Old: "eu-central-1", New: "eu-west-1"}

	type args struct {
		attributes map[string]*terraform.ResourceAttrDiff
		state      *terraform.InstanceState
	}
	type want struct {
		attributes map[string]*terraform.ResourceAttrDiff
		err        bool
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"ResourceAddedByRedshift": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {Old: policy(statement("Allow", attachedResource)), New: policy(statement("Allow", ""))},
				},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{},
			},
		},
		"ResourceAddedByRedshiftWithOtherChange": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {Old: policy(statement("Allow", attachedResource)), New: policy(statement("Allow", ""))},
					"region": region,
				},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"region": region,
				},
			},
		},
		"ResourceAddedByRedshiftToSingleStatement": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {
						Old: `{"Version":"2012-10-17","Statement":` + statement("Allow", attachedResource) + `}`,
						New: `{"Version":"2012-10-17","Statement":` + statement("Allow", "") + `}`,
					},
				},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{},
			},
		},
		"ResourceAddedByRedshiftToOneOfTwoStatements": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {
						Old: policy(statement("Allow", attachedResource), statement("Deny", unrelatedResource)),
						New: policy(statement("Allow", ""), statement("Deny", unrelatedResource)),
					},
				},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{},
			},
		},
		"ExplicitResourceAsList": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {Old: policy(statement("Allow", attachedResource)), New: policy(statement("Allow", "["+attachedResource+"]"))},
				},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{},
			},
		},
		"DifferentResource": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {Old: policy(statement("Allow", attachedResource)), New: policy(statement("Allow", unrelatedResource))},
				},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {Old: policy(statement("Allow", attachedResource)), New: policy(statement("Allow", unrelatedResource))},
				},
			},
		},
		"ChangedEffect": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {Old: policy(statement("Allow", attachedResource)), New: policy(statement("Deny", ""))},
				},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {Old: policy(statement("Allow", attachedResource)), New: policy(statement("Deny", ""))},
				},
			},
		},
		"AddedStatement": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {
						Old: policy(statement("Allow", attachedResource)),
						New: policy(statement("Allow", ""), statement("Deny", unrelatedResource)),
					},
				},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {
						Old: policy(statement("Allow", attachedResource)),
						New: policy(statement("Allow", ""), statement("Deny", unrelatedResource)),
					},
				},
			},
		},
		"NoPolicyChange": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"region": region,
				},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"region": region,
				},
			},
		},
		"Create": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {New: policy(statement("Allow", ""))},
				},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {New: policy(statement("Allow", ""))},
				},
			},
		},
		"NoState": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {Old: policy(statement("Allow", attachedResource)), New: policy(statement("Allow", ""))},
				},
				state: &terraform.InstanceState{},
			},
			want: want{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {Old: policy(statement("Allow", attachedResource)), New: policy(statement("Allow", ""))},
				},
			},
		},
		"InvalidDesiredPolicy": {
			args: args{
				attributes: map[string]*terraform.ResourceAttrDiff{
					"policy": {Old: policy(statement("Allow", attachedResource)), New: "{"},
				},
			},
			want: want{
				err: true,
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			state := tc.args.state
			if state == nil {
				state = &terraform.InstanceState{Attributes: map[string]string{"resource_arn": resourceARN}}
			}
			diff, err := resourcePolicyCustomDiff(&terraform.InstanceDiff{Attributes: tc.args.attributes}, state, nil)
			if diff := cmp.Diff(tc.want.err, err != nil); diff != "" {
				t.Fatalf("resourcePolicyCustomDiff(...): -want error, +got error:\n%s\nerror: %v", diff, err)
			}
			if err != nil {
				return
			}
			if diff := cmp.Diff(tc.want.attributes, diff.Attributes); diff != "" {
				t.Errorf("resourcePolicyCustomDiff(...): -want attributes, +got attributes:\n%s", diff)
			}
		})
	}
}
