package app

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFromEnvs(t *testing.T) {
	t.Setenv("INHERITED", "from the process environment")
	t.Setenv("EMPTY", "this must not be inherited")

	env, err := FromEnvs([]string{
		"PLAIN=value",
		"EMPTY=",
		"INHERITED",
		"LEADING_EQUALS==value",
		"EQUALS=value=with=equals==",
		"WHITESPACE=  leading and trailing  ",
		`QUOTES='single' and "double"`,
		`ESCAPES=\n\t\\`,
		"MULTILINE=line 1\nline 2\nline 3",
		`JSON={"key":"value","nested":{"enabled":true}}`,
		"SHELL=$HOME ${USER:-default} # literal comment",
		"UNICODE=héllo 世界 🌍",
		"HELLO+WORLD=boop",
		"DUPLICATE=first",
		"DUPLICATE=second",
	})

	require.NoError(t, err)
	require.Equal(t, map[string]string{
		"PLAIN":          "value",
		"INHERITED":      "from the process environment",
		"LEADING_EQUALS": "=value",
		"EQUALS":         "value=with=equals==",
		"WHITESPACE":     "  leading and trailing  ",
		"QUOTES":         `'single' and "double"`,
		"ESCAPES":        `\n\t\\`,
		"MULTILINE":      "line 1\nline 2\nline 3",
		"JSON":           `{"key":"value","nested":{"enabled":true}}`,
		"SHELL":          "$HOME ${USER:-default} # literal comment",
		"UNICODE":        "héllo 世界 🌍",
		"HELLO+WORLD":    "boop",
		"DUPLICATE":      "second",
	}, env.Variables)
}

func TestEnvironmentVariables(t *testing.T) {
	env := NewEnvironment(nil)

	require.Empty(t, env.GetVariable("MISSING"))
	env.SetVariable("NAME", "value")
	require.Equal(t, "value", env.GetVariable("NAME"))
	require.Equal(t, "TXPACK_NAME", env.ConfigVariable("NAME"))
}

func TestGetConfigVariable(t *testing.T) {
	envVars := map[string]string{
		"TXPACK_PACKAGES": " \n node@22 jq@latest \t",
		"TXPACK_EMPTY":    " \n\t ",
	}
	env := NewEnvironment(&envVars)

	tests := []struct {
		name               string
		variable           string
		expectedValue      string
		expectedConfigName string
	}{
		{
			name:               "trims surrounding whitespace",
			variable:           "PACKAGES",
			expectedValue:      "node@22 jq@latest",
			expectedConfigName: "TXPACK_PACKAGES",
		},
		{
			name:               "preserves the name of an empty variable",
			variable:           "EMPTY",
			expectedValue:      "",
			expectedConfigName: "TXPACK_EMPTY",
		},
		{
			name:     "returns empty values for a missing variable",
			variable: "MISSING",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, configName := env.GetConfigVariable(tt.variable)

			require.Equal(t, tt.expectedValue, value)
			require.Equal(t, tt.expectedConfigName, configName)
		})
	}
}

func TestGetConfigVariableFallsBackToRailpackPrefix(t *testing.T) {
	envVars := map[string]string{
		"RAILPACK_GO_VERSION":   "1.25",
		"RAILPACK_PACKAGES":     "node@20",
		"TXPACK_PACKAGES":       "node@22",
		"RAILPACK_NODE_VERSION": "20",
		"TXPACK_NODE_VERSION":   "",
	}
	env := NewEnvironment(&envVars)

	legacyValue, legacyName := env.GetConfigVariable("GO_VERSION")
	preferredValue, preferredName := env.GetConfigVariable("PACKAGES")
	// an empty TXPACK_ variable is still set, so it overrides the Railpack value
	emptyValue, emptyName := env.GetConfigVariable("NODE_VERSION")

	require.Equal(t, "1.25", legacyValue)
	require.Equal(t, "RAILPACK_GO_VERSION", legacyName)
	require.Equal(t, "node@22", preferredValue)
	require.Equal(t, "TXPACK_PACKAGES", preferredName)
	require.Empty(t, emptyValue)
	require.Equal(t, "TXPACK_NODE_VERSION", emptyName)
}

func TestGetConfigVariableList(t *testing.T) {
	envVars := map[string]string{
		"TXPACK_PACKAGES": " node@22 jq@latest ",
		"TXPACK_SINGLE":   "python",
		"TXPACK_EMPTY":    "  ",
	}
	env := NewEnvironment(&envVars)

	tests := []struct {
		name               string
		variable           string
		expectedValues     []string
		expectedConfigName string
	}{
		{
			name:               "splits a space-separated list",
			variable:           "PACKAGES",
			expectedValues:     []string{"node@22", "jq@latest"},
			expectedConfigName: "TXPACK_PACKAGES",
		},
		{
			name:               "returns a single item",
			variable:           "SINGLE",
			expectedValues:     []string{"python"},
			expectedConfigName: "TXPACK_SINGLE",
		},
		{
			name:     "returns no list for an empty variable",
			variable: "EMPTY",
		},
		{
			name:     "returns no list for a missing variable",
			variable: "MISSING",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values, configName := env.GetConfigVariableList(tt.variable)

			require.Equal(t, tt.expectedValues, values)
			require.Equal(t, tt.expectedConfigName, configName)
		})
	}
}

func TestIsConfigVariableTruthy(t *testing.T) {
	envVars := map[string]string{
		"TXPACK_TRUE":        "true",
		"TXPACK_TRUE_CASE":   " True ",
		"TXPACK_TRUE_INT":    "\n1\t",
		"TXPACK_FALSE":       "false",
		"TXPACK_FALSE_INT":   "0",
		"TXPACK_OTHER_VALUE": "yes",
		"TXPACK_EMPTY":       "  ",
	}
	env := NewEnvironment(&envVars)

	tests := []struct {
		name     string
		variable string
		expected bool
	}{
		{name: "true", variable: "TRUE", expected: true},
		{name: "mixed case and whitespace", variable: "TRUE_CASE", expected: true},
		{name: "integer true and whitespace", variable: "TRUE_INT", expected: true},
		{name: "false", variable: "FALSE", expected: false},
		{name: "integer false", variable: "FALSE_INT", expected: false},
		{name: "unsupported truthy value", variable: "OTHER_VALUE", expected: false},
		{name: "empty", variable: "EMPTY", expected: false},
		{name: "missing", variable: "MISSING", expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, env.IsConfigVariableTruthy(tt.variable))
		})
	}
}

func TestGetSecretsWithPrefix(t *testing.T) {
	envVars := map[string]string{
		"SECRET_":      "exact prefix",
		"SECRET_ONE":   "one",
		"SECRET_TWO":   "two",
		"SECRETISH":    "not a match",
		"OTHER_SECRET": "not a match",
		"TXPACK_TOKEN": "not a match",
	}
	env := NewEnvironment(&envVars)

	for range 20 {
		require.Equal(t, []string{
			"SECRET_",
			"SECRET_ONE",
			"SECRET_TWO",
		}, env.GetSecretsWithPrefix("SECRET_"))
	}
}
