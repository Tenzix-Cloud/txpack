package logger

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLogSuggestion(t *testing.T) {
	t.Run("without docs path", func(t *testing.T) {
		l := NewLogger()
		l.LogSuggestion("try including `...`")

		require.Len(t, l.Logs, 1)
		require.Equal(t, Suggestion, l.Logs[0].Level)
		require.Equal(t, "try including `...`", l.Logs[0].Msg)
		require.Empty(t, l.Logs[0].DocsPath)
	})

	t.Run("with docs path", func(t *testing.T) {
		l := NewLogger()
		l.LogSuggestion("try including `...`", "/guides/installing-packages.md")

		require.Len(t, l.Logs, 1)
		require.Equal(t, Suggestion, l.Logs[0].Level)
		require.Equal(t, "try including `...`", l.Logs[0].Msg)
		require.Equal(t, "/guides/installing-packages.md", l.Logs[0].DocsPath)
	})
}

func TestDocsURL(t *testing.T) {
	require.Equal(t, "https://github.com/Tenzix-Cloud/txpack/blob/main/docs/src/content/docs", DocsURL(""))
	require.Equal(t, "https://github.com/Tenzix-Cloud/txpack/blob/main/docs/src/content/docs/guides/installing-packages.md", DocsURL("/guides/installing-packages.md"))
	require.Equal(t, "https://github.com/Tenzix-Cloud/txpack/blob/main/docs/src/content/docs/guides/installing-packages.md", DocsURL("guides/installing-packages.md"))
	require.Equal(
		t,
		"https://tanstack.com/start/latest/docs/framework/react/guide/hosting#nitro",
		DocsURL("https://tanstack.com/start/latest/docs/framework/react/guide/hosting#nitro"),
	)
}
