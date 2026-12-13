---
title: Environment Variables
description: Understanding environment variables in TxPack
---

Some parts of the build can be configured with environment variables. These are
often prefixed with `TXPACK_`.

## Build Configuration

Variables that impact build configuration are *not* read from the process
environment and must be specified explicitly with `--env` when using the
TxPack CLI.

| Name                           | Description                                                                                                                                                                     |
| :----------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `TXPACK_BUILD_CMD`           | Set the command to run for the build step. This overwrites any commands that come from providers                                                                                |
| `TXPACK_INSTALL_CMD`         | Set the command to run for the install step. This overwrites any commands that come from providers. All files are copied to the root of the project before running the command. |
| `TXPACK_START_CMD`           | Set the command to run when the container starts                                                                                                                                |
| `TXPACK_PACKAGES`            | Install additional Mise packages. In the format `pkg[@version]`. The version is optional; if not provided, the latest version is used. Allows list.                             |
| `TXPACK_BUILD_APT_PACKAGES`  | Install additional Apt packages during build. Allows list.                                                                                                                      |
| `TXPACK_DEPLOY_APT_PACKAGES` | Install additional Apt packages in the final image. Allows list.                                                                                                                |
| `TXPACK_DISABLE_CACHES`      | Disable cache mounts defined in the top-level [`caches`](/config/file#caches) map, or `*` for all. Allows list. Layer caching is unaffected.                                     |

Variables which allow a list use space-separated values. For example:

```sh
txpack build --env 'TXPACK_PACKAGES=pipx:httpie jq@latest' .
txpack build --env 'TXPACK_DISABLE_CACHES=gradle maven' .
```

To configure more parts of the build, it is recommended to use a [config file](/config/file).

## Global Options

These environment variables affect the behavior of TxPack:

They are read directly from TxPack's process environment; do not pass them
with `--env`.

| Name                      | Description                                                                 |
| :------------------------ | :-------------------------------------------------------------------------- |
| `FORCE_COLOR`             | Force colored output even when not in a TTY                                 |
| `TXPACK_VERBOSE`        | Enable verbose logging (equivalent to the `--verbose` flag)                 |
