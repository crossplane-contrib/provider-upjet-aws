#!/usr/bin/env bash
set -euo pipefail

# SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

mr=secretversion.secretsmanager.aws.upbound.io/example
version() {
  ${KUBECTL} get "${mr}" -o jsonpath='{.status.atProvider.versionId}'
}

previous=$(version)
test -n "${previous}"
# Leave the managed resource untouched. A Secret event should trigger the
# update well before the normal ten-minute poll.
${KUBECTL} -n upbound-system patch secret example-secret-version --type=merge \
  -p '{"stringData":{"mystery":"rotated-dummysecretdata"}}'

for ((i = 0; i < 60; i++)); do
  current=$(version)
  if [[ -n "${current}" && "${current}" != "${previous}" ]]; then
    ${KUBECTL} wait "${mr}" --for=condition=Synced --timeout=2m
    exit 0
  fi
  sleep 2
done
echo "SecretVersion did not publish a new version after the source Secret changed" >&2
exit 1
