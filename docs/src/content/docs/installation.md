---
title: Installation
description: How to install TxPack
---

TxPack is available as a CLI tool. The latest release is available [on
GitHub](https://github.com/Tenzix-Cloud/txpack/releases).

The BuildKit frontend is available as a [Docker image on
GHCR](https://github.com/Tenzix-Cloud/txpack/pkgs/container/txpack-frontend).

## Mise

We love mise, and you can install TxPack using mise:

```sh
mise use github:Tenzix-Cloud/txpack@latest
```

## Curl

Download TxPack from GH releases and install automatically

```sh
curl -sSL https://raw.githubusercontent.com/Tenzix-Cloud/txpack/main/install.sh | sh
```

You can also customize the version, destination, and other config options:

```sh
curl -sSL https://raw.githubusercontent.com/Tenzix-Cloud/txpack/main/install.sh |
  TXPACK_VERSION=0.2.3 sh -s -- --bin-dir ~/.local/bin
```

## GitHub Releases

Go to the [latest release](https://github.com/Tenzix-Cloud/txpack/releases) and
download the `txpack` binary for your platform.

## From Source

```sh
git clone https://github.com/Tenzix-Cloud/txpack.git
cd txpack
go build -o txpack ./cmd/...

./txpack --help
```

## Supported Platforms

Linux and MacOS are supported.

Windows builds are generated but not officially supported. That being said, PRs
are welcome to fix any Windows-specific bugs.

## Agent Skill

The repository includes an [Agent Skill](https://agentskills.io) that teaches
compatible coding agents how to configure `TXPACK_*` variables, construct
`txpack.json`, and run builds locally.

Install it for the current project with the
[Skills CLI](https://skills.sh/docs/cli):

```sh
npx skills add Tenzix-Cloud/txpack --skill txpack
```

## Help

Need help? Check out our [Help page](/help) for support options.
