// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package secretversion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/controller"
	"github.com/crossplane/upjet/v2/pkg/terraform"
	"github.com/google/go-cmp/cmp"
	tf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/xpprovider"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/event"

	namespaced "github.com/upbound/provider-aws/v2/apis/namespaced/secretsmanager/v1beta1"
)

const (
	secretID = "arn:aws:secretsmanager:us-east-1:123456789012:secret:example-ABC123"
	oldID    = "11111111-2222-3333-4444-555555555555"
	newID    = "22222222-3333-4444-5555-666666666666"
)

func TestVersionUpdate(t *testing.T) {
	type request struct {
		SecretID      string
		SecretString  string
		SecretBinary  []byte // Decode the AWS JSON wire format to check the actual bytes.
		VersionStages []string
	}
	cases := map[string]struct {
		field, oldValue, newValue string
		disableLateInit           bool
		conflict                  bool
		unchanged                 bool
		stages                    []string
		want                      request
	}{
		"StringWithLateInitializedStage": {
			field: "secret_string", oldValue: "first", newValue: "second",
			want: request{SecretID: secretID, SecretString: "second", VersionStages: []string{"AWSCURRENT"}},
		},
		"StringPreservesBase64LineBreaks": {
			field: "secret_string", oldValue: "dGVzdA==", newValue: "dGVz\r\ndA==",
			want: request{SecretID: secretID, SecretString: "dGVz\r\ndA==", VersionStages: []string{"AWSCURRENT"}},
		},
		"BinaryIgnoresBase64LineBreaks": {
			field: "secret_binary", oldValue: "dGVzdA==", newValue: "dGVz\r\ndA==",
			unchanged: true,
		},
		"StringKeepsBase64Literal": {
			field: "secret_string", oldValue: "WVE9PQ==", newValue: "YQ==",
			want: request{SecretID: secretID, SecretString: "YQ==", VersionStages: []string{"AWSCURRENT"}},
		},
		"BinaryChangingFromEncodingToBytes": {
			// The reverse change from the literal "YQ==" to the byte "a".
			field: "secret_binary", oldValue: "WVE9PQ==", newValue: "YQ==",
			want: request{SecretID: secretID, SecretBinary: []byte("a"), VersionStages: []string{"AWSCURRENT"}},
		},
		"BinaryWithNULAndNonUTF8Bytes": {
			field: "secret_binary", oldValue: "AP8A", newValue: "AP8B",
			want: request{SecretID: secretID, SecretBinary: []byte{0, 0xff, 1}, VersionStages: []string{"AWSCURRENT"}},
		},
		"StringWithSignificantWhitespace": {
			field: "secret_string", oldValue: "first", newValue: "first\n",
			want: request{SecretID: secretID, SecretString: "first\n", VersionStages: []string{"AWSCURRENT"}},
		},
		"StringWithoutStage": {
			disableLateInit: true,
			field:           "secret_string", oldValue: "first", newValue: "second",
			want: request{SecretID: secretID, SecretString: "second"},
		},
		"RetryVersionIdentityConflict": {
			disableLateInit: true, conflict: true,
			field: "secret_string", oldValue: "first", newValue: "second",
			want: request{SecretID: secretID, SecretString: "second"},
		},
		"BinaryThatLooksLikeBase64": {
			// The decoded bytes spell "test", which is itself valid base64.
			field: "secret_binary", oldValue: "YQ==", newValue: "dGVzdA==",
			want: request{SecretID: secretID, SecretBinary: []byte("test"), VersionStages: []string{"AWSCURRENT"}},
		},
		"BinaryChangingFromBytesToTheirEncoding": {
			// Changing the bytes "a" to the literal "YQ==" must still publish.
			field: "secret_binary", oldValue: "YQ==", newValue: "WVE9PQ==",
			want: request{SecretID: secretID, SecretBinary: []byte("YQ=="), VersionStages: []string{"AWSCURRENT"}},
		},
		"BinaryWithExplicitStage": {
			field: "secret_binary", oldValue: "YQ==", newValue: "Yg==", stages: []string{"CUSTOM"},
			want: request{SecretID: secretID, SecretBinary: []byte("b"), VersionStages: []string{"CUSTOM"}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var puts []request
			var reads atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", "application/x-amz-json-1.1")
				out := map[string]any{"ARN": secretID, "VersionId": newID}
				switch strings.TrimPrefix(req.Header.Get("X-Amz-Target"), "secretsmanager.") {
				case "PutSecretValue":
					var in request
					if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
						t.Error(err)
					}
					puts = append(puts, in)
				case "GetSecretValue":
					reads.Add(1)
					var get struct{ VersionID string }
					if err := json.NewDecoder(req.Body).Decode(&get); err != nil {
						t.Error(err)
					}
					if get.VersionID != oldID && get.VersionID != newID {
						t.Error("expected a read pinned to a known version")
					}
					out["VersionId"] = get.VersionID
					value := tc.newValue
					if get.VersionID == oldID {
						value = tc.oldValue
					}
					out["VersionStages"] = []string{"AWSCURRENT"}
					if tc.stages != nil {
						out["VersionStages"] = tc.stages
					}
					if tc.field == "secret_binary" {
						out["SecretBinary"] = value
					} else {
						out["SecretString"] = value
					}
				default:
					t.Errorf("unexpected request %s", req.Header.Get("X-Amz-Target"))
				}
				if err := json.NewEncoder(w).Encode(out); err != nil {
					t.Error(err)
				}
			}))
			t.Cleanup(server.Close)
			ctx := t.Context()
			f := newVersionFixture(t, server.URL, tc.field, tc.oldValue, tc.stages, tc.disableLateInit)
			kube, secret := f.kube, f.secret
			_, obs := f.observe(t)
			if !obs.ResourceExists || !obs.ResourceUpToDate {
				t.Fatal("matching value should be up to date")
			}
			if len(puts) != 0 {
				t.Fatal("matching value unexpectedly published a version")
			}
			secret.Data["key"] = []byte(tc.newValue)
			if err := kube.Update(ctx, secret); err != nil {
				t.Fatal(err)
			}
			ec, obs := f.observe(t)
			if tc.unchanged {
				if !obs.ResourceExists || !obs.ResourceUpToDate || obs.ResourceLateInitialized {
					t.Fatal("equivalent input must leave the existing version up to date")
				}
				if diff := cmp.Diff(secretID+"|"+oldID, meta.GetExternalName(f.mg)); diff != "" {
					t.Fatalf("external name (-want +got):\n%s", diff)
				}
				if len(puts) != 0 {
					t.Fatal("equivalent input unexpectedly published a version")
				}
				return
			}
			if !obs.ResourceExists || obs.ResourceUpToDate {
				t.Fatal("expected an existing version with a changed value")
			}
			if err := f.update(t, ec); err != nil {
				t.Fatal(err)
			}
			if tc.conflict {
				f.conflictOnIdentityPatch(t)
			}
			_, obs = f.observe(t)
			if !obs.ResourceUpToDate || !obs.ResourceLateInitialized {
				t.Fatal("expected an up-to-date version with a new external name")
			}
			// Persist the identity as the managed reconciler does. Without
			// LateInitialize the connector must already have patched it.
			if !tc.disableLateInit {
				if err := kube.Update(ctx, f.mg.DeepCopy()); err != nil {
					t.Fatal(err)
				}
			}
			key := client.ObjectKeyFromObject(f.mg)
			stored := &namespaced.SecretVersion{}
			if err := kube.Get(ctx, key, stored); err != nil {
				t.Fatal(err)
			}
			stored.Status = f.mg.Status
			if err := kube.Status().Update(ctx, stored); err != nil {
				t.Fatal(err)
			}

			checkStable := func(reason string, wantReads int32) {
				t.Helper()
				f.reload(t)
				prior := f.mg.DeepCopy()
				before := reads.Load()
				_, obs := f.observe(t)
				if got := reads.Load() - before; got != wantReads {
					t.Fatalf("%s: expected %d GetSecretValue calls, got %d", reason, wantReads, got)
				}
				if resource.DesiredStateChanged().Update(event.UpdateEvent{ObjectOld: prior, ObjectNew: f.mg}) {
					t.Fatalf("%s: stable observation would requeue managed resource", reason)
				}
				if !obs.ResourceExists || !obs.ResourceUpToDate || obs.ResourceLateInitialized {
					t.Fatalf("%s: expected no update or metadata change, got exists=%t upToDate=%t lateInitialized=%t", reason, obs.ResourceExists, obs.ResourceUpToDate, obs.ResourceLateInitialized)
				}
				if diff := cmp.Diff(secretID+"|"+newID, meta.GetExternalName(f.mg)); diff != "" {
					t.Fatalf("%s: external name (-want +got):\n%s", reason, diff)
				}
				if diff := cmp.Diff(ptr.To(newID), f.mg.Status.AtProvider.VersionID); diff != "" {
					t.Fatalf("%s: version ID (-want +got):\n%s", reason, diff)
				}
			}
			for range 5 {
				checkStable("poll", 1)
			}
			secret.Data["key"] = []byte(tc.newValue)
			if err := kube.Update(ctx, secret); err != nil {
				t.Fatal(err)
			}
			checkStable("identical rewrite", 1)
			secret.Annotations = map[string]string{"timestamp": "changed"}
			if err := kube.Update(ctx, secret); err != nil {
				t.Fatal(err)
			}
			checkStable("metadata-only edit", 1)
			if tc.field == "secret_binary" {
				secret.Data["key"] = []byte(tc.newValue + "\n")
				if err := kube.Update(ctx, secret); err != nil {
					t.Fatal(err)
				}
				checkStable("base64 line wrapping", 1)
			}
			secret.Data["other"] = []byte("unrelated")
			if err := kube.Update(ctx, secret); err != nil {
				t.Fatal(err)
			}
			checkStable("different key", 1)
			f.connector = f.newConnector() // Discard Upjet's in-memory operation store.
			// The first binary observation verifies the exact bytes before
			// caching them for this version. Strings need no second read.
			if tc.field == "secret_binary" {
				checkStable("cold start", 2)
			} else {
				checkStable("cold start", 1)
			}
			for range 5 {
				checkStable("poll after restart", 1)
			}
			server.Close() // Wait for all request handlers before checking the write count.
			if diff := cmp.Diff([]request{tc.want}, puts); diff != "" {
				t.Fatalf("PutSecretValue (-want +got):\n%s", diff)
			}
		})
	}
}

type versionFixture struct {
	mg           *namespaced.SecretVersion
	secret       *corev1.Secret
	kube         client.Client
	connector    managed.ExternalConnector
	newConnector func() managed.ExternalConnector
	callback     *updateCallback
}

func newVersionFixture(t *testing.T, url, field, oldValue string, stages []string, disableLateInit bool) *versionFixture {
	t.Helper()
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	provider, err := xpprovider.GetProviderSchema(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Resource{TerraformResource: provider.ResourcesMap["aws_secretsmanager_secret_version"]}
	cfg.ExternalName = config.IdentifierFromProvider
	cfg.Sensitive.AdditionalConnectionDetailsFn = config.NopAdditionalConnectionDetails
	cfg.TerraformResource.Schema = cfg.TerraformResource.SchemaMap()

	awsCfg := xpprovider.AWSConfig{
		Region: "us-east-1", AccessKey: "local", SecretKey: "local",
		SkipCredsValidation: true, SkipRequestingAccountId: true,
		Endpoints:         map[string]string{"secretsmanager": url, "sts": url, "iam": url},
		SharedConfigFiles: []string{"/dev/null"}, SharedCredentialsFiles: []string{"/dev/null"},
	}
	awsClient := &xpprovider.AWSClient{}
	awsClient.SetServicePackagesField(provider.Meta().(*xpprovider.AWSClient).GetServicePackages())
	awsClient, diags := awsCfg.GetClient(t.Context(), awsClient)
	if diags.HasError() {
		t.Fatal(diags)
	}

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "source"},
		Data:       map[string][]byte{"key": []byte(oldValue)},
	}

	mg := &namespaced.SecretVersion{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "example", UID: "uid"}}
	meta.SetExternalName(mg, secretID+"|"+oldID)
	mg.SetManagementPolicies(xpv2.ManagementPolicies{xpv2.ManagementActionAll})
	p := &mg.Spec.ForProvider
	p.SecretID, p.Region = ptr.To(secretID), ptr.To("us-east-1")
	ref := &xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: "source"}, Key: "key"}
	if field == "secret_binary" {
		p.SecretBinarySecretRef = ref
	} else {
		p.SecretStringSecretRef = ref
	}
	for _, stage := range stages {
		p.VersionStages = append(p.VersionStages, ptr.To(stage))
	}
	if disableLateInit {
		mg.SetManagementPolicies(xpv2.ManagementPolicies{xpv2.ManagementActionObserve, xpv2.ManagementActionUpdate})
	}
	scheme := runtime.NewScheme()
	if err := namespaced.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	kube := fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(mg).WithObjects(secret, mg).Build()
	setup := func(context.Context, client.Client, resource.Managed) (terraform.Setup, error) {
		return terraform.Setup{Meta: awsClient}, nil
	}
	callback := &updateCallback{done: make(chan error, 1)}
	newConnector := func() managed.ExternalConnector {
		return NewConnector(kube, controller.NewOperationStore(logging.NewNopLogger()), setup, cfg,
			controller.WithTerraformPluginSDKAsyncCallbackProvider(callback),
			controller.WithTerraformPluginSDKAsyncManagementPolicies(true),
		)
	}

	return &versionFixture{mg: mg, secret: secret, kube: kube, connector: newConnector(), newConnector: newConnector, callback: callback}
}

func (f *versionFixture) reload(t *testing.T) {
	t.Helper()
	key := client.ObjectKeyFromObject(f.mg)
	f.mg = &namespaced.SecretVersion{}
	if err := f.kube.Get(t.Context(), key, f.mg); err != nil {
		t.Fatal(err)
	}
}

func (f *versionFixture) observe(t *testing.T) (managed.ExternalClient, managed.ExternalObservation) {
	t.Helper()
	ec, err := f.connector.Connect(t.Context(), f.mg)
	if err != nil {
		t.Fatal(err)
	}
	obs, err := ec.Observe(t.Context(), f.mg)
	if err != nil {
		t.Fatal(err)
	}
	return ec, obs
}

// Simulate another writer changing the MR after AWS has accepted the value.
// The next reconcile must retry only the external-name patch.
func (f *versionFixture) conflictOnIdentityPatch(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	other := f.mg.DeepCopy()
	other.Labels = map[string]string{"owner": "team"}
	if err := f.kube.Update(ctx, other); err != nil {
		t.Fatal(err)
	}
	ec, err := f.connector.Connect(ctx, f.mg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ec.Observe(ctx, f.mg); !apierrors.IsConflict(err) {
		t.Fatalf("expected a patch conflict, got %v", err)
	}
	f.reload(t)
	if got := meta.GetExternalName(f.mg); got != secretID+"|"+oldID {
		t.Fatal("conflicting patch changed the stored identity")
	}
}

func (f *versionFixture) update(t *testing.T, ec managed.ExternalClient) error {
	t.Helper()
	if _, err := ec.Update(t.Context(), f.mg); err != nil {
		return err
	}
	select {
	case err := <-f.callback.done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for version update")
		return nil
	}
}

type updateCallback struct {
	controller.CallbackProvider
	done chan error
}

func (c *updateCallback) Update(client.ObjectKey, bool) terraform.CallbackFn {
	return func(err error, _ context.Context) error {
		c.done <- err
		return nil
	}
}

func TestReplacementProtection(t *testing.T) {
	provider, err := xpprovider.GetProviderSchema(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	base := &config.Resource{TerraformResource: provider.ResourcesMap["aws_secretsmanager_secret_version"]}
	cfg := withVersionUpdates(base, "secret_string")
	cases := map[string]struct {
		value           *tf.ResourceAttrDiff
		changeParent    bool
		wantReplacement bool
	}{
		"ValueOnly":          {value: &tf.ResourceAttrDiff{Old: "before", New: "after", RequiresNew: true}},
		"DifferentParent":    {value: &tf.ResourceAttrDiff{Old: "before", New: "after", RequiresNew: true}, changeParent: true, wantReplacement: true},
		"Removal":            {value: &tf.ResourceAttrDiff{Old: "before", NewRemoved: true, RequiresNew: true}, wantReplacement: true},
		"Unknown":            {value: &tf.ResourceAttrDiff{Old: "before", NewComputed: true, RequiresNew: true}, wantReplacement: true},
		"DifferentInputType": {value: &tf.ResourceAttrDiff{New: "after", RequiresNew: true}, wantReplacement: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			diff := tf.NewInstanceDiff()
			diff.Attributes["secret_string"] = tc.value
			if tc.changeParent {
				diff.Attributes["secret_id"] = &tf.ResourceAttrDiff{Old: secretID, New: "other", RequiresNew: true}
			}
			got, err := cfg.TerraformCustomDiff(diff, &tf.InstanceState{ID: secretID + "|" + oldID}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.wantReplacement, got.RequiresNew()); diff != "" {
				t.Fatalf("RequiresNew (-want +got):\n%s", diff)
			}
		})
	}
}
