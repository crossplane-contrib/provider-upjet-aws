#!/usr/bin/env bash
set -aeuo pipefail

# SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

# Update test as a post-assert hook: uptest v2.2.0 breaks the update-parameter annotation (crossplane/uptest#66).
mr=datacellsfilter.lakeformation.aws.m.upbound.io/datacellsfilter
want="amount > 20"

${KUBECTL} -n upbound-system --subresource=status patch "${mr}" --type=merge -p '{"status":{"conditions":[]}}'
${KUBECTL} -n upbound-system patch "${mr}" --type=merge -p '{"spec":{"forProvider":{"tableData":{"rowFilter":{"filterExpression":"amount > 20"}}}}}'
${KUBECTL} -n upbound-system wait "${mr}" --for=condition=Test --timeout=10m
for _ in $(seq 60); do
  got=$(${KUBECTL} -n upbound-system get "${mr}" -o jsonpath='{.status.atProvider.tableData.rowFilter.filterExpression}')
  [ "${got}" = "${want}" ] && exit 0
  sleep 10
done
echo "atProvider.tableData.rowFilter.filterExpression = ${got}, want ${want}" >&2
exit 1
