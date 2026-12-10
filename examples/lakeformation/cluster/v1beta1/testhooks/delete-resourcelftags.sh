#!/usr/bin/env bash
set -aeuo pipefail

# SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

# Delete ResourceLFTags before the Glue database: its Terraform Read fails once the database is gone, which blocks deletion.
${KUBECTL} delete resourcelftags.lakeformation.aws.upbound.io/resourcelftags --wait=true --timeout=10m
