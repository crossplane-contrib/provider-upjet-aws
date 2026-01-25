// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"

	authv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/pkg/errors"

	"github.com/upbound/provider-aws/v2/apis/namespaced/v1beta1"
)

const (
	// tokenExpirationSeconds is the requested duration of the token. The
	// token is exchanged for AWS credentials via AssumeRoleWithWebIdentity
	// immediately after it is minted and never used again, so it only needs
	// to outlive that exchange. 10 minutes is the minimum the TokenRequest
	// API allows and is ample for one STS call.
	tokenExpirationSeconds = 600

	// defaultTokenAudience is the audience requested for the token when the
	// ServiceAccountReference does not set one. For AWS STS this is
	// "sts.amazonaws.com" by convention. The API server also defaults the
	// field, so this is only a backstop for objects that predate the default.
	defaultTokenAudience = "sts.amazonaws.com"
)

// serviceAccountTokenRetriever is an stscreds.IdentityTokenRetriever that
// mints a fresh token for the referenced ServiceAccount through the
// TokenRequest API on every read, so the AWS SDK's credential refreshes never
// pin an expired token.
type serviceAccountTokenRetriever struct {
	// ctx must be detached from the reconcile context that constructed this
	// retriever, for the same reason as xpWebIdentityTokenRetriever's: the
	// credential cache keeps the owning aws.CredentialsProvider alive across
	// reconciliations, and the SDK offers no way of passing the context of
	// the refresh that calls GetIdentityToken.
	ctx       context.Context
	kube      client.Client
	name      string
	namespace string
	audience  string
}

// newServiceAccountTokenRetriever returns a retriever minting tokens for the
// supplied ServiceAccount reference. The reference's namespace must already be
// resolved: the API rejects a ClusterProviderConfig without one, and the
// namespaced ProviderConfig has its own namespace enforced in
// enrichLocalSecretRefs.
func newServiceAccountTokenRetriever(ctx context.Context, kube client.Client, ref *v1beta1.ServiceAccountReference) (*serviceAccountTokenRetriever, error) {
	if ref == nil {
		return nil, errors.New(`spec.credentials.webIdentity.tokenConfig.serviceAccountRef must be set when the token source is "ServiceAccount"`)
	}
	if ref.Namespace == "" {
		return nil, errors.New("serviceAccountRef.namespace is not resolved")
	}
	audience := ref.Audience
	if audience == "" {
		audience = defaultTokenAudience
	}
	return &serviceAccountTokenRetriever{
		// detached from the reconcile's context on purpose, see the field's
		// documentation.
		ctx:       context.WithoutCancel(ctx),
		kube:      kube,
		name:      ref.Name,
		namespace: ref.Namespace,
		audience:  audience,
	}, nil
}

// readToken mints a token for the ServiceAccount under the supplied context.
func (r *serviceAccountTokenRetriever) readToken(ctx context.Context) ([]byte, error) {
	expirationSeconds := int64(tokenExpirationSeconds)
	tokenRequest := &authv1.TokenRequest{
		Spec: authv1.TokenRequestSpec{
			Audiences:         []string{r.audience},
			ExpirationSeconds: &expirationSeconds,
		},
	}
	sa := &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:      r.name,
			Namespace: r.namespace,
		},
	}
	if err := r.kube.SubResource("token").Create(ctx, sa, tokenRequest); err != nil {
		return nil, errors.Wrapf(err, "cannot create a token request for ServiceAccount %s/%s", r.namespace, r.name)
	}
	if tokenRequest.Status.Token == "" {
		return nil, errors.Errorf("received an empty token for ServiceAccount %s/%s", r.namespace, r.name)
	}
	return []byte(tokenRequest.Status.Token), nil
}

// GetIdentityToken mints the token through the retriever's detached context,
// which carries no deadline and no cancellation of its own, hence the hard
// timeout. This is the entry point the AWS SDK calls on a credential refresh.
func (r *serviceAccountTokenRetriever) GetIdentityToken() ([]byte, error) {
	ctx, cancel := context.WithTimeout(r.ctx, webIdentityTokenReadTimeout)
	defer cancel()
	return r.readToken(ctx)
}

// fingerprint returns the credential cache key component for the credentials
// derived from this retriever's tokens. The tokens themselves are minted fresh
// on every read, so unlike the other web identity token sources there is no
// out-of-spec credential material to digest: the ServiceAccount's identity and
// the requested audience fully determine the resulting credentials.
func (r *serviceAccountTokenRetriever) fingerprint() string {
	return fingerprintMaterial(fpDomainServiceAccountToken,
		[]byte(r.namespace), []byte(r.name), []byte(r.audience))
}
