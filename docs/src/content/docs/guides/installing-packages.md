---
title: Installing Additional Packages
description: Learn how to install additional packages in your build
---

TxPack supports installing additional versioned packages from
[Mise](https://mise.jdx.dev/), or packages from Apt.

## Mise

You can set the `TXPACK_PACKAGES` environment variable to install additional
packages from Mise.

For example, this installs the latest versions of Node and Bun, and Python 3.10.

```bash
TXPACK_PACKAGES="node bun@latest python@3.10"
```

You can find a list of available packages in the [Mise registry](https://mise.jdx.dev/registry.html).

## Apt

Apt packages are split into those needed for the build and those needed at
runtime.

You can set the `TXPACK_BUILD_APT_PACKAGES` and
`TXPACK_DEPLOY_APT_PACKAGES` environment variables to customize the Apt
packages installed during the build and deployment steps respectively.

In this example, we install `build-essential` during the build step and `ffmpeg`
at runtime while retaining packages TxPack adds automatically.

```bash
TXPACK_BUILD_APT_PACKAGES="... build-essential"
TXPACK_DEPLOY_APT_PACKAGES="... ffmpeg"
```

The `...` entry extends TxPack's generated package list. Without it, the
configured list replaces the packages TxPack specifies:

```json5 title="txpack.json"
{
  "$schema": "https://raw.githubusercontent.com/Tenzix-Cloud/txpack/main/txpack.schema.json",
  "buildAptPackages": ["...", "build-essential"],
  "deploy": {
    "aptPackages": ["...", "ffmpeg"]
  }
}
```

To intentionally replace TxPack's runtime packages, omit `...`:

```json5 title="txpack.json"
{
  "$schema": "https://raw.githubusercontent.com/Tenzix-Cloud/txpack/main/txpack.schema.json",
  "deploy": {
    "aptPackages": ["ffmpeg"]
  }
}
```
