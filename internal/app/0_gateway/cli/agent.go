package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Danidani23/agents-rein/internal/app/0_gateway/wording"
)

func newAgentCommand(environment *commandEnvironment) *cobra.Command {
	agent := &cobra.Command{
		Use:   "agent",
		Short: "The coding agents rein knows of: which are installed and which rein writes settings for",
		Long: "rein writes the settings of Claude Code. Codex, Cursor, GitHub Copilot, Gemini CLI and\n" +
			"OpenCode are planned: each reads AGENTS.md and Agent Skills, so each becomes another output\n" +
			"of the same compiler. An agent counts as installed when its command is on your PATH.",
	}
	agent.AddCommand(newAgentListCommand(environment))
	return agent
}

func newAgentListCommand(environment *commandEnvironment) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the coding agents rein knows of, each installed or not, supported or planned",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, arguments []string) error {
			orchestrator, err := environment.orchestrate()
			if err != nil {
				return err
			}
			listed := orchestrator.Agents()
			titleWidth, commandWidth := 0, 0
			for _, agent := range listed {
				titleWidth = max(titleWidth, len(agent.Title))
				commandWidth = max(commandWidth, len(agent.Command))
			}
			for _, agent := range listed {
				fmt.Fprintf(environment.out, "%-*s  %-*s  %s\n", titleWidth, agent.Title, commandWidth, agent.Command, wording.AgentState(agent))
			}
			return nil
		},
	}
}
