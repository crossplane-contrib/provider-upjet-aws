// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package secretversion

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	"k8s.io/utils/ptr"
)

// Serve an existing version. Any write must be explicitly handled by the
// test, including calls made from Upjet's asynchronous update goroutine.
func existingVersion(t *testing.T, field string, write http.HandlerFunc) *versionFixture {
	t.Helper()
	key, value := "SecretString", "first"
	if field == "secret_binary" {
		key, value = "SecretBinary", "YQ=="
	}
	var staged atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-amz-json-1.1")
		action := r.Header.Get("X-Amz-Target")
		if action != "secretsmanager.GetSecretValue" {
			if write == nil {
				t.Errorf("unexpected AWS call %s", action)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			write(w, r)
			if action == "secretsmanager.UpdateSecretVersionStage" {
				staged.Store(true)
			}
			return
		}
		var get struct{ SecretID, VersionID string }
		if err := json.NewDecoder(r.Body).Decode(&get); err != nil {
			t.Error(err)
		}
		if get.SecretID != secretID || get.VersionID != oldID {
			t.Error("read moved away from the original version")
		}
		stages := []string{"AWSCURRENT"}
		if staged.Load() {
			stages = append(stages, "CUSTOM")
		}
		if err := json.NewEncoder(w).Encode(map[string]any{
			"ARN": secretID, "VersionId": oldID, "VersionStages": stages, key: value,
		}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return newVersionFixture(t, server.URL, field, value, nil, false)
}

func TestVersionUpdateSafeguards(t *testing.T) {
	cases := map[string]struct {
		field        string
		value        []byte
		removeSecret bool
		changeParent bool
	}{
		"MissingSecret":           {field: "secret_string", removeSecret: true},
		"MissingStringKey":        {field: "secret_string"},
		"MissingBinaryKey":        {field: "secret_binary"},
		"EmptyString":             {field: "secret_string", value: []byte{}},
		"EmptyBinary":             {field: "secret_binary", value: []byte{}},
		"InvalidBase64":           {field: "secret_binary", value: []byte("invalid!")},
		"DifferentParentAndValue": {field: "secret_string", value: []byte("second"), changeParent: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := existingVersion(t, tc.field, nil)
			f.observe(t)
			original := f.secret.DeepCopy()
			if tc.changeParent {
				f.mg.Spec.ForProvider.SecretID = ptr.To("other")
			}
			if tc.removeSecret {
				if err := f.kube.Delete(t.Context(), f.secret); err != nil {
					t.Fatal(err)
				}
			} else {
				if tc.value == nil {
					delete(f.secret.Data, "key")
				} else {
					f.secret.Data["key"] = tc.value
				}
				if err := f.kube.Update(t.Context(), f.secret); err != nil {
					t.Fatal(err)
				}
			}
			ec, obs := f.observe(t)
			if !obs.ResourceExists || obs.ResourceUpToDate {
				t.Fatal("expected an unresolved change on the existing version")
			}
			if err := f.update(t, ec); err == nil {
				t.Fatal("unsafe update succeeded")
			}
			// Restoring the original input must clear drift without a write.
			f.mg.Spec.ForProvider.SecretID = ptr.To(secretID)
			f.secret.Data = original.Data
			if tc.removeSecret {
				f.secret.ResourceVersion = ""
				if err := f.kube.Create(t.Context(), f.secret); err != nil {
					t.Fatal(err)
				}
			} else if err := f.kube.Update(t.Context(), f.secret); err != nil {
				t.Fatal(err)
			}
			_, obs = f.observe(t)
			if !obs.ResourceExists || !obs.ResourceUpToDate {
				t.Fatal("restored source did not converge")
			}
			if diff := cmp.Diff(secretID+"|"+oldID, meta.GetExternalName(f.mg)); diff != "" {
				t.Fatal(diff)
			}
		})
	}
}

func TestObserveOnlyVersion(t *testing.T) {
	f := existingVersion(t, "secret_string", nil)
	f.mg.SetManagementPolicies(xpv2.ManagementPolicies{xpv2.ManagementActionObserve})
	f.secret.Data["key"] = []byte("second")
	if err := f.kube.Update(t.Context(), f.secret); err != nil {
		t.Fatal(err)
	}
	_, obs := f.observe(t)
	if !obs.ResourceExists || !obs.ResourceUpToDate {
		t.Fatal("observe-only must not request an update")
	}
}

func TestStageOnlyUpdate(t *testing.T) {
	var moves atomic.Int32
	f := existingVersion(t, "secret_string", func(w http.ResponseWriter, r *http.Request) {
		if action := r.Header.Get("X-Amz-Target"); action != "secretsmanager.UpdateSecretVersionStage" {
			t.Errorf("unexpected AWS call %s", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		type move struct{ SecretID, MoveToVersionID, RemoveFromVersionID, VersionStage string }
		var got move
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		want := move{SecretID: secretID, MoveToVersionID: oldID, VersionStage: "CUSTOM"}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("stage move (-want +got):\n%s", diff)
		}
		moves.Add(1)
		_, _ = w.Write([]byte("{}"))
	})
	f.observe(t)
	f.mg.Spec.ForProvider.VersionStages = []*string{ptr.To("AWSCURRENT"), ptr.To("CUSTOM")}
	ec, obs := f.observe(t)
	if obs.ResourceUpToDate {
		t.Fatal("expected stage change")
	}
	if err := f.update(t, ec); err != nil {
		t.Fatal(err)
	}
	_, obs = f.observe(t)
	if !obs.ResourceUpToDate || moves.Load() != 1 || meta.GetExternalName(f.mg) != secretID+"|"+oldID {
		t.Fatal("stage change must converge on the existing version")
	}
}

func TestRejectedVersionUpdate(t *testing.T) {
	var attempts atomic.Int32
	f := existingVersion(t, "secret_string", func(w http.ResponseWriter, r *http.Request) {
		if action := r.Header.Get("X-Amz-Target"); action != "secretsmanager.PutSecretValue" {
			t.Errorf("unexpected AWS call %s", action)
		}
		attempts.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"__type":"AccessDeniedException","message":"denied"}`))
	})
	f.observe(t)
	f.secret.Data["key"] = []byte("second")
	if err := f.kube.Update(t.Context(), f.secret); err != nil {
		t.Fatal(err)
	}
	ec, _ := f.observe(t)
	if err := f.update(t, ec); err == nil || !strings.Contains(err.Error(), "AccessDeniedException") {
		t.Fatalf("expected access denied, got %v", err)
	}
	_, obs := f.observe(t)
	if !obs.ResourceExists || obs.ResourceUpToDate || attempts.Load() != 1 {
		t.Fatal("rejected write must leave the change pending")
	}
	if diff := cmp.Diff(secretID+"|"+oldID, meta.GetExternalName(f.mg)); diff != "" {
		t.Fatal(diff)
	}
	if diff := cmp.Diff(ptr.To(oldID), f.mg.Status.AtProvider.VersionID); diff != "" {
		t.Fatal(diff)
	}
}

// A console edit creates another version and moves AWSCURRENT. The value of
// the version tracked by Crossplane is immutable, so its bytes still match.
func TestExternalSecretEdit(t *testing.T) {
	cases := map[string]struct {
		field, desired, external string
		stages                   []string
		disableLateInit          bool
		wantRestore              bool
	}{
		"StringLateInitialized":          {field: "secret_string", desired: "managed", external: "edited", wantRestore: true},
		"BinaryLateInitialized":          {field: "secret_binary", desired: "YQ==", external: "Yg==", wantRestore: true},
		"ExplicitCurrentWithoutLateInit": {field: "secret_string", desired: "managed", external: "edited", stages: []string{"AWSCURRENT"}, disableLateInit: true, wantRestore: true},
		"UnmanagedStages":                {field: "secret_string", desired: "managed", external: "edited", disableLateInit: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			versions := map[string]string{oldID: tc.desired, newID: tc.external}
			var current atomic.Value
			current.Store(oldID)
			stage := func(id string) string {
				if current.Load() == id {
					return "AWSCURRENT"
				}
				return "AWSPREVIOUS"
			}
			var moves atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/x-amz-json-1.1")
				var in struct{ SecretID, VersionID, VersionStage, MoveToVersionID, RemoveFromVersionID string }
				if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
					t.Error(err)
				}
				if in.SecretID != secretID {
					t.Error("unexpected parent secret")
				}
				out := map[string]any{"ARN": secretID}
				switch action := r.Header.Get("X-Amz-Target"); action {
				case "secretsmanager.GetSecretValue":
					if in.VersionID == "" {
						in.VersionID = current.Load().(string)
					}
					out["VersionId"] = in.VersionID
					out["VersionStages"] = []string{stage(in.VersionID)}
					if tc.field == "secret_binary" {
						out["SecretBinary"] = versions[in.VersionID]
					} else {
						out["SecretString"] = versions[in.VersionID]
					}
				case "secretsmanager.ListSecretVersionIds":
					out["Versions"] = []any{
						map[string]any{"VersionId": oldID, "VersionStages": []string{stage(oldID)}},
						map[string]any{"VersionId": newID, "VersionStages": []string{stage(newID)}},
					}
				case "secretsmanager.UpdateSecretVersionStage":
					if in.VersionStage != "AWSCURRENT" || in.RemoveFromVersionID != newID || in.MoveToVersionID != oldID || !current.CompareAndSwap(in.RemoveFromVersionID, in.MoveToVersionID) {
						t.Error("expected AWSCURRENT to move from the external version back to the managed version")
					}
					moves.Add(1)
				default:
					t.Errorf("unexpected AWS call %s", action)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if err := json.NewEncoder(w).Encode(out); err != nil {
					t.Error(err)
				}
			}))
			t.Cleanup(server.Close)
			f := newVersionFixture(t, server.URL, tc.field, tc.desired, tc.stages, tc.disableLateInit)
			_, obs := f.observe(t)
			if !obs.ResourceExists || !obs.ResourceUpToDate {
				t.Fatal("expected a matching version before the edit")
			}
			// Persist any late-initialized staging labels before simulating
			// the edit. Do not rely on changes to the in-memory MR.
			if obs.ResourceLateInitialized && !tc.disableLateInit {
				if err := f.kube.Update(t.Context(), f.mg); err != nil {
					t.Fatal(err)
				}
			}
			f.reload(t)
			current.Store(newID)
			ec, obs := f.observe(t)
			needsUpdate := !obs.ResourceUpToDate
			if !obs.ResourceExists || needsUpdate != tc.wantRestore {
				t.Fatalf("unexpected drift detection, upToDate=%t", obs.ResourceUpToDate)
			}
			if tc.wantRestore {
				if err := f.update(t, ec); err != nil {
					t.Fatal(err)
				}
			}
			f.connector = f.newConnector()
			f.reload(t)
			_, obs = f.observe(t)
			if !obs.ResourceExists || !obs.ResourceUpToDate || obs.ResourceLateInitialized {
				t.Fatal("stage assignment did not converge")
			}
			type result struct {
				CurrentValue, ExternalName string
				Moves                      int32
			}
			got := result{versions[current.Load().(string)], meta.GetExternalName(f.mg), moves.Load()}
			want := result{tc.external, secretID + "|" + oldID, 0}
			if tc.wantRestore {
				want.CurrentValue = tc.desired
				want.Moves = 1
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Fatalf("external edit (-want +got):\n%s", diff)
			}
		})
	}
}
