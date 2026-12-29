// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	anycastiplist "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/anycastiplist"
	cachepolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/cachepolicy"
	distribution "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/distribution"
	fieldlevelencryptionconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/fieldlevelencryptionconfig"
	fieldlevelencryptionprofile "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/fieldlevelencryptionprofile"
	function "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/function"
	keygroup "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/keygroup"
	keyvaluestore "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/keyvaluestore"
	monitoringsubscription "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/monitoringsubscription"
	originaccesscontrol "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/originaccesscontrol"
	originaccessidentity "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/originaccessidentity"
	originrequestpolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/originrequestpolicy"
	publickey "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/publickey"
	realtimelogconfig "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/realtimelogconfig"
	responseheaderspolicy "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/responseheaderspolicy"
	vpcorigin "github.com/upbound/provider-aws/v2/internal/controller/namespaced/cloudfront/vpcorigin"
)

// Setup_cloudfront creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_cloudfront(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		anycastiplist.Setup,
		cachepolicy.Setup,
		distribution.Setup,
		fieldlevelencryptionconfig.Setup,
		fieldlevelencryptionprofile.Setup,
		function.Setup,
		keygroup.Setup,
		keyvaluestore.Setup,
		monitoringsubscription.Setup,
		originaccesscontrol.Setup,
		originaccessidentity.Setup,
		originrequestpolicy.Setup,
		publickey.Setup,
		realtimelogconfig.Setup,
		responseheaderspolicy.Setup,
		vpcorigin.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated_cloudfront creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated_cloudfront(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		anycastiplist.SetupGated,
		cachepolicy.SetupGated,
		distribution.SetupGated,
		fieldlevelencryptionconfig.SetupGated,
		fieldlevelencryptionprofile.SetupGated,
		function.SetupGated,
		keygroup.SetupGated,
		keyvaluestore.SetupGated,
		monitoringsubscription.SetupGated,
		originaccesscontrol.SetupGated,
		originaccessidentity.SetupGated,
		originrequestpolicy.SetupGated,
		publickey.SetupGated,
		realtimelogconfig.SetupGated,
		responseheaderspolicy.SetupGated,
		vpcorigin.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager_cloudfront registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager_cloudfront(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		anycastiplist.SetupWebhookWithManager,
		cachepolicy.SetupWebhookWithManager,
		distribution.SetupWebhookWithManager,
		fieldlevelencryptionconfig.SetupWebhookWithManager,
		fieldlevelencryptionprofile.SetupWebhookWithManager,
		function.SetupWebhookWithManager,
		keygroup.SetupWebhookWithManager,
		keyvaluestore.SetupWebhookWithManager,
		monitoringsubscription.SetupWebhookWithManager,
		originaccesscontrol.SetupWebhookWithManager,
		originaccessidentity.SetupWebhookWithManager,
		originrequestpolicy.SetupWebhookWithManager,
		publickey.SetupWebhookWithManager,
		realtimelogconfig.SetupWebhookWithManager,
		responseheaderspolicy.SetupWebhookWithManager,
		vpcorigin.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
