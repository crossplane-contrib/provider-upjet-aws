#!/usr/bin/env bash
set -aeuo pipefail

# SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

# Add an entry to the created prefix list, so that the provider modifies it at
# the version it observed. upjet sets the Test condition only when the resource
# has no diff and never resets it, so the conditions are cleared after the
# change and the assertion waits for the provider to apply it.
resource="managedprefixlist.ec2.aws.m.upbound.io/inline-entries"

${KUBECTL} -n upbound-system wait "${resource}" --for=condition=Test --timeout=10m
${KUBECTL} -n upbound-system patch "${resource}" --type=merge -p '{"spec":{"forProvider":{"entry":[{"cidr":"10.0.1.0/24","description":"Primary"},{"cidr":"10.0.2.0/24","description":"Secondary"}]}}}'
${KUBECTL} -n upbound-system --subresource=status patch "${resource}" --type=merge -p '{"status":{"conditions":[]}}'
