#!/usr/bin/env bash
set -euo pipefail

helper_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
mkdir -p "${helper_dir}/bin"
base_url="${ZHIOPS_KVM_HELPER_BASE_URL:-https://github.com/qq563778000-lgtm/zhi-ops/releases/download/assets-v1}"

for arch in amd64 arm64; do
    target="${helper_dir}/bin/zhiops-kvm-${arch}"
    if [ -s "${target}" ]; then
        continue
    fi
    download="${target}.download"
    trap 'rm -f "${download}"' EXIT
    curl --fail --location --retry 3 --connect-timeout 15 --max-time 300 \
        "${base_url%/}/zhiops-kvm-${arch}" \
        --output "${download}"
    test -s "${download}"
    chmod 755 "${download}"
    mv "${download}" "${target}"
done
