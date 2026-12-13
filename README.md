# TxPack

[![CI](https://github.com/Tenzix-Cloud/txpack/actions/workflows/unit-tests.yml/badge.svg)](https://github.com/Tenzix-Cloud/txpack/actions/workflows/unit-tests.yml)
[![Run Tests](https://github.com/Tenzix-Cloud/txpack/actions/workflows/integration-tests.yml/badge.svg)](https://github.com/Tenzix-Cloud/txpack/actions/workflows/integration-tests.yml)

TxPack is a tool for building images from source code with minimal
configuration. It is a fork of [Railpack](https://github.com/railwayapp/railpack),
which was created by [Railway](https://railway.com).

## Getting Started

```bash
# Install mise & txpack
curl -sSL https://mise.run | sh
mise install github:Tenzix-Cloud/txpack@latest

# start BuildKit container & let txpack know about it
docker run --rm --privileged -d --name buildkit moby/buildkit
export BUILDKIT_HOST='docker-container://buildkit'

# create a Next.js app
npm create next-app@latest my-app
cd my-app

# build and run the app!
txpack build .
docker run -p 3000:3000 -it my-app
```

TxPack automatically detects the project type (Next.js, in this case, but many languages & frameworks are supported!) and generates an optimized
container image.

## Documentation

Documentation for both operators (platforms) and users (developers using TxPack to build their applications) is available in
[docs](docs/src/content/docs). Projects that already use Railpack can follow the
[migration notes](docs/src/content/docs/config/options.md#migrating-from-railpack).

## Contributing

TxPack is open source and open to contributions. See the
[CONTRIBUTING.md](CONTRIBUTING.md) file for more information.
