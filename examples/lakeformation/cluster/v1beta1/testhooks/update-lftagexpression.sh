#!/usr/bin/env bash
set -aeuo pipefail

# SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

# Update test as a post-assert hook: uptest v2.2.0 breaks the update-parameter annotation (crossplane/uptest#66).
mr=lftagexpression.lakeformation.aws.upbound.io/lftagexpression
want="updated by uptest"

${KUBECTL} --subresource=status patch "${mr}" --type=merge -p '{"status":{"conditions":[]}}'
${KUBECTL} patch "${mr}" --type=merge -p '{"spec":{"forProvider":{"description":"updated by uptest"}}}'
${KUBECTL} wait "${mr}" --for=condition=Test --timeout=10m
for _ in $(seq 60); do
  got=$(${KUBECTL} get "${mr}" -o jsonpath='{.status.atProvider.description}')
  [ "${got}" = "${want}" ] && exit 0
  sleep 10
done
echo "atProvider.description = ${got}, want ${want}" >&2
exit 1
