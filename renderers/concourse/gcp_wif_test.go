package concourse

import (
	"testing"
	"time"

	"github.com/springernature/halfpipe/manifest"
	"github.com/stretchr/testify/assert"
)

func TestGCPWIFTokenLifetime(t *testing.T) {
	run := func(timeout string) manifest.Run {
		return manifest.Run{GCPWIF: true, TaskBase: manifest.TaskBase{Timeout: timeout}}
	}

	assert.Equal(t, time.Hour, gcpWIFTokenLifetime(nil))
	assert.Equal(t, time.Hour, gcpWIFTokenLifetime([]manifest.Run{run("10m")}))
	assert.Equal(t, time.Hour, gcpWIFTokenLifetime([]manifest.Run{run("invalid")}))
	assert.Equal(t, 150*time.Minute, gcpWIFTokenLifetime([]manifest.Run{run("1h"), run("2h30m")}))
	assert.Equal(t, 24*time.Hour, gcpWIFTokenLifetime([]manifest.Run{run("48h")}))
}

func TestFormatDuration(t *testing.T) {
	assert.Equal(t, "1h", formatDuration(time.Hour))
	assert.Equal(t, "2h30m", formatDuration(150*time.Minute))
	assert.Equal(t, "24h", formatDuration(24*time.Hour))
	assert.Equal(t, "1h0m30s", formatDuration(time.Hour+30*time.Second))
}
