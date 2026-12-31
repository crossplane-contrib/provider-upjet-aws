// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

//go:build codegen

package config

import _ "embed"

// providerMetadata is embedded in the code generator only (-tags codegen):
// provider binaries never read its 8 MiB.
//
//go:embed provider-metadata.yaml
var providerMetadata []byte
