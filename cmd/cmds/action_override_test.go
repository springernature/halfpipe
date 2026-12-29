package cmds

import (
	"testing"

	"github.com/springernature/halfpipe/manifest"
	"github.com/springernature/halfpipe/renderers/actions"
	"github.com/stretchr/testify/assert"
)

func getenvWith(env map[string]string) func(string) string {
	return func(key string) string { return env[key] }
}

func TestActionOverridesFromEnv(t *testing.T) {
	actionsManifest := manifest.Manifest{Platform: "actions", FeatureToggles: manifest.FeatureToggles{manifest.FeatureUpdatePipelineAndTag}}

	t.Run("not set", func(t *testing.T) {
		man, overrides, err := actionOverridesFromEnv(actionsManifest, getenvWith(nil))

		assert.NoError(t, err)
		assert.Empty(t, overrides)
		assert.Equal(t, actionsManifest, man)
	})

	t.Run("set disables the update pipeline", func(t *testing.T) {
		env := getenvWith(map[string]string{"HALFPIPE_ACTION_OVERRIDE": "springernature/ee-action-docker-push@perf-analysis"})

		man, overrides, err := actionOverridesFromEnv(actionsManifest, env)

		assert.NoError(t, err)
		assert.Equal(t, actions.ActionOverrides{"springernature/ee-action-docker-push": "perf-analysis"}, overrides)
		assert.False(t, man.FeatureToggles.UpdatePipeline())
		assert.Equal(t, manifest.FeatureToggles{manifest.FeatureUpdatePipelineAndTag}, actionsManifest.FeatureToggles, "original manifest must not be modified")
	})

	t.Run("invalid value", func(t *testing.T) {
		env := getenvWith(map[string]string{"HALFPIPE_ACTION_OVERRIDE": "nonsense"})

		_, _, err := actionOverridesFromEnv(actionsManifest, env)

		assert.Error(t, err)
	})

	t.Run("ignored for concourse", func(t *testing.T) {
		concourseManifest := manifest.Manifest{Platform: "concourse"}
		env := getenvWith(map[string]string{"HALFPIPE_ACTION_OVERRIDE": "springernature/ee-action-docker-push@perf-analysis"})

		man, overrides, err := actionOverridesFromEnv(concourseManifest, env)

		assert.NoError(t, err)
		assert.Empty(t, overrides)
		assert.Equal(t, concourseManifest, man)
	})
}
