package cmds

import (
	"github.com/spf13/cobra"
	"os"
	"text/template"
)

func init() {
	rootCmd.AddCommand(actionsMigrationHelp)
}

var actionsMigrationHelp = &cobra.Command{
	Use:   "actions-migration-help",
	Short: "Prints out the steps needed to migrate from Concourse to Actions",
	Run: func(cmd *cobra.Command, args []string) {
		man, _ := getManifestAndController(formatInput(Input), nil)

		tpl, _ := template.New("").Parse(`
To migrate a Concourse pipeline to Actions you must do the following steps

1. Read the docs over at https://ee.public.springernature.app/rel-eng/github-actions/overview/

2. Pause the Concourse pipeline
   $ fly -t {{.Team}} pause-pipeline -p {{.Pipeline}}

3. Update the halfpipe file with the new top level key, 'platform: actions'

4. Render, commit and push the pipeline
   $ halfpipe
   $ git add .
   $ git commit -m "Added github actions workflow for {{.Pipeline}}"
   $ git push

5. View the workflow on GitHub
   $ halfpipe url

6. Delete the old Concourse pipeline
   $ fly -t {{.Team}} destroy-pipeline -p {{.Pipeline}}
`)

		data := struct {
			Team, Pipeline string
		}{
			Team:     man.Team,
			Pipeline: man.PipelineName(),
		}

		_ = tpl.Execute(os.Stdout, data)

	},
}
