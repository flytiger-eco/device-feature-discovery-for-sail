# Device Feature Discovery for Sail

`device-feature-discovery-for-sail` discovers PPU devices through HGML and continuously
publishes hardware labels directly to its Kubernetes node. It does not require
Node Feature Discovery, a device-plugin restart, or any other companion
component.

## Features

- Independent runtime HGML binding (`dlopen`/`dlsym`), with no compile-time
  dependency on `libhgml.so` and no dependency on `go-hgml`.
- Whole-card product, count, memory, machine and driver-version labels.
- Fabric `clique` labels from `hgmlDeviceGetGpuFabricInfoV`.
- MIG `none`, `single`, and `mixed` label strategies.
- Configurable label prefix, MIG prefix, and complete per-label key overrides.
- Atomic merge patches that preserve unrelated node labels.
- One-shot, periodic, or infinite-sleep operation and SIGHUP refresh.
- A standalone key=value file output mode for debugging and testing.

## Build and test

Go 1.26.11 or newer is required. Linux with cgo is required for real HGML
calls; unit tests run without PPU hardware.

```bash
go test ./...
make build
make docker-build-linux-amd64
```

The container build always uses `deployments/docker/Dockerfile.v1`.

## Container images

GitHub Actions (`.github/workflows/release-docker.yml`) builds the image and
publishes it to `ghcr.io/flytiger-eco/device-feature-discovery-for-sail`:

- only the `main` branch and `v*` release tags pointing at main commits can
  publish images; manual `workflow_dispatch` runs are restricted to `main`
- every publish stamps exactly one immutable tag `<base-version>-<short-sha>`
  (e.g. `v0.2.0-3d75b62`), where the base version is the nearest git tag or,
  when no tag exists yet, the `VERSION` in the Makefile; no clean version tags
  and no rolling `latest`/`nightly` tags are published
- pull requests run a build-only check; require the `build` status check in
  the branch protection rule for `main` so a failing image build blocks
  merging

Pushing a `vX.Y.Z` tag additionally packages the Helm chart (stamped with the
exact image tag from the same run) and publishes it as an OCI artifact:

```bash
helm install dfd oci://ghcr.io/flytiger-eco/helm-charts/device-feature-discovery-for-sail --version X.Y.Z
```

The same tarball is also attached to the GitHub Release `vX.Y.Z` for manual
downloads.

The final image stage runs `apt-get upgrade -y`. Every image must pass a
Trivy scan (no fixable CRITICAL/HIGH vulnerabilities) before it is published,
and release image tags are immutable: re-running a release build for an
already published tag fails instead of overwriting it.

## Label configuration

The default prefix is `ppu`, producing labels such as:

```text
ppu.product=PPU-X
ppu.count=8
ppu.memory=98304
ppu.driver-version.full=1.12.16
ppu.clique=01234567-89AB-CDEF-0123-456789ABCDEF.1234
```

This prefix is not hardcoded. For example:

```bash
device-feature-discovery-for-sail --label-prefix=example.com/accelerator
# example.com/accelerator.count, example.com/accelerator.product, ...

device-feature-discovery-for-sail --label-prefix=ppu
# ppu.count, ppu.product, ...
```

An override is a complete final key and can use any legal Kubernetes format:

```bash
device-feature-discovery-for-sail \
  --label-prefix=example.com/accelerator \
  --label-override=count=example.com/ppu_count \
  --label-override=timestamp=discovery-time
```

The logical names available for overrides are:

```text
timestamp, machine, product, count, replicas, sharing-strategy, memory,
driver-version.full, driver-version.major, driver-version.minor,
driver-version.revision, mig.capable, mig.strategy, clique
```

Mixed MIG profiles use `--mig-label-prefix` (default `<label-prefix>.mig`).
Every generated key and value is validated before the node is patched.

## Command line

```text
--output-mode=node|file            (default node)
--node-name=NODE_NAME              (required in node mode)
--label-prefix=PREFIX
--mig-label-prefix=PREFIX
--label-override=NAME=KEY          (repeatable)
--hgml-lib-path=FILE_OR_DIRECTORY  (repeatable)
--mig-strategy=none|single|mixed
--fail-on-init-error=true|false
--oneshot
--no-timestamp
--sleep-interval=60s|infinite
--output-file=/var/lib/device-feature-discovery-for-sail/labels
--machine-type-file=/sys/class/dmi/id/product_name
--kubeconfig=PATH                  (optional; otherwise in-cluster config)
```

All options have corresponding `PFD_*` environment variables. `NODE_NAME` is
normally injected through the downward API.

HGML lookup defaults to `/host/usr/lib64`, `/host/usr/lib`, and finally the
path `/opt/ppu/lib/libhgml.so`. The image does not bundle `libhgml.so`; the
final path is available only when mounted explicitly. A matching node-provided
`libuki.so` is preloaded when available.

## Helm deployment

```bash
helm upgrade --install device-feature-discovery-for-sail \
  ./deployments/helm/device-feature-discovery-for-sail \
  --namespace device-feature-discovery-for-sail --create-namespace \
  --set image.repository=REGISTRY/device-feature-discovery-for-sail \
  --set image.tag=TAG
```

By default, the chart selects nodes carrying the neutral opt-in label
`ppu=true`. Override `nodeSelector` or `affinity` to match the target
environment. Every label key is configurable. The ServiceAccount only receives
`nodes get` and `nodes patch` permissions.

To use file mode instead:

```bash
helm upgrade --install device-feature-discovery-for-sail \
  ./deployments/helm/device-feature-discovery-for-sail \
  --set discovery.outputMode=file
```

## Failure behavior

With `fail-on-init-error=true` (the default), HGML initialization or device
discovery errors cause the pod to fail and retry. With it set to `false`, the
process publishes only common labels and retries discovery on the next pass.
Node labels are intentionally retained across pod termination and rollouts.

## License

Copyright 2026 flytiger.

device-feature-discovery-for-sail is developed by flytiger and licensed under the Apache
License, Version 2.0. Third-party components retain their original licenses;
see `NOTICE` for the component inventory.
