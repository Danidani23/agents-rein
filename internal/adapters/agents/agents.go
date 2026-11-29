// Package agents is the catalogue of the coding agents rein knows of: Claude
// Code, whose settings it writes, and the planned ones, which read AGENTS.md
// and Agent Skills (docs/concepts.md), each found by its command on the
// caller's PATH.
package agents

import (
	"github.com/Danidani23/agents-rein/internal/adapters/execute"
	"github.com/Danidani23/agents-rein/internal/ports"
)

// Catalogue looks for each agent's command on the Runner's PATH, the
// caller's. It is the AgentCatalogue port.
type Catalogue struct {
	Runner execute.Runner
}

var _ ports.AgentCatalogue = Catalogue{}

// known are the agents, each with the command its maker's documentation
// starts it with; claude-code is the claudecode adapter's name.
var known = []ports.KnownAgent{
	// https://code.claude.com/docs/en/setup
	{Name: "claude-code", Title: "Claude Code", Command: "claude"},
	// https://github.com/openai/codex
	{Name: "codex", Title: "Codex", Command: "codex"},
	// https://cursor.com/docs/cli/installation: the Cursor CLI is agent
	{Name: "cursor", Title: "Cursor", Command: "agent"},
	// https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference
	{Name: "github-copilot", Title: "GitHub Copilot", Command: "copilot"},
	// https://github.com/google-gemini/gemini-cli
	{Name: "gemini-cli", Title: "Gemini CLI", Command: "gemini"},
	// https://opencode.ai/docs
	{Name: "opencode", Title: "OpenCode", Command: "opencode"},
}

// Known lists the agents in that order, each Installed when its command is
// on the PATH.
func (catalogue Catalogue) Known() []ports.KnownAgent {
	listed := make([]ports.KnownAgent, len(known))
	for index, agent := range known {
		agent.Installed = catalogue.Runner.Preflight(agent.Command) == nil
		listed[index] = agent
	}
	return listed
}
