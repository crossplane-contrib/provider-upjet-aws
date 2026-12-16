// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package diffutils

import (
	"maps"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/xpprovider"
)

func TestSSMDocumentVersionDiff(t *testing.T) {
	provider, err := xpprovider.GetProviderSchema(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	res := provider.ResourcesMap["aws_ssm_document"]
	sm := schema.InternalMap(res.SchemaMap())
	block := res.CoreConfigSchema()
	params := map[string]any{
		"name":            "example-doc",
		"region":          "us-east-1",
		"document_type":   "Command",
		"document_format": "JSON",
		"content":         `{"schemaVersion":"2.2","description":"v2"}`,
	}
	rawConfig, err := schema.JSONMapToStateValue(params, block)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, latest, want string
	}{
		{"FirstUpdate", "1", "1"},
		{"DefaultBehindLatest", "3", "3"},
		{"MissingLatest", "", "$LATEST"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observed := maps.Clone(params)
			observed["id"] = params["name"]
			observed["content"] = `{"schemaVersion":"2.2","description":"v1"}`
			observed["default_version"] = "1"
			if tc.latest != "" {
				observed["latest_version"] = tc.latest
			}
			rawState, err := schema.JSONMapToStateValue(observed, block)
			if err != nil {
				t.Fatal(err)
			}
			state, err := res.ShimInstanceStateFromValue(rawState)
			if err != nil {
				t.Fatal(err)
			}
			state.RawConfig, state.RawState, state.RawPlan = rawConfig, rawState, rawState
			cfg := terraform.NewResourceConfigRaw(params)
			diff, err := sm.Diff(t.Context(), state, cfg, res.CustomizeDiff, &xpprovider.AWSClient{}, false)
			if err != nil {
				t.Fatal(err)
			}
			diff, err = SSMDocumentVersionDiff(diff, state, cfg)
			if err != nil {
				t.Fatal(err)
			}
			// Check the values resourceDocumentUpdate reads from the SDK.
			data, err := sm.Data(state, diff)
			if err != nil {
				t.Fatal(err)
			}
			if !data.HasChange("content") || data.Get("content") != params["content"] {
				t.Error("expected the content update to be preserved")
			}
			if got := data.Get("default_version"); got != tc.want {
				t.Errorf("UpdateDocument version = %q, want %q", got, tc.want)
			}
			if got := data.Get("latest_version"); got != tc.latest {
				t.Errorf("DuplicateDocumentContent fallback = %q, want %q", got, tc.latest)
			}
		})
	}
}

func TestSSMDocumentVersionDiffSkipsOtherChanges(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		id                        string
		destroy, replace, content bool
	}{
		{name: "Create", content: true},
		{name: "Destroy", id: "doc", destroy: true, content: true},
		{name: "Replace", id: "doc", replace: true, content: true},
		{name: "TagsOnly", id: "doc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &terraform.InstanceState{ID: tc.id, Attributes: map[string]string{"latest_version": "3"}}
			diff := terraform.NewInstanceDiff()
			diff.Destroy = tc.destroy
			diff.Attributes["default_version"] = &terraform.ResourceAttrDiff{NewComputed: true}
			diff.Attributes["latest_version"] = &terraform.ResourceAttrDiff{NewComputed: true}
			if tc.content {
				diff.Attributes["content"] = &terraform.ResourceAttrDiff{New: "v2", RequiresNew: tc.replace}
			} else {
				diff.Attributes["tags.env"] = &terraform.ResourceAttrDiff{New: "dev"}
			}
			before := snapshotAttributes(diff)
			got, err := SSMDocumentVersionDiff(diff, state, nil)
			if err != nil {
				t.Fatal(err)
			}
			if delta := cmp.Diff(before, snapshotAttributes(got)); delta != "" {
				t.Errorf("unexpected diff changes (-want +got):\n%s", delta)
			}
		})
	}
}
