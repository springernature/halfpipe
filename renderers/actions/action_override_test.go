package actions

import (
	"strings"
	"testing"

	"github.com/springernature/halfpipe/manifest"
	"github.com/stretchr/testify/assert"
)

func TestParseActionOverrides(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		overrides, err := ParseActionOverrides("")
		assert.NoError(t, err)
		assert.Empty(t, overrides)
	})

	t.Run("multiple entries", func(t *testing.T) {
		overrides, err := ParseActionOverrides(" springernature/ee-action-docker-push@perf-analysis , actions/checkout@my-branch")
		assert.NoError(t, err)
		assert.Equal(t, ActionOverrides{
			"springernature/ee-action-docker-push": "perf-analysis",
			"actions/checkout":                     "my-branch",
		}, overrides)
	})

	t.Run("action in a sub path", func(t *testing.T) {
		overrides, err := ParseActionOverrides("github/codeql-action/upload-sarif@abc")
		assert.NoError(t, err)
		assert.Equal(t, ActionOverrides{"github/codeql-action/upload-sarif": "abc"}, overrides)
	})

	for _, invalid := range []string{
		"springernature/ee-action-docker-push",
		"springernature/ee-action-docker-push@",
		"@perf-analysis",
		"docker-push@perf-analysis",
		"springernature/a@b@c",
		"springernature/a@b,,springernature/c@d",
		"springernature/a@b,springernature/a@c",
	} {
		t.Run("invalid "+invalid, func(t *testing.T) {
			_, err := ParseActionOverrides(invalid)
			assert.Error(t, err)
		})
	}
}

func TestRenderWithActionOverrides(t *testing.T) {
	man := manifest.Manifest{
		Pipeline: "my-pipeline",
		Triggers: manifest.TriggerList{manifest.GitTrigger{}},
		Tasks: manifest.TaskList{
			manifest.DockerPush{Name: "build", Image: "eu.gcr.io/halfpipe-io/team/image"},
		},
	}

	t.Run("replaces the ref of overridden actions only", func(t *testing.T) {
		overrides := ActionOverrides{"springernature/ee-action-docker-push": "perf-analysis"}

		rendered, err := NewActions("", ".halfpipe.io").WithActionOverrides(overrides).Render(man)

		assert.NoError(t, err)
		assert.Contains(t, rendered, "uses: springernature/ee-action-docker-push@perf-analysis\n")
		assert.NotContains(t, rendered, ExternalActions.DockerPush.Ref)
		assert.Contains(t, rendered, "uses: "+ExternalActions.Checkout.Ref+" # "+ExternalActions.Checkout.Version)
	})

	t.Run("adds a warning header", func(t *testing.T) {
		overrides := ActionOverrides{"springernature/ee-action-docker-push": "perf-analysis"}

		rendered, err := NewActions("", ".halfpipe.io").WithActionOverrides(overrides).Render(man)

		assert.NoError(t, err)
		assert.True(t, strings.HasPrefix(rendered, "# WARNING: rendered with HALFPIPE_ACTION_OVERRIDE=springernature/ee-action-docker-push@perf-analysis, do not merge\n"), rendered)
	})

	t.Run("errors when an override is not used by the workflow", func(t *testing.T) {
		overrides := ActionOverrides{
			"springernature/ee-action-docker-push": "perf-analysis",
			"springernature/ee-action-deploy-cf":   "my-branch",
		}

		_, err := NewActions("", ".halfpipe.io").WithActionOverrides(overrides).Render(man)

		assert.EqualError(t, err, "HALFPIPE_ACTION_OVERRIDE: action 'springernature/ee-action-deploy-cf' is not used by the workflow")
	})

	t.Run("renders unchanged without overrides", func(t *testing.T) {
		withOverrides, err := NewActions("", ".halfpipe.io").WithActionOverrides(ActionOverrides{}).Render(man)
		assert.NoError(t, err)

		without, err := NewActions("", ".halfpipe.io").Render(man)
		assert.NoError(t, err)

		assert.Equal(t, without, withOverrides)
	})
}

func TestActionOverridesWarnings(t *testing.T) {
	overrides := ActionOverrides{
		"springernature/ee-action-docker-push": "perf-analysis",
		"actions/checkout":                     "my-branch",
		"hashicorp/vault-action":               "main",
	}

	assert.Equal(t, []string{
		"HALFPIPE_ACTION_OVERRIDE: actions/checkout@my-branch is not a springernature action, the ee-runner requires it to be pinned to a SHA",
		"HALFPIPE_ACTION_OVERRIDE: hashicorp/vault-action@main is not a springernature action, the ee-runner requires it to be pinned to a SHA",
	}, overrides.Warnings())
}
