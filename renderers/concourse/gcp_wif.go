package concourse

import (
	"fmt"
	"strings"
	"time"

	"github.com/concourse/concourse/atc"
	"github.com/springernature/halfpipe/config"
	"github.com/springernature/halfpipe/manifest"
)

const (
	gcpWIFTokenEnv = "GCP_ID_TOKEN"

	// Concourse's default and maximum lifetime for idtoken var source tokens.
	gcpWIFMinTokenLifetime = time.Hour
	gcpWIFMaxTokenLifetime = 24 * time.Hour
)

// gcpWIFVarSource issues Concourse ID tokens for the ee-pipelines workload identity pool.
// The token is fetched when a step that references it starts, and is not refreshed,
// so it must live as long as the longest task that uses it.
func gcpWIFVarSource(man manifest.Manifest) atc.VarSourceConfig {
	return atc.VarSourceConfig{
		Name: config.GCPWIFConcourseVarSource,
		Type: "idtoken",
		Config: map[string]any{
			"audience":   []string{config.GCPWIFConcourseAudience},
			"expires_in": formatDuration(gcpWIFTokenLifetime(man.Tasks.GCPWIFTasks())),
		},
	}
}

// gcpWIFTokenLifetime is the longest timeout of the given tasks, at least 1h and at most 24h.
func gcpWIFTokenLifetime(tasks []manifest.Run) time.Duration {
	lifetime := gcpWIFMinTokenLifetime
	for _, task := range tasks {
		if timeout, err := time.ParseDuration(task.Timeout); err == nil && timeout > lifetime {
			lifetime = timeout
		}
	}
	return min(lifetime, gcpWIFMaxTokenLifetime)
}

// formatDuration renders 1h0m0s as 1h and 1h30m0s as 1h30m.
func formatDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}

func gcpWIFTokenParam() string {
	return fmt.Sprintf("((%s:token))", config.GCPWIFConcourseVarSource)
}

// gcpWIFScript writes the ID token and an external_account credentials file outside
// the git checkout, and points the Google client libraries, Terraform and gcloud at it.
// They do the STS exchange themselves.
func gcpWIFScript(man manifest.Manifest) string {
	return fmt.Sprintf(`# GCP workload identity federation
echo "GCP: authenticating as %s"
GCP_WIF_DIR=$(mktemp -d) || exit 1
printf '%%s' "$%s" > "$GCP_WIF_DIR/id-token.jwt"
unset %s
cat > "$GCP_WIF_DIR/credentials.json" <<EOF
{
  "type": "external_account",
  "audience": "%s",
  "subject_token_type": "urn:ietf:params:oauth:token-type:jwt",
  "token_url": "https://sts.googleapis.com/v1/token",
  "credential_source": {"file": "$GCP_WIF_DIR/id-token.jwt"}
}
EOF
export GOOGLE_APPLICATION_CREDENTIALS="$GCP_WIF_DIR/credentials.json"
export CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE="$GCP_WIF_DIR/credentials.json"
`,
		config.GCPWIFConcoursePrincipal(man.Team, man.PipelineName()),
		gcpWIFTokenEnv,
		gcpWIFTokenEnv,
		config.GCPWIFConcourseAudience,
	)
}
