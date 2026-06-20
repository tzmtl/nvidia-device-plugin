# Downstream NVIDIA Device Plugin App-Profile CDI Patch

This branch carries the Kubernetes device-plugin side of the downstream
NVIDIA application-profile fix for CDI graphics workloads.

In GPU Operator deployments, the device plugin usually owns the generated node
CDI spec for `nvidia.com/gpu` devices. A patched container-toolkit image is not
enough if the device plugin still vendors toolkit code that does not emit the
application-profile CDI hook. This branch keeps the generated CDI spec aligned
with the patched toolkit hook:

```text
nvidia-cdi-hook update-nvidia-application-profile --gpu-minor <minor>
```

The goal is a coherent one-GPU graphics view for the allocated GPU. Do not solve
this by exposing peer `/dev/nvidiaN` nodes, by relying on
`NVIDIA_VISIBLE_DEVICES`, or by reviving the older procfs-masking patch.

## Patch Contract

- Vendor toolkit discovery code that can emit the NVIDIA application-profile
  hook.
- Ensure full-GPU CDI devices include a create-container hook with the assigned
  GPU minor number.
- Keep the hook scoped to full GPUs unless MIG graphics semantics are
  explicitly revalidated.
- Keep device-plugin and GFD images in sync when the operator chart uses the
  same image for both operands.

## Patch Map

The downstream delta is currently in vendored toolkit files:

- `vendor/github.com/NVIDIA/nvidia-container-toolkit/internal/discover/application_profile.go`
- `vendor/github.com/NVIDIA/nvidia-container-toolkit/internal/discover/hooks.go`
- `vendor/github.com/NVIDIA/nvidia-container-toolkit/internal/platform-support/dgpu/application-profile.go`
- `vendor/github.com/NVIDIA/nvidia-container-toolkit/internal/platform-support/dgpu/dgpu.go`

If the toolkit patch changes, refresh these vendored files or update the
vendored toolkit dependency so the device-plugin-generated CDI spec stays
compatible with the patched `nvidia-cdi-hook` binary.

## Build And Test

Run the normal repository tests before building images:

```sh
make test
```

The focused test surface for this patch is:

```sh
go test ./cmd/... ./internal/... ./api/...
```

Build the image with the upstream container Makefile:

```sh
make -f deployments/container/Makefile \
  IMAGE_NAME=<registry>/<repository>/k8s-device-plugin \
  VERSION=<device-plugin-version> \
  IMAGE_TAG=<device-plugin-version> \
  PUSH_ON_BUILD=true \
  build
```

Some GPU Operator versions require the device-plugin and GFD containers to have
shell tooling or a specific entrypoint shape. If the built image does not match
the chart's command expectations, publish a small compatibility wrapper and
verify both operands after deployment.

## Runtime Validation

On an NVIDIA node using the patched device plugin, inspect the generated CDI
spec. It is commonly written under `/var/run/cdi/`, but the exact file name is
runtime and configuration dependent.

Each assigned full-GPU device entry should contain a create-container hook with:

```text
nvidia-cdi-hook update-nvidia-application-profile --gpu-minor <minor>
```

Then recreate one-GPU graphics pods so they pick up the new CDI spec. Inside
each pod, verify that:

- `/etc/nvidia/nvidia-application-profiles-rc.d/10-container.conf` exists.
- `EGLVisibleDGPUDevices` matches the allocated GPU minor bit.
- A Vulkan WSI probe reports `presentSupport=YES` and can create a swapchain.

## Porting To New Upstream

When moving to a future device-plugin branch or tag:

1. Check whether upstream toolkit and device plugin already include equivalent
   app-profile CDI hook support.
2. If upstream has the fix, prefer a clean dependency/vendor update and drop the
   downstream vendored delta after validation.
3. If upstream does not have the fix, port the toolkit patch first, then refresh
   this repository's vendored toolkit files from that patched toolkit tree.
4. Run `make vendor` or the upstream module/vendor check used by the target
   branch.
5. Run tests, build the image, and inspect the generated node CDI spec before
   starting workload validation.

Keep private registry names, cluster names, kubeconfigs, and deployment values
out of this repository.
