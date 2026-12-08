package config

import "fmt"

// GCP workload identity federation (WIF) for Concourse pipelines.
// The pool and provider are managed by ee-cloud (internal/terraform/modules/gcp-base/workload.tf).
const (
	GCPWIFPool               = "projects/720723628475/locations/global/workloadIdentityPools/ee-pipelines"
	GCPWIFConcourseAudience  = "//iam.googleapis.com/" + GCPWIFPool + "/providers/concourse"
	GCPWIFConcourseVarSource = "gcp-wif"
)

// GCPWIFConcoursePrincipal is the principal a Concourse pipeline authenticates as.
// pipeline must be the rendered pipeline name, i.e. manifest.PipelineName().
func GCPWIFConcoursePrincipal(team, pipeline string) string {
	return fmt.Sprintf("principal://iam.googleapis.com/%s/subject/%s/%s", GCPWIFPool, team, pipeline)
}

// GCPWIFConcourseTeamPrincipalSet matches all Concourse pipelines of a team.
func GCPWIFConcourseTeamPrincipalSet(team string) string {
	return fmt.Sprintf("principalSet://iam.googleapis.com/%s/attribute.team/%s", GCPWIFPool, team)
}
