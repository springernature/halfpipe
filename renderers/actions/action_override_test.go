package actions

import (
	"testing"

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
