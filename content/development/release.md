---
title: "Release"
weight: 2
---

# Release

Releases are cut by pushing a git tag. A GitHub Actions workflow
(`.github/workflows/release.yml`) then does everything automatically:

1. Builds and pushes both controller images to GHCR, tagged with the release
   version: `ghcr.io/<owner>/cluster-api-virtual-control-plane:vX.Y.Z` and
   `ghcr.io/<owner>/cluster-api-virtual-infrastructure:vX.Y.Z`
2. Assembles the release assets into `out/` (`make release VERSION=vX.Y.Z`)
3. Creates a GitHub release named after the tag and attaches the assets

## Cutting a release

```shell
# If this is a new minor series (e.g. v0.1.0), add it to metadata.yaml first:
#   releaseSeries:
#   - major: 0
#     minor: 1
#     contract: v1beta2

git tag v0.0.1
git push origin v0.0.1
```

Then watch the **Release** workflow under Actions. When it finishes, the
GitHub release `v0.0.1` contains:

| Asset | Purpose |
|---|---|
| `control-plane-components.yaml` | Control plane provider install manifests (image pinned to the tag) |
| `infrastructure-components.yaml` | Infrastructure provider install manifests (image pinned to the tag) |
| `metadata.yaml` | clusterctl metadata (release series → CAPI contract) |
| `cluster-template-virtual.yaml` | Sample template for a basic virtual cluster |
| `cluster-template-virtual-ha.yaml` | Sample template with a HA control plane |

## Using a release

`clusterctl init` does not accept full URLs directly, so register the
versioned release assets in `~/.cluster-api/clusterctl.yaml` (same as in
[Installation]({{< relref "getting-started/installation" >}}), but with the
tag-pinned URLs):

```yaml
providers:
  - name: virtual-control-plane
    type: ControlPlaneProvider
    url: https://github.com/salasberryfin/cluster-api-provider-virtual/releases/download/v0.0.1/control-plane-components.yaml
  - name: virtual-infrastructure
    type: InfrastructureProvider
    url: https://github.com/salasberryfin/cluster-api-provider-virtual/releases/download/v0.0.1/infrastructure-components.yaml
```

```shell
clusterctl init \
  --control-plane virtual-control-plane \
  --infrastructure virtual-infrastructure
```

Or generate a cluster from the attached template:

```shell
clusterctl generate cluster my-cluster \
  --from https://github.com/salasberryfin/cluster-api-provider-virtual/releases/download/v0.0.1/cluster-template-virtual.yaml \
  > my-cluster.yaml
```

## Local dry run

You can build the same assets locally without pushing a tag:

```shell
make release VERSION=v0.0.1   # writes out/
make clean-release            # removes out/
```
