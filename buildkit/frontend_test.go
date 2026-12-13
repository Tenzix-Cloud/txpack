package buildkit

import (
	"context"
	"os"
	"testing"

	"github.com/moby/buildkit/frontend/gateway/client"
	"github.com/stretchr/testify/require"
)

func TestParseBuildArgs(t *testing.T) {
	opts := map[string]string{
		"build-arg:FOO": "bar",
		"platform":      "linux/amd64",
		"build-arg:BAZ": "qux",
		"filename":      "Dockerfile",
	}

	got := parseBuildArgs(opts)

	want := map[string]string{
		"FOO": "bar",
		"BAZ": "qux",
	}

	if len(got) != len(want) {
		t.Errorf("got %d build args, want %d", len(got), len(want))
	}

	for k, v := range want {
		if got[k] != v {
			t.Errorf("build arg %q = %q, want %q", k, got[k], v)
		}
	}
}

func TestParseCacheImports(t *testing.T) {
	t.Parallel()

	t.Run("empty opts", func(t *testing.T) {
		imports, err := parseCacheImports(nil)
		require.NoError(t, err)
		require.Empty(t, imports)
	})

	t.Run("cache-imports JSON", func(t *testing.T) {
		imports, err := parseCacheImports(map[string]string{
			keyCacheImports: `[{"Type":"registry","Attrs":{"ref":"host.docker.internal:7890/node-bun:cache"}}]`,
		})
		require.NoError(t, err)
		require.Len(t, imports, 1)
		require.Equal(t, "registry", imports[0].Type)
		require.Equal(t, "host.docker.internal:7890/node-bun:cache", imports[0].Attrs["ref"])
	})

	t.Run("multiple cache-imports", func(t *testing.T) {
		imports, err := parseCacheImports(map[string]string{
			keyCacheImports: `[{"Type":"registry","Attrs":{"ref":"a:cache"}},{"Type":"gha","Attrs":{"scope":"my-scope"}}]`,
		})
		require.NoError(t, err)
		require.Len(t, imports, 2)
		require.Equal(t, "registry", imports[0].Type)
		require.Equal(t, "a:cache", imports[0].Attrs["ref"])
		require.Equal(t, "gha", imports[1].Type)
		require.Equal(t, "my-scope", imports[1].Attrs["scope"])
	})

	t.Run("invalid cache-imports JSON", func(t *testing.T) {
		_, err := parseCacheImports(map[string]string{
			keyCacheImports: `not-json`,
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), keyCacheImports)
	})
}

// Serves a single file from the build context.
type singleFileClient struct {
	client.Client
	opts     map[string]string
	filename string
	contents string
}

type singleFileReference struct {
	client.Reference
	file *singleFileClient
}

func (c *singleFileClient) BuildOpts() client.BuildOpts {
	return client.BuildOpts{Opts: c.opts}
}

func (c *singleFileClient) Solve(context.Context, client.SolveRequest) (*client.Result, error) {
	res := client.NewResult()
	res.SetRef(&singleFileReference{file: c})
	return res, nil
}

func (r *singleFileReference) ReadFile(_ context.Context, req client.ReadRequest) ([]byte, error) {
	if req.Filename != r.file.filename {
		return nil, os.ErrNotExist
	}
	return []byte(r.file.contents), nil
}

func TestReadTxPackPlanFallsBackToRailpackPlan(t *testing.T) {
	contents := `{"deploy":{"startCommand":"./legacy"}}`

	// only the Railpack default filename exists
	plan, err := readTxPackPlan(context.Background(), &singleFileClient{filename: "railpack-plan.json", contents: contents})

	require.NoError(t, err)
	require.Equal(t, "./legacy", plan.Deploy.StartCmd)

	// an explicit filename must not silently load a different plan
	_, err = readTxPackPlan(context.Background(), &singleFileClient{
		opts:     map[string]string{"filename": "custom.json"},
		filename: "railpack-plan.json",
		contents: contents,
	})

	require.ErrorIs(t, err, os.ErrNotExist)
}
