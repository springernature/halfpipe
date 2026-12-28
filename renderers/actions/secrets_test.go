package actions

import (
	"testing"

	"github.com/springernature/halfpipe/manifest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderVaultOIDCAndPermissions(t *testing.T) {
	renderer := NewActions("git@github.com:springernature/my-repo.git", ".halfpipe.io")

	t.Run("includes id-token write permission and OIDC auth when secrets are used", func(t *testing.T) {
		man := manifest.Manifest{
			Team:     "my-team",
			Pipeline: "my-pipeline",
			Platform: "actions",
			Triggers: manifest.TriggerList{
				manifest.GitTrigger{URI: "git@github.com:springernature/my-repo.git", Branch: "main"},
			},
			Tasks: manifest.TaskList{
				manifest.Run{
					Name:   "run with secret",
					Script: "./run.sh",
					Docker: manifest.Docker{Image: "alpine"},
					Vars: manifest.Vars{
						"MY_SECRET": "((my-app.secret))",
					},
				},
			},
		}

		rendered, err := renderer.Render(man)
		require.NoError(t, err)

		assert.Contains(t, rendered, "id-token: write")
		assert.Contains(t, rendered, "method: jwt")
		assert.Contains(t, rendered, "path: github-actions")
		assert.Contains(t, rendered, "role: team")
		assert.Contains(t, rendered, "jwtGithubAudience: ${{ secrets.EE_VAULT_AUDIENCE }}")
		assert.Contains(t, rendered, "url: ${{ secrets.EE_VAULT_ADDR }}")
		assert.NotContains(t, rendered, "approle")
		assert.NotContains(t, rendered, "roleId")
		assert.NotContains(t, rendered, "secretId")
	})

	t.Run("omits id-token permission when no secrets are used", func(t *testing.T) {
		man := manifest.Manifest{
			Team:     "my-team",
			Pipeline: "my-pipeline",
			Platform: "actions",
			Triggers: manifest.TriggerList{
				manifest.GitTrigger{URI: "git@github.com:springernature/my-repo.git", Branch: "main"},
			},
			Tasks: manifest.TaskList{
				manifest.Run{
					Name:   "run without secret",
					Script: "./run.sh",
					Docker: manifest.Docker{Image: "alpine"},
				},
			},
		}

		rendered, err := renderer.Render(man)
		require.NoError(t, err)

		assert.NotContains(t, rendered, "id-token")
		assert.NotContains(t, rendered, "Vault secrets")
	})
}
