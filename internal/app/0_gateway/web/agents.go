package web

import (
	"html/template"
	"net/http"

	"github.com/Danidani23/agents-rein/internal/app/0_gateway/wording"
	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
)

// agentsPage shows the coding agents rein knows of as pills, each with its
// logo, the installed ones highlighted (P7.6), as rein agent list does.
func agentsPage(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		view := agentsView{frame: frameOf(request, report, version, "Agents", "agents", actions)}
		for _, agent := range orchestrator.Agents() {
			view.Agents = append(view.Agents, agentPill{Logo: "agents/" + agent.Name, Title: agent.Title, Command: agent.Command, Installed: agent.Installed, State: wording.AgentState(agent)})
		}
		render(writer, page, view, http.StatusOK)
	})
}

// agentsView is what the Agents page shows in its frame.
type agentsView struct {
	frame
	Agents []agentPill
}

// agentPill is one agent: its logo under icons/, which falls back to a
// terminal where there is none, its name, its command and where it stands.
type agentPill struct {
	Logo      string
	Title     string
	Command   string
	Installed bool
	State     string
}
