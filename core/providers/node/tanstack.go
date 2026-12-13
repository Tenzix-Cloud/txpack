package node

import (
	"slices"
	"strings"

	"github.com/Tenzix-Cloud/txpack/core/generate"
)

const (
	// Static dir is resolved relative to the server entry (dist/server/), matching TanStack docs.
	DefaultTanstackSrvxStartCommand = "srvx --prod -s ../client dist/server/server.js"

	// Rsbuild names the server entry index.js instead of server.js
	// https://tanstack.com/start/latest/docs/framework/react/guide/hosting#nodejs--docker
	DefaultTanstackRsbuildStartCommand = "srvx --prod -s ../client dist/server/index.js"

	// The Nitro Vite plugin builds a self-contained server, matching the Nuxt output layout.
	DefaultTanstackNitroStartCommand = "node .output/server/index.mjs"
)

// every UI framework has its own TanStack Start package, but they all share the same build output
var tanstackStartPackages = []string{
	"@tanstack/react-start",
	"@tanstack/solid-start",
	"@tanstack/vue-start",
}

// nitro is the Nitro 3 plugin, the other package wraps Nitro 2. Both write the server to .output/
var tanstackNitroPackages = []string{
	"nitro",
	"@tanstack/nitro-v2-vite-plugin",
}

func (p *NodeProvider) isTanstackStart() bool {
	return p.isTanstackStartPackage(p.workspace.Root)
}

func (p *NodeProvider) isTanstackStartPackage(pkg *WorkspacePackage) bool {
	if pkg == nil || pkg.PackageJson == nil {
		return false
	}

	return slices.ContainsFunc(tanstackStartPackages, pkg.PackageJson.hasProductionDependency)
}

// True when TanStack Start has no start script and we fall back to a default server command.
func (p *NodeProvider) usesTanstackStartFallback() bool {
	if !p.isTanstackStart() {
		return false
	}

	return p.getScripts(p.packageJson, "start") == ""
}

// True when the app builds with the Nitro Vite plugin, which outputs a self-contained
// server to .output/ instead of the default dist/ layout. The TanStack scaffolder's
// nitro deployment option adds the dependency and plugin without adding a start script.
func (p *NodeProvider) usesTanstackNitro(ctx *generate.GenerateContext) bool {
	if !p.isTanstackStart() || !slices.ContainsFunc(tanstackNitroPackages, p.hasDependency) {
		return false
	}

	_, configContent, _ := ctx.App.ReadFirstFileOf("vite.config.js", "vite.config.ts", "vite.config.mjs", "vite.config.mts")
	return strings.Contains(configContent, "nitro")
}

func (p *NodeProvider) getTanstackStartCommand(ctx *generate.GenerateContext) string {
	if !p.usesTanstackStartFallback() {
		return ""
	}

	// Nitro builds .output/, so the srvx command (which serves dist/) would crash on startup.
	if p.usesTanstackNitro(ctx) {
		return DefaultTanstackNitroStartCommand
	}

	srvxCommand := DefaultTanstackSrvxStartCommand
	if p.packageJson.BuildScriptContains("rsbuild") {
		srvxCommand = DefaultTanstackRsbuildStartCommand
	}

	// unlike npx and bunx, pnpm exec never downloads and cannot see srvx when it is only a transitive dependency
	if p.packageManager == PackageManagerPnpm && !p.packageJson.hasProductionDependency("srvx") {
		return "pnpm dlx " + srvxCommand
	}

	return p.packageManager.ExecCommand(srvxCommand)
}

// Returns the TanStack Start package that is only in devDependencies, or "" when there is none.
// Detection requires a production dependency, so these apps silently deploy as static Vite
// sites with SSR and server routes broken.
func (p *NodeProvider) misplacedTanstackStartPackage() string {
	pkg := p.workspace.Root
	if pkg == nil || pkg.PackageJson == nil || p.isTanstackStartPackage(pkg) {
		return ""
	}

	for _, name := range tanstackStartPackages {
		if pkg.PackageJson.hasDevDependency(name) {
			return name
		}
	}

	return ""
}
