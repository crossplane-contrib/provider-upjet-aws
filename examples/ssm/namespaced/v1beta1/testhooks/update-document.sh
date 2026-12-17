#!/usr/bin/env bash
set -euo pipefail

# SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

# uptest v2.2.0 corrupts update-parameter JSON (crossplane/uptest#66).
mr=document.ssm.aws.m.upbound.io/example-document-namespaced
latest=$(${KUBECTL} -n upbound-system get "${mr}" -o jsonpath='{.status.atProvider.latestVersion}')
if [[ ! "${latest}" =~ ^[1-9][0-9]*$ ]]; then
  echo "Expected a numeric latestVersion for ${mr}, got '${latest}'" >&2
  exit 1
fi
next=$((latest + 1))

${KUBECTL} -n upbound-system patch "${mr}" --type=merge -p 'spec:
  forProvider:
    content: |
      {
        "schemaVersion": "2.2",
        "description": "Check IP configuration on a Linux instance.",
        "mainSteps": [
          {
            "action": "aws:runShellScript",
            "name": "checkIP",
            "inputs": {"runCommand": ["ip addr"]}
          }
        ]
      }'

# The Test condition can still be true from creation. Wait for the new version
# to be published and promoted before accepting the update.
${KUBECTL} -n upbound-system wait "${mr}" --for=jsonpath='{.status.atProvider.latestVersion}'="${next}" --timeout=10m
${KUBECTL} -n upbound-system wait "${mr}" --for=jsonpath='{.status.atProvider.defaultVersion}'="${next}" --timeout=10m
