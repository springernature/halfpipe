package actions

import (
	"fmt"
	"slices"
	"strings"
)

const ActionOverrideEnvVar = "HALFPIPE_ACTION_OVERRIDE"

// ActionOverrides maps an action (e.g. "springernature/ee-action-docker-push") to the ref it should be rendered with.
type ActionOverrides map[string]string

func ParseActionOverrides(value string) (ActionOverrides, error) {
	overrides := ActionOverrides{}
	if strings.TrimSpace(value) == "" {
		return overrides, nil
	}

	for entry := range strings.SplitSeq(value, ",") {
		entry = strings.TrimSpace(entry)
		action, ref, err := parseActionOverride(entry)
		if err != nil {
			return nil, err
		}
		if _, exists := overrides[action]; exists {
			return nil, fmt.Errorf("%s: action '%s' is overridden more than once", ActionOverrideEnvVar, action)
		}
		overrides[action] = ref
	}
	return overrides, nil
}

func parseActionOverride(entry string) (action string, ref string, err error) {
	action, ref, found := strings.Cut(entry, "@")
	owner, _, hasRepo := strings.Cut(action, "/")
	if !found || ref == "" || owner == "" || !hasRepo || strings.Contains(ref, "@") {
		return "", "", fmt.Errorf("%s: invalid entry '%s', expected format 'owner/repo@ref'", ActionOverrideEnvVar, entry)
	}
	return action, ref, nil
}

func (o ActionOverrides) Warnings() (warnings []string) {
	for _, action := range o.sortedActions() {
		if !strings.HasPrefix(action, "springernature/") {
			warnings = append(warnings, fmt.Sprintf("%s: %s@%s is not a springernature action, the ee-runner requires it to be pinned to a SHA", ActionOverrideEnvVar, action, o[action]))
		}
	}
	return warnings
}

func (o ActionOverrides) sortedActions() []string {
	actions := make([]string, 0, len(o))
	for action := range o {
		actions = append(actions, action)
	}
	slices.Sort(actions)
	return actions
}

func (o ActionOverrides) String() string {
	var entries []string
	for _, action := range o.sortedActions() {
		entries = append(entries, action+"@"+o[action])
	}
	return strings.Join(entries, ",")
}

func (o ActionOverrides) header() string {
	if len(o) == 0 {
		return ""
	}
	return fmt.Sprintf("# WARNING: rendered with %s=%s, do not merge\n", ActionOverrideEnvVar, o)
}

// apply rewrites the ref of every step using an overridden action.
// It errors if an override does not match any step, as that is most likely a typo.
func (o ActionOverrides) apply(jobs Jobs) (Jobs, error) {
	used := map[string]bool{}
	for i, item := range jobs {
		job := item.Value.(Job)
		steps := slices.Clone(job.Steps)
		for j, step := range steps {
			action, _, found := strings.Cut(step.Uses, "@")
			if ref, overridden := o[action]; found && overridden {
				steps[j].Uses = action + "@" + ref
				used[action] = true
			}
		}
		job.Steps = steps
		jobs[i].Value = job
	}

	for _, action := range o.sortedActions() {
		if !used[action] {
			return nil, fmt.Errorf("%s: action '%s' is not used by the workflow", ActionOverrideEnvVar, action)
		}
	}
	return jobs, nil
}
