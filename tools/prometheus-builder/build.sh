#!/bin/bash

DIR="/go/src/github.com/prometheus/prometheus"

if [[ -z $PR_NUMBER || -z $VOLUME_DIR || -z $GITHUB_ORG || -z $GITHUB_REPO ]]; then
    echo "ERROR:: environment variables not set correctly"
    exit 1;
fi

cleanup() {
    # Remove source tree, node_modules, and Go/pnpm caches before exiting.
    # Kubernetes keeps exited initContainer writable layers alive for the pod
    # lifetime, so leaving ~240k build files causes containerd's snapshotsSyncer
    # to burn ~0.25 CPU cores walking them every 10s on the PR benchmark node.
    local gocache gomodcache
    gocache=$(go env GOCACHE 2>/dev/null || true)
    gomodcache=$(go env GOMODCACHE 2>/dev/null || true)
    rm -rf "$DIR" /root/.cache /root/.local /root/.npm ${gocache:+"$gocache"} ${gomodcache:+"$gomodcache"}
}
trap cleanup EXIT

# Clone the repository with a shallow clone
echo ">> Cloning repository $GITHUB_ORG/$GITHUB_REPO (shallow clone)"
if ! git clone --depth 1 https://github.com/$GITHUB_ORG/$GITHUB_REPO.git $DIR; then
    echo "ERROR:: Cloning of repo $GITHUB_ORG/$GITHUB_REPO failed"
    exit 1;
fi

cd $DIR || exit 1

echo ">> Fetching Pull Request $GITHUB_ORG/$GITHUB_REPO/pull/$PR_NUMBER"
if ! git fetch origin pull/$PR_NUMBER/head:pr-branch; then
    echo "ERROR:: Fetching of PR $PR_NUMBER failed"
    exit 1;
fi

git checkout pr-branch || exit 1

# Go automatically uses default.pgo in the main package directory.
if [[ -n ${PGO_PROFILE:-} ]]; then
    if [[ ! -f "$PGO_PROFILE" || ! -s "$PGO_PROFILE" ]]; then
        echo "ERROR:: PGO_PROFILE must point to a non-empty CPU profile" >&2
        exit 1
    fi
    echo ">> Building Prometheus with CPU profile $PGO_PROFILE"
    cp "$PGO_PROFILE" cmd/prometheus/default.pgo || exit 1
fi

echo ">> Creating prometheus binaries"
if ! make build PROMU_BINARIES="prometheus"; then
    echo "ERROR:: Building of binaries failed"
    exit 1;
fi

echo ">> Copy files to volume"
cp prometheus               $VOLUME_DIR/prometheus
