#!/bin/bash
#
# Copyright Confidential Containers Contributors
# SPDX-License-Identifier: Apache-2.0
#
# Runs as root on a cluster node. Make containerd pull images named
# ALIAS/... from the registry at URL.
#
# Usage: configure_node_registry.sh ALIAS URL
#
set -euo pipefail

alias="$1"
url="$2"
containerd_dir="/etc/containerd"
registry_image="${REGISTRY_IMAGE:-docker.io/library/registry@sha256:5632e29d4a6e320ed59c1a137df0eb5180f5902d27f737f7ff0e337b5c4efa04}" # registry:3

mkdir -p "${containerd_dir}/certs.d/${alias}"
# "server" points to the same registry, so there is no fallback to https://ALIAS
cat > "${containerd_dir}/certs.d/${alias}/hosts.toml" <<EOF
server = "${url}"

[host."${url}"]
  capabilities = ["pull", "resolve"]
EOF

# containerd's default configuration imports conf.d/*.toml
mkdir -p "${containerd_dir}/conf.d"
cat > "${containerd_dir}/conf.d/ci-registry.toml" <<EOF
version = 3

[plugins."io.containerd.cri.v1.images".registry]
  config_path = "${containerd_dir}/certs.d"
EOF

systemctl restart containerd
