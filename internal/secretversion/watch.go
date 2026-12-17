// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package secretversion

import (
	"context"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"

	cluster "github.com/upbound/provider-aws/v2/apis/cluster/secretsmanager/v1beta1"
	namespaced "github.com/upbound/provider-aws/v2/apis/namespaced/secretsmanager/v1beta1"
)

const sourceIndex = "spec.forProvider.secretVersionSource"

// source returns only continuously managed inputs. Write-only values use
// secretStringWoVersion as their change signal and cannot be compared.
func source(obj client.Object) (client.ObjectKey, string) {
	switch v := obj.(type) {
	case *cluster.SecretVersion:
		p := v.Spec.ForProvider
		if ref := p.SecretStringSecretRef; ref != nil {
			return client.ObjectKey{Namespace: ref.Namespace, Name: ref.Name}, "secret_string"
		}
		if ref := p.SecretBinarySecretRef; ref != nil {
			return client.ObjectKey{Namespace: ref.Namespace, Name: ref.Name}, "secret_binary"
		}
	case *namespaced.SecretVersion:
		p := v.Spec.ForProvider
		if ref := p.SecretStringSecretRef; ref != nil {
			return client.ObjectKey{Namespace: v.Namespace, Name: ref.Name}, "secret_string"
		}
		if ref := p.SecretBinarySecretRef; ref != nil {
			return client.ObjectKey{Namespace: v.Namespace, Name: ref.Name}, "secret_binary"
		}
	}
	return client.ObjectKey{}, ""
}

func indexSource(obj client.Object) []string {
	key, _ := source(obj)
	if key.Name == "" || key.Namespace == "" {
		return nil
	}
	return []string{key.String()}
}

// Watch indexes SecretVersions by namespace and Secret name. The controller
// watches metadata only, leaving the actual value lookup to Upjet.
func Watch(mgr ctrl.Manager, version client.Object, list client.ObjectList) (handler.EventHandler, error) {
	if err := mgr.GetFieldIndexer().IndexField(context.Background(), version, sourceIndex, indexSource); err != nil {
		return nil, err
	}
	return handler.EnqueueRequestsFromMapFunc(requestsForSecret(mgr.GetCache(), list)), nil
}

func requestsForSecret(reader client.Reader, list client.ObjectList) handler.MapFunc {
	return func(ctx context.Context, secret client.Object) []ctrl.Request {
		versions := list.DeepCopyObject().(client.ObjectList)
		key := client.ObjectKeyFromObject(secret).String()
		if err := reader.List(ctx, versions, client.MatchingFields{sourceIndex: key}); err != nil {
			ctrl.LoggerFrom(ctx).Error(err, "Cannot list SecretVersions for source Secret")
			return nil
		}
		var requests []ctrl.Request
		if err := meta.EachListItem(versions, func(item runtime.Object) error {
			requests = append(requests, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(item.(client.Object))})
			return nil
		}); err != nil {
			ctrl.LoggerFrom(ctx).Error(err, "Cannot read SecretVersion list")
		}
		return requests
	}
}
