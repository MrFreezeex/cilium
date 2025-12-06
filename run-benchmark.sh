#!/usr/bin/env bash
# This file was not reviewed by a human before submission

set -euo pipefail

run_step() {
  local title="$1"
  shift

  echo
  echo "============================================================"
  echo "$title"
  echo "Command: $*"
  echo "============================================================"
  "$@"
}

for services in 10 50 100 500 1000 5000 10000 50000; do
  for endpointsPerService in 10 100 500 1000 2000 5000; do
    if (( services * endpointsPerService > 1000000 )); then
      continue
    fi
    for mode in clusterservice clusterendpointslice; do
      run_step "ClusterMesh: $services services, $endpointsPerService endpoints each, $mode" \
        go run ./pkg/clustermesh/benchmark/cmd -services "$services" -endpoints-per-service "$endpointsPerService" \
          -iterations 5 -mode "$mode"
    done
  done
done

echo
echo "All benchmark commands completed."
