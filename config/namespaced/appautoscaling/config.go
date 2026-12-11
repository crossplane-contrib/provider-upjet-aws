// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package appautoscaling

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/upbound/provider-aws/v2/config/diffutils"
)

// Configure adds configurations for the appautoscaling group.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("aws_appautoscaling_target", func(r *config.Resource) {
		r.TerraformCustomDiff = diffutils.SuppressTagsDiffWithoutARN
	})
}
