// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package chime

import (
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/upjet/v2/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Configure adds configurations for the chime group.
func Configure(p *config.Provider) {
	for _, name := range []string{"aws_chime_voice_connector", "aws_chime_voice_connector_group"} {
		p.AddResourceConfigurator(name, func(r *config.Resource) {
			// AWS assigns the ID, so the external name is not deterministic.
			// metadata.name still fills the name argument before Create.
			r.ExternalName.DisableNameInitializer = true
			r.InitializerFns = append(r.InitializerFns, func(c client.Client) managed.Initializer {
				return managed.NewNameAsExternalName(c)
			})
		})
	}
}
