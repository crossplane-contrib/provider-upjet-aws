// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	datacellsfilter "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/datacellsfilter"
	datalakesettings "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/datalakesettings"
	identitycenterconfiguration "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/identitycenterconfiguration"
	lftag "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/lftag"
	lftagexpression "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/lftagexpression"
	optin "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/optin"
	permissions "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/permissions"
	resource "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/resource"
	resourcelftagattachment "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/resourcelftagattachment"
	resourcelftags "github.com/upbound/provider-aws/v2/internal/controller/namespaced/lakeformation/resourcelftags"
)

// Setup_lakeformation creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_lakeformation(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		datacellsfilter.Setup,
		datalakesettings.Setup,
		identitycenterconfiguration.Setup,
		lftag.Setup,
		lftagexpression.Setup,
		optin.Setup,
		permissions.Setup,
		resource.Setup,
		resourcelftagattachment.Setup,
		resourcelftags.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated_lakeformation creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated_lakeformation(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		datacellsfilter.SetupGated,
		datalakesettings.SetupGated,
		identitycenterconfiguration.SetupGated,
		lftag.SetupGated,
		lftagexpression.SetupGated,
		optin.SetupGated,
		permissions.SetupGated,
		resource.SetupGated,
		resourcelftagattachment.SetupGated,
		resourcelftags.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager_lakeformation registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager_lakeformation(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		datacellsfilter.SetupWebhookWithManager,
		datalakesettings.SetupWebhookWithManager,
		identitycenterconfiguration.SetupWebhookWithManager,
		lftag.SetupWebhookWithManager,
		lftagexpression.SetupWebhookWithManager,
		optin.SetupWebhookWithManager,
		permissions.SetupWebhookWithManager,
		resource.SetupWebhookWithManager,
		resourcelftagattachment.SetupWebhookWithManager,
		resourcelftags.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
