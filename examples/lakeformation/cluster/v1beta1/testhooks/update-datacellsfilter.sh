#!/usr/bin/env bash
set -aeuo pipefail

# SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

# Update test as a post-assert hook: uptest v2.2.0 breaks the update-parameter annotation (crossplane/uptest#66).
mr=datacellsfilter.lakeformation.aws.upbound.io/datacellsfilter
want="amount > 20"

${KUBECTL} --subresource=status patch "${mr}" --type=merge -p '{"status":{"conditions":[]}}'
${KUBECTL} patch "${mr}" --type=merge -p '{"spec":{"forProvider":{"tableData":{"rowFilter":{"filterExpression":"amount > 20"}}}}}'
${KUBECTL} wait "${mr}" --for=condition=Test --timeout=10m
for _ in $(seq 60); do
  got=$(${KUBECTL} get "${mr}" -o jsonpath='{.status.atProvider.tableData.rowFilter.filterExpression}')
  [ "${got}" = "${want}" ] && exit 0
  sleep 10
done
echo "atProvider.tableData.rowFilter.filterExpression = ${got}, want ${want}" >&2
exit 1
