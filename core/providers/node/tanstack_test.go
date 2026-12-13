package node

import (
	"os"
	"path/filepath"
	"testing"

	testingUtils "github.com/Tenzix-Cloud/txpack/core/testing"
	"github.com/stretchr/testify/require"
)

func TestTanstackStartSrvxFallback(t *testing.T) {
	t.Run("uses package manager executor", func(t *testing.T) {
		ctx := testingUtils.CreateGenerateContext(t, "../../../examples/tanstack-latest")
		provider := NodeProvider{}

		err := provider.Initialize(ctx)
		require.NoError(t, err)

		tests := map[PackageManager]string{
			PackageManagerNpm:  "npx ",
			PackageManagerPnpm: "pnpm dlx ",
			PackageManagerBun:  "bunx ",
		}
		for packageManager, commandPrefix := range tests {
			provider.packageManager = packageManager
			require.Equal(t, commandPrefix+DefaultTanstackSrvxStartCommand, provider.getTanstackStartCommand(ctx))
		}
	})

	t.Run("pnpm runs the installed srvx when it is a direct dependency", func(t *testing.T) {
		ctx := testingUtils.CreateGenerateContext(t, "../../../examples/tanstack-rsbuild")
		provider := NodeProvider{}

		err := provider.Initialize(ctx)
		require.NoError(t, err)
		provider.packageManager = PackageManagerPnpm

		// the example declares srvx in dependencies, as the Rsbuild scaffold does
		require.Equal(t, "pnpm exec "+DefaultTanstackRsbuildStartCommand, provider.getTanstackStartCommand(ctx))
	})

	t.Run("oob template uses srvx fallback", func(t *testing.T) {
		ctx := testingUtils.CreateGenerateContext(t, "../../../examples/tanstack-latest")
		provider := NodeProvider{}

		err := provider.Initialize(ctx)
		require.NoError(t, err)

		require.True(t, provider.isTanstackStart())
		require.True(t, provider.usesTanstackStartFallback())
		require.False(t, provider.usesTanstackNitro(ctx))
		require.False(t, provider.isSPA(ctx))
		require.False(t, provider.isVite(ctx))
		expectedStartCommand := "npx " + DefaultTanstackSrvxStartCommand
		require.Equal(t, expectedStartCommand, provider.GetStartCommand(ctx))

		err = provider.Plan(ctx)
		require.NoError(t, err)
		require.Equal(t, expectedStartCommand, ctx.Deploy.StartCmd)
	})

	t.Run("explicit start skips srvx fallback", func(t *testing.T) {
		ctx := testingUtils.CreateGenerateContext(t, "../../../examples/node-tanstack-start")
		provider := NodeProvider{}

		err := provider.Initialize(ctx)
		require.NoError(t, err)

		require.True(t, provider.isTanstackStart())
		require.False(t, provider.usesTanstackStartFallback())
		require.False(t, provider.isSPA(ctx))
		require.Equal(t, "bun run start", provider.GetStartCommand(ctx))

		err = provider.Plan(ctx)
		require.NoError(t, err)
	})

	t.Run("nitro without start script uses the nitro server output", func(t *testing.T) {
		ctx := testingUtils.CreateGenerateContext(t, "../../../examples/tanstack-nitro-nostart")
		provider := NodeProvider{}

		err := provider.Initialize(ctx)
		require.NoError(t, err)

		require.True(t, provider.isTanstackStart())
		require.True(t, provider.usesTanstackStartFallback())
		require.True(t, provider.usesTanstackNitro(ctx))
		require.False(t, provider.isSPA(ctx))
		require.False(t, provider.isVite(ctx))
		require.Equal(t, DefaultTanstackNitroStartCommand, provider.GetStartCommand(ctx))

		err = provider.Plan(ctx)
		require.NoError(t, err)
		require.Equal(t, DefaultTanstackNitroStartCommand, ctx.Deploy.StartCmd)
	})
}

func TestTanstackStartMisplacedDependency(t *testing.T) {
	t.Run("react-start in devDependencies deploys as SPA with a suggestion", func(t *testing.T) {
		ctx := testingUtils.CreateGenerateContext(t, "../../../examples/tanstack-devdeps-spa")
		provider := NodeProvider{}

		err := provider.Initialize(ctx)
		require.NoError(t, err)

		require.False(t, provider.isTanstackStart())
		require.Equal(t, "@tanstack/react-start", provider.misplacedTanstackStartPackage())
		require.True(t, provider.isSPA(ctx))
	})

	t.Run("react-start in dependencies is not misplaced", func(t *testing.T) {
		ctx := testingUtils.CreateGenerateContext(t, "../../../examples/tanstack-latest")
		provider := NodeProvider{}

		err := provider.Initialize(ctx)
		require.NoError(t, err)

		require.Empty(t, provider.misplacedTanstackStartPackage())
	})
}

func TestTanstackStartFrameworksAndBuildTools(t *testing.T) {
	tests := []struct {
		name             string
		packageJson      string
		configFile       string
		config           string
		expectedStartCmd string
	}{
		{
			name:             "solid with vite",
			packageJson:      `{"scripts": {"build": "vite build"}, "dependencies": {"@tanstack/solid-start": "1"}, "devDependencies": {"vite": "8"}}`,
			configFile:       "vite.config.ts",
			config:           "plugins: [tanstackStart()]",
			expectedStartCmd: "npx " + DefaultTanstackSrvxStartCommand,
		},
		{
			name:             "vue with vite",
			packageJson:      `{"scripts": {"build": "vite build"}, "dependencies": {"@tanstack/vue-start": "1"}, "devDependencies": {"vite": "8"}}`,
			configFile:       "vite.config.ts",
			config:           "plugins: [tanstackStart()]",
			expectedStartCmd: "npx " + DefaultTanstackSrvxStartCommand,
		},
		{
			name:             "solid with rsbuild",
			packageJson:      `{"scripts": {"build": "rsbuild build"}, "dependencies": {"@tanstack/solid-start": "1"}, "devDependencies": {"@rsbuild/core": "2"}}`,
			configFile:       "rsbuild.config.ts",
			config:           "plugins: [tanstackStart()]",
			expectedStartCmd: "npx " + DefaultTanstackRsbuildStartCommand,
		},
		{
			name:             "nitro in an mts vite config",
			packageJson:      `{"scripts": {"build": "vite build"}, "dependencies": {"@tanstack/react-start": "1", "nitro": "3"}, "devDependencies": {"vite": "8"}}`,
			configFile:       "vite.config.mts",
			config:           "plugins: [tanstackStart(), nitro()]",
			expectedStartCmd: DefaultTanstackNitroStartCommand,
		},
		{
			name:             "nitro v2 plugin",
			packageJson:      `{"scripts": {"build": "vite build"}, "dependencies": {"@tanstack/solid-start": "1", "@tanstack/nitro-v2-vite-plugin": "1"}, "devDependencies": {"vite": "8"}}`,
			configFile:       "vite.config.ts",
			config:           "plugins: [tanstackStart(), nitroV2Plugin()]",
			expectedStartCmd: DefaultTanstackNitroStartCommand,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "package.json"), []byte(tt.packageJson), 0644))
			require.NoError(t, os.WriteFile(filepath.Join(dir, tt.configFile), []byte(tt.config), 0644))
			ctx := testingUtils.CreateGenerateContext(t, dir)
			provider := NodeProvider{}

			require.NoError(t, provider.Initialize(ctx))

			require.True(t, provider.isTanstackStart())
			// without detection these apps are served as static Vite sites
			require.False(t, provider.isSPA(ctx))
			require.Equal(t, tt.expectedStartCmd, provider.GetStartCommand(ctx))
		})
	}
}
