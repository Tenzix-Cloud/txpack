---
title: Configuration Options
description: Ways to configure TxPack and how config affects build plans
---

Users can configure TxPack in a few different ways:

- [CLI flags](/reference/cli)
- [Environment variables](/config/environment-variables)
- [`txpack.json` config file](/config/file)
- [Mise configuration](/config/mise)

CLI flags, environment variables, and `txpack.json` are merged and then
applied to the generate context. Mise configuration files, such as
`mise.toml`, are also detected and used to configure tool versions, install
additional tools, set environment variables, and customize Mise behavior in
the generated image.

Everything that affects a part of the build plan _should_ be configurable.
Config affects the generate context rather than the plan itself as it allows
TxPack to perform optimizations after the config is applied. It also allows
the user config format to be abstracted at a higher level compared to the
relatively low level build plan schema.

## Migrating from Railpack

TxPack is a fork of Railpack. Projects configured for Railpack keep working,
because the old names are read when the TxPack name is not set:

| TxPack             | Railpack fallback    |
| :----------------- | :------------------- |
| `txpack.json`      | `railpack.json`      |
| `TXPACK_*`         | `RAILPACK_*`         |
| `txpack-plan.json` | `railpack-plan.json` |

If both names are present, only the TxPack one is used.

Names that TxPack writes have no fallback. Update anything that reads the
`RAILPACK_VERSION` and `RAILPACK_BUILT_AT` runtime variables, or the
`railpackVersion` field in the `--info-out` file, to `TXPACK_VERSION`,
`TXPACK_BUILT_AT`, and `txpackVersion`.

## Configuration and Build Plans

`txpack.json` is a user-authored configuration file. It describes changes to
the generated build, but it is not a complete build plan.

TxPack combines `txpack.json`, CLI options, environment variables, Mise
configuration, and information detected from the application source to
generate a complete build plan. The `txpack prepare` command can serialize
this plan to a file commonly named `txpack-plan.json`.

The generated `txpack-plan.json` is a lower-level artifact consumed by the
[BuildKit frontend](/platforms/buildkit-frontend). It is the compiled output of
the planning process, not another `txpack.json` input. The two files have
different schemas and are not interchangeable.
