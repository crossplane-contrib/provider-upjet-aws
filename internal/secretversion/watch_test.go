// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package secretversion

import (
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	cluster "github.com/upbound/provider-aws/v2/apis/cluster/secretsmanager/v1beta1"
	namespaced "github.com/upbound/provider-aws/v2/apis/namespaced/secretsmanager/v1beta1"
)

func TestRequestsForSecret(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := cluster.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := namespaced.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	global := &cluster.SecretVersion{ObjectMeta: metav1.ObjectMeta{Name: "global"}}
	global.Spec.ForProvider.SecretBinarySecretRef = &xpv2.SecretKeySelector{
		SecretReference: xpv2.SecretReference{Namespace: "team", Name: "source"}, Key: "value",
	}
	local := &namespaced.SecretVersion{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "local"}}
	local.Spec.ForProvider.SecretStringSecretRef = &xpv2.LocalSecretKeySelector{
		LocalSecretReference: xpv2.LocalSecretReference{Name: "source"}, Key: "value",
	}
	other := local.DeepCopy()
	other.Namespace = "other"
	initOnly := local.DeepCopy()
	initOnly.Name = "init-only"
	initOnly.Spec.InitProvider.SecretStringSecretRef = initOnly.Spec.ForProvider.SecretStringSecretRef
	initOnly.Spec.ForProvider.SecretStringSecretRef = nil
	writeOnly := local.DeepCopy()
	writeOnly.Name = "write-only"
	writeOnly.Spec.ForProvider.SecretStringWoSecretRef = writeOnly.Spec.ForProvider.SecretStringSecretRef
	writeOnly.Spec.ForProvider.SecretStringSecretRef = nil

	reader := fake.NewClientBuilder().WithScheme(scheme).
		WithIndex(global, sourceIndex, indexSource).
		WithIndex(local, sourceIndex, indexSource).
		WithObjects(global, local, other, initOnly, writeOnly).Build()

	cases := map[string]struct {
		list client.ObjectList
		name string
		want []ctrl.Request
	}{
		"Cluster":    {list: &cluster.SecretVersionList{}, name: "source", want: []ctrl.Request{{NamespacedName: client.ObjectKey{Name: "global"}}}},
		"Namespaced": {list: &namespaced.SecretVersionList{}, name: "source", want: []ctrl.Request{{NamespacedName: client.ObjectKey{Namespace: "team", Name: "local"}}}},
		"Unrelated":  {list: &namespaced.SecretVersionList{}, name: "unrelated"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			secret := &metav1.PartialObjectMetadata{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: tc.name}}
			got := requestsForSecret(reader, tc.list)(t.Context(), secret)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Fatalf("requests (-want +got):\n%s", diff)
			}
		})
	}
}
