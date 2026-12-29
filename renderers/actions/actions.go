package actions

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/springernature/halfpipe/config"
	"github.com/springernature/halfpipe/renderers/shared"

	"github.com/springernature/halfpipe/manifest"
)

var globalEnv = Env{
	"ARTIFACTORY_PASSWORD": config.GitHubSecrets.ArtifactoryPassword,
	"ARTIFACTORY_URL":      config.GitHubSecrets.ArtifactoryURL,
	"ARTIFACTORY_USERNAME": config.GitHubSecrets.ArtifactoryUsername,
	"BUILD_VERSION":        "2.${{ github.run_number }}.0",
	"GIT_REVISION":         "${{ github.sha }}",
	"RUNNING_IN_CI":        "true",
}

type Actions struct {
	gitURI           string
	workingDir       string
	halfpipeFilePath string
	actionOverrides  ActionOverrides
}

func NewActions(gitURI string, halfpipeFilePath string) Actions {
	return Actions{gitURI: gitURI, halfpipeFilePath: halfpipeFilePath}
}

func (a Actions) WithActionOverrides(overrides ActionOverrides) Actions {
	a.actionOverrides = overrides
	return a
}

func (a Actions) PlatformURL(man manifest.Manifest) string {
	url := strings.Replace(a.gitURI, "git@github.com:", "https://github.com/", 1)
	url = strings.TrimSuffix(url, ".git")
	return fmt.Sprintf("%s/actions?query=workflow:%s", url, man.PipelineName())
}

func (a Actions) Render(man manifest.Manifest) (string, error) {
	w := Workflow{}
	w.Name = man.Pipeline
	w.On = a.triggers(man)
	w.Permissions = Permissions{
		Contents:       "read",
		Actions:        "read",
		SecurityEvents: "write",
		Packages:       "read",
	}
	w.Concurrency = "${{ github.workflow }}"
	if len(man.Tasks) > 0 {
		w.Env = globalEnv
		gitTrigger := man.Triggers.GetGitTrigger()
		if gitTrigger.BasePath != "" {
			w.Defaults.Run.WorkingDirectory = gitTrigger.BasePath
			a.workingDir = gitTrigger.BasePath
		}
		if a.workingDir == "" {
			a.workingDir = "."
		}

		w.Jobs = a.jobs(man.Tasks, man, nil)
		if hasVaultSecrets(w.Jobs) {
			w.Permissions.IDToken = "write"
		}
	}

	jobs, err := a.actionOverrides.apply(w.Jobs)
	if err != nil {
		return "", err
	}
	w.Jobs = jobs

	workflow, err := w.asYAML()
	if err != nil {
		return "", err
	}
	return a.actionOverrides.header() + workflow, nil
}

func hasVaultSecrets(jobs Jobs) bool {
	for _, item := range jobs {
		job, ok := item.Value.(Job)
		if !ok {
			continue
		}
		for _, step := range job.Steps {
			if step.Uses == ExternalActions.Vault.Ref {
				return true
			}
		}
	}
	return false
}

type parentTask struct {
	isParallel bool
	needs      []string
}

func (a *Actions) jobs(tasks manifest.TaskList, man manifest.Manifest, parent *parentTask) (jobs Jobs) {
	appendJob := func(taskSteps Steps, task manifest.Task, needs []string) {
		steps := checkoutCode(man.Triggers.GetGitTrigger())
		if task.ReadsFromArtifacts() {
			steps = append(steps, a.restoreArtifacts()...)
		}
		steps = append(steps, taskSteps...)

		notifications := task.GetBase().Notifications
		if notifications.NotificationsDefined() {
			steps = append(steps, notify(notifications)...)
		}

		job := Job{
			Name:           task.GetName(),
			RunsOn:         config.ActionsRunnerName,
			Steps:          convertSecrets(steps, man.Team),
			TimeoutMinutes: timeoutInMinutes(task.GetBase().Timeout),
			Needs:          needs,
		}

		if job.Name == "update" {
			job.Outputs = Outputs{"synced": "${{ steps.sync.outputs.synced }}"}
		}
		if slices.Contains(needs, "update") {
			job.If = "needs.update.outputs.synced == 'true'"
		}

		if ghTask, ok := task.(manifest.GitHubEnvironmentTask); ok {
			gitHubEnv := ghTask.GetGitHubEnvironment()
			if gitHubEnv.IsValid() {
				job.Environment = Environment{
					Name: gitHubEnv.Name,
					Url:  gitHubEnv.Url,
				}
			}
		}

		jobs = append(jobs, Jobs{{Key: idFromName(job.Name), Value: job}}[0])
	}

	for i, t := range tasks {
		needs := idsFromNames(tasks.PreviousTaskNames(i))
		if parent != nil {
			if parent.isParallel || i == 0 {
				needs = parent.needs
			}
		}
		switch task := t.(type) {
		case manifest.Update:
			appendJob(a.updateSteps(task, man), task, needs)
		case manifest.DockerPush:
			appendJob(a.dockerPushSteps(task, man), task, needs)
		case manifest.Run:
			appendJob(a.runSteps(task), task, needs)
		case manifest.DockerCompose:
			appendJob(a.dockerComposeSteps(task, man.Team), task, needs)
		case manifest.ConsumerIntegrationTest:
			appendJob(a.consumerIntegrationTestSteps(task, man), task, needs)
		case manifest.DeployMLModules:
			runTask := shared.ConvertDeployMLModules(task, man)
			appendJob(a.runSteps(runTask), task, needs)
		case manifest.DeployMLZip:
			runTask := shared.ConvertDeployMLZip(task, man)
			appendJob(a.runSteps(runTask), task, needs)
		case manifest.DeployCF:
			appendJob(a.deployCFSteps(task, man), task, needs)
		case manifest.DeployKatee:
			appendJob(a.deployKateeSteps(task, man), task, needs)
		case manifest.Buildpack:
			appendJob(a.buildpackSteps(task), task, needs)
		case manifest.CopyContainerImage:
			appendJob(a.copyContainerImageSteps(task), task, needs)
		case manifest.Parallel:
			jobs = append(jobs, a.jobs(task.Tasks, man, &parentTask{isParallel: true, needs: needs})...)
		case manifest.Sequence:
			jobs = append(jobs, a.jobs(task.Tasks, man, &parentTask{isParallel: false, needs: needs})...)
		}
	}

	return jobs
}

func checkoutCode(gitTrigger manifest.GitTrigger) Steps {
	token := Step{
		Name: "Generate GitHub App token",
		ID:   "app-token",
		Uses: ExternalActions.CreateGitHubAppToken.Ref,
		With: With{
			"client-id":   config.GitHubSecrets.HalfpipeBotClientID,
			"private-key": config.GitHubSecrets.HalfpipeBotPrivateKey,
			"owner":       "${{ github.repository_owner }}",
		},
	}
	configureGit := Step{
		Name: "Configure git",
		Run: fmt.Sprintf(`git config --global user.name '%[1]s[bot]'
git config --global user.email '%[1]s[bot]@users.noreply.github.com'
git config --global url."https://x-access-token:${{ steps.app-token.outputs.token }}@github.com/".insteadOf "git@github.com:"`, config.HalfpipeBotName),
		WorkingDirectory: ".",
	}
	checkout := Step{
		Name: "Checkout code",
		Uses: ExternalActions.Checkout.Ref,
		With: With{"lfs": true, "submodules": "recursive", "token": "${{ steps.app-token.outputs.token }}", "show-progress": false},
	}
	if !gitTrigger.Shallow {
		checkout.With["fetch-depth"] = 0
	}
	steps := Steps{token, configureGit, checkout}
	if gitTrigger.GitCryptKey != "" {
		steps = append(steps, Step{
			Name: "git-crypt unlock",
			Run:  "git-crypt unlock <(echo $GIT_CRYPT_KEY | base64 -d)",
			Env: Env{
				"GIT_CRYPT_KEY": gitTrigger.GitCryptKey,
			},
		})
	}
	return steps
}

func timeoutInMinutes(timeout string) int {
	d, err := time.ParseDuration(timeout)
	if err != nil {
		return 60
	}
	return int(d.Minutes())
}

func idFromName(name string) string {
	re := regexp.MustCompile(`[^a-z_0-9\-]`)
	return re.ReplaceAllString(strings.ToLower(name), "_")
}

func idsFromNames(names []string) []string {
	for i, n := range names {
		names[i] = idFromName(n)
	}
	return names
}

func dockerLogin(image, username, password string) Steps {
	// check login step is needed
	if username == "" || strings.HasPrefix(image, config.DockerRegistry) {
		return Steps{}
	}

	step := Step{
		Name: "Login to Docker Registry",
		Uses: ExternalActions.DockerLogin.Ref,
		With: With{
			"username": username,
			"password": password,
		},
	}

	// set registry if not docker hub by counting slashes
	// docker hub format: repository:tag or user/repository:tag
	// other registries:  another.registry/user/repository:tag
	if registry, _, found := strings.Cut(image, "/"); found {
		step.With["registry"] = registry
	}
	return Steps{step}
}
