package core

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Tenzix-Cloud/txpack/core/app"
	"github.com/Tenzix-Cloud/txpack/core/config"
	"github.com/stretchr/testify/require"
)

func TestGenerateConfigFromEnvironment(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		expected string
	}{
		{
			name:    "empty environment",
			envVars: map[string]string{},
			expected: `{
				"steps": {},
				"packages": {},
				"caches": {},
				"deploy": {}
			}`,
		},

		{
			name: "kitchen sink",
			envVars: map[string]string{
				"TXPACK_INSTALL_CMD":         "npm install",
				"TXPACK_BUILD_CMD":           "npm run build",
				"TXPACK_START_CMD":           "npm start",
				"TXPACK_PACKAGES":            "node@18 python@3.9",
				"TXPACK_BUILD_APT_PACKAGES":  "build-essential libssl-dev",
				"TXPACK_DEPLOY_APT_PACKAGES": "libssl-dev",
			},
			expected: `{
				"steps": {
					"install": {
						"name": "install",
						"commands": [
							{ "src": ".", "dest": "." },
							"npm install"
						],
						"secrets": ["*"],
						"assets": {},
						"variables": {}
					},
					"build": {
						"name": "build",
						"commands": [
							{ "src": ".", "dest": "." },
							"npm run build"
						],
						"secrets": ["*"],
						"assets": {},
						"variables": {}
					}
				},
				"buildAptPackages": ["build-essential", "libssl-dev"],
				"packages": {
					"node": "18",
					"python": "3.9"
				},
				"caches": {},
				"deploy": {
					"startCommand": "npm start",
					"aptPackages": ["libssl-dev"]
				},
				"secrets": ["TXPACK_BUILD_APT_PACKAGES", "TXPACK_BUILD_CMD", "TXPACK_DEPLOY_APT_PACKAGES",
					"TXPACK_INSTALL_CMD", "TXPACK_PACKAGES", "TXPACK_START_CMD"]
			}`,
		},

		{
			name: "unversioned packages",
			envVars: map[string]string{
				"TXPACK_PACKAGES": "jq pipx:httpie@3.2.4",
			},
			expected: `{
				"steps": {},
				"packages": {
					"jq": "latest",
					"pipx:httpie": "3.2.4"
				},
				"caches": {},
				"deploy": {},
				"secrets": ["TXPACK_PACKAGES"]
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := app.NewEnvironment(&tt.envVars)
			gotConfig := GenerateConfigFromEnvironment(env)

			serializedConfig := config.Config{}
			err := json.Unmarshal([]byte(tt.expected), &serializedConfig)
			require.NoError(t, err)

			if diff := cmp.Diff(serializedConfig, *gotConfig); diff != "" {
				t.Errorf("GenerateConfigFromEnvironment() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
