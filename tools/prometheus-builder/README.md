### Prometheus-Builder

This is used for building prometheus binaries from Pull Requests and running them on containers.  
Prombench uses this to build binaries for the Pull Request being benchmarked.

### Building Docker Image

To build the Docker image for `prometheus-builder`:

```
docker build -t prominfra/prometheus-builder:master .
```

### Benchmark a profile-guided build

Mount a representative Prometheus CPU profile read-only in the
`prometheus-builder` init container. Set its `PGO_PROFILE` environment variable
to the absolute path of the mounted file, for example:

```yaml
env:
  - name: PGO_PROFILE
    value: /profiles/prometheus.pprof
volumeMounts:
  - name: profiles
    mountPath: /profiles
    readOnly: true
```

Add these entries to the existing environment and mounts and provide a pod
volume named `profiles`. Use a CPU profile in Go pprof format collected from a
representative workload. The builder copies it to
`cmd/prometheus/default.pgo`, which the Go compiler picks up automatically.

For a baseline, run the same PR and workload without `PGO_PROFILE`. Check that
the PR does not already include a `default.pgo` file. Compare the two PR builds
under the same load. The release container is unchanged.
