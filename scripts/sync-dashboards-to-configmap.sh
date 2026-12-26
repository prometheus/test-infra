#!/usr/bin/env bash

set -e

# Validate all dashboards before replacing the generated ConfigMap.
for file in prombench/manifests/cluster-infra/dashboards/*; do
    [ -e "$file" ] || continue
    if ! python3 - "$file" <<'PY'
import json
import sys

def reject_constant(value):
    raise ValueError(f"Invalid JSON constant: {value}")

with open(sys.argv[1], encoding="utf-8") as dashboard:
    # Avoid Python's integer digit limit; validation does not need numeric values.
    json.load(dashboard, parse_constant=reject_constant, parse_int=str)
PY
    then
        printf 'Failed to validate dashboard: %s\n' "$file" >&2
        exit 1
    fi
done

echo 'apiVersion: v1' > prombench/manifests/cluster-infra/grafana_dashboard_dashboards_noparse.yaml
echo 'kind: ConfigMap' >> prombench/manifests/cluster-infra/grafana_dashboard_dashboards_noparse.yaml
echo 'metadata:' >> prombench/manifests/cluster-infra/grafana_dashboard_dashboards_noparse.yaml
echo '  name: grafana-dashboards' >> prombench/manifests/cluster-infra/grafana_dashboard_dashboards_noparse.yaml
echo '  annotations:' >> prombench/manifests/cluster-infra/grafana_dashboard_dashboards_noparse.yaml
echo '    kubectl.kubernetes.io/last-applied-configuration: "-"' >> prombench/manifests/cluster-infra/grafana_dashboard_dashboards_noparse.yaml
echo 'data:' >> prombench/manifests/cluster-infra/grafana_dashboard_dashboards_noparse.yaml

# Loop over files in prombench/manifests/cluster-infra/dashboards.
for file in $(ls prombench/manifests/cluster-infra/dashboards); do
    # Read the file content.
    content=$(cat prombench/manifests/cluster-infra/dashboards/$file)
    echo "  $file: |" >> prombench/manifests/cluster-infra/grafana_dashboard_dashboards_noparse.yaml
    echo "$content" | sed 's/^/    /' >> prombench/manifests/cluster-infra/grafana_dashboard_dashboards_noparse.yaml
done
