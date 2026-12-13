#!/usr/bin/env zsh

cd "${0:A:h}"
npx @tanstack/cli@latest create . --build-tool rsbuild --non-interactive --force --no-git --no-intent --package-manager npm

# without a start script, the plan has to pick the Rsbuild server entry itself
npm pkg delete scripts.start
