#!/usr/bin/env zsh

cd "${0:A:h}"
npx @tanstack/cli@latest create . --framework Solid --non-interactive --force --no-git --no-intent --package-manager npm

# the scaffold's start script runs .output/server/index.mjs, which is only built when Nitro is configured
npm pkg delete scripts.start
