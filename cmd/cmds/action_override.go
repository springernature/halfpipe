package cmds

import (
	"slices"

	"github.com/springernature/halfpipe/manifest"
	"github.com/springernature/halfpipe/renderers/actions"
)

// actionOverridesFromEnv reads HALFPIPE_ACTION_OVERRIDE for GitHub Actions workflows.
// When set, the update job is disabled as it would re-render the workflow without the overrides.
func actionOverridesFromEnv(man manifest.Manifest, getenv func(string) string) (manifest.Manifest, actions.ActionOverrides, error) {
	if !man.Platform.IsActions() {
		return man, nil, nil
	}

	overrides, err := actions.ParseActionOverrides(getenv(actions.ActionOverrideEnvVar))
	if err != nil || len(overrides) == 0 {
		return man, nil, err
	}

	man.FeatureToggles = append(slices.Clone(man.FeatureToggles), manifest.FeatureDisableUpdatePipeline)
	return man, overrides, nil
}
