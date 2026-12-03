package actions

import (
	"reflect"
	"strings"
)

// ExternalAction represents a GitHub Action with a pinned SHA and version tag.
type ExternalAction struct {
	Ref     string // Full action reference (e.g., "actions/checkout@sha")
	Version string // Version tag (e.g., "v6.0.2") - only for SHA-pinned actions
}

var ExternalActions = struct {
	Buildpack            ExternalAction
	Checkout             ExternalAction
	CreateGitHubAppToken ExternalAction
	DeployCF             ExternalAction
	DeployKatee          ExternalAction
	DockerLogin          ExternalAction
	DockerPush           ExternalAction
	DownloadArtifact     ExternalAction
	RepositoryDispatch   ExternalAction
	Slack                ExternalAction
	Teams                ExternalAction
	UploadArtifact       ExternalAction
	Vault                ExternalAction
}{
	Buildpack:            ExternalAction{Ref: "springernature/ee-action-buildpack@v1"},
	Checkout:             ExternalAction{Ref: "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1", Version: "v7.0.1"},
	CreateGitHubAppToken: ExternalAction{Ref: "actions/create-github-app-token@f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc", Version: "v3.4.0"},
	DeployCF:             ExternalAction{Ref: "springernature/ee-action-deploy-cf@v1"},
	DeployKatee:          ExternalAction{Ref: "springernature/halfpipe-deploy-katee-resource@v1"},
	DockerLogin:          ExternalAction{Ref: "docker/login-action@8aa5831fb8d48d8f76594c7ddde61ae58019f550", Version: "v4.8.0"},
	DockerPush:           ExternalAction{Ref: "springernature/ee-action-docker-push@v1"},
	DownloadArtifact:     ExternalAction{Ref: "actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333", Version: "v8.0.2"},
	RepositoryDispatch:   ExternalAction{Ref: "peter-evans/repository-dispatch@28959ce8df70de7be546dd1250a005dd32156697", Version: "v4.0.1"},
	Slack:                ExternalAction{Ref: "slackapi/slack-github-action@0bc3581177d9a0f8d555e07689384b376528e8fa", Version: "v4.1.0"},
	Teams:                ExternalAction{Ref: "springernature/ee-action-ms-teams@v1"},
	UploadArtifact:       ExternalAction{Ref: "actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9", Version: "v7.0.2"},
	Vault:                ExternalAction{Ref: "hashicorp/vault-action@892a26828f195e65540a40b4768ae4571f51ebfc", Version: "v4.0.0"},
}

// GetAllSHAPinnedActions returns a map of SHA to version for all SHA-pinned actions.
// This is used for adding version comments to rendered YAML.
func GetAllSHAPinnedActions() map[string]string {
	result := make(map[string]string)
	v := reflect.ValueOf(ExternalActions)
	for _, field := range v.Fields() {
		a := field.Interface().(ExternalAction)
		if a.Version != "" {
			if _, sha, found := strings.Cut(a.Ref, "@"); found {
				result[sha] = a.Version
			}
		}
	}
	return result
}
