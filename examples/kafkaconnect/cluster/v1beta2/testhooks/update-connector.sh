#!/usr/bin/env bash
set -aeuo pipefail

# SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

# The Connector needs the broker string of the MSK cluster created next to it,
# which exists only after the cluster is ready, so the Connector starts paused.
# Fill in the plaintext broker string and resume it. Then switch it to the
# second custom plugin and worker configuration, which MSK Connect updates in
# place. upjet sets the Test condition only when the resource has no diff and
# never resets it, so the conditions are cleared after the change and the
# assertion waits for the provider to apply it.
connector="connector.kafkaconnect.aws.upbound.io/connector"
cluster="cluster.kafka.aws.upbound.io/example"

${KUBECTL} wait "${cluster}" --for=condition=Ready --timeout=60m
brokers="$(${KUBECTL} get "${cluster}" -o jsonpath='{.status.atProvider.bootstrapBrokers}')"
test -n "${brokers}"
${KUBECTL} patch "${connector}" --type=merge -p "{\"spec\":{\"forProvider\":{\"kafkaCluster\":{\"apacheKafkaCluster\":{\"bootstrapServers\":\"${brokers}\"}}}}}"
${KUBECTL} annotate "${connector}" crossplane.io/paused-

${KUBECTL} wait "${connector}" --for=condition=Test --timeout=50m
${KUBECTL} patch "${connector}" --type=merge -p '{"spec":{"forProvider":{"plugin":[{"customPlugin":{"arnRef":{"name":"example-updated"},"revision":1}}],"workerConfiguration":{"arn":null,"arnRef":{"name":"connector-updated"},"arnSelector":null,"revision":1}}}}'
${KUBECTL} --subresource=status patch "${connector}" --type=merge -p '{"status":{"conditions":[]}}'
