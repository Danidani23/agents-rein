package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Danidani23/agents-rein/internal/app/2_services/refusal"
)

func newLintCommand(environment *commandEnvironment) *cobra.Command {
	return &cobra.Command{
		Use:   "lint <path>",
		Short: "Check the skills, rules and settings under a path",
		Long: "lint walks the path and checks every SKILL.md against the Agent Skills specification,\n" +
			"every rule file's frontmatter, every settings file's permission rules, and the skills\n" +
			"that share a name. Inside an org repository each finding also carries the address of the\n" +
			"declaration. Inside a git repository, what git ignores is left out, such as a scratch\n" +
			"folder. Exit 1 when it finds an error, 0 when only warnings or nothing. It needs no\n" +
			"config, so CI runs it on an org repository and you can run it on any folder.",
		Example: "  rein lint .\n  rein lint ~/.rein/orgs/<id>/declarations",
		Args:    cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			orchestrator, err := environment.orchestrate()
			if err != nil {
				return err
			}
			report, err := orchestrator.Lint(arguments[0])
			if err != nil {
				return err
			}
			for _, finding := range report.Findings {
				location := finding.Path
				if finding.Address != "" {
					location += " (" + finding.Address + ")"
				}
				fmt.Fprintf(environment.out, "%s: %s: %s\n", location, finding.Severity, finding.Message)
			}
			fmt.Fprintf(environment.out, "%d errors, %d warnings\n", report.Errors(), report.Warnings())
			if report.Errors() > 0 {
				return refusal.New(fmt.Sprintf("lint found %d errors", report.Errors()))
			}
			return nil
		},
	}
}
