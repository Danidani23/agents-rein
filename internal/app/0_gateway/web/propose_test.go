package web

import (
	"html"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
	"github.com/Danidani23/agents-rein/internal/app/2_services/proposal"
)

// servePendingProposal opens the Projects fixture with a proposal
// distilled from the shop clone's CLAUDE.md, its one section a rule waiting in the clone.
func servePendingProposal(t *testing.T) (page *Page, client *http.Client, root string, proposalPath string, orchestrator orchestration.Orchestrator) {
	t.Helper()
	page, orchestrator = serveProjects(t, "Danidani23")
	client, root = signIn(t, page)
	folder := cloneOf(t, orchestrator)
	_ = os.WriteFile(filepath.Join(folder, "CLAUDE.md"), []byte("## Handover\n\nOne block for all commands.\n"), 0o644)
	_, _, err := orchestrator.Snapshots.Take("claude-code", "organizations.dani.projects.shop", folder, []string{"CLAUDE.md"})
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	distilled, err := orchestrator.DistillHarness(orchestration.DistillRequest{Judge: "none", Directory: folder})
	if err != nil || len(distilled.Proposal.Candidates) != 1 {
		t.Fatalf("distill %+v err %v", distilled.Proposal.Candidates, err)
	}
	return page, client, root, distilled.File, orchestrator
}

func TestProposeFromThePage(t *testing.T) {
	t.Run("the Projects page leads from a waiting proposal to its review", func(t *testing.T) {
		_, client, root, proposalPath, _ := servePendingProposal(t)
		_, body := get(t, client, root+"projects?project=shop")
		containsAll(t, body, "A proposal waits: 1 candidate, distilled", `href="/actions/propose?proposal=`+url.QueryEscape(proposalPath)+`">Review and propose</a>`)
	})
	t.Run("the review lists the candidates with the levels the project offers, and the plan of the choices as saved", func(t *testing.T) {
		_, client, root, proposalPath, _ := servePendingProposal(t)
		response, body := get(t, client, root+"actions/propose?proposal="+url.QueryEscape(proposalPath))
		if response.StatusCode != http.StatusOK {
			t.Fatalf("review answered %d: %s", response.StatusCode, body)
		}
		containsAll(t, body, "<h1>Propose shop</h1>", `<input type="hidden" name="candidate-0" value="rules/handover">`, `name="include-0" checked`,
			`<option value="organizations.dani">organisation dani</option>`, `<option value="organizations.dani.teams.web">team web</option>`, `<option value="organizations.dani.projects.shop" selected>project shop</option>`, `<option value="organizations.dani.users.danidani23">user danidani23</option>`,
			"This will write 1 declarations from", "rules/handover  at organizations.dani.projects.shop", `<form method="post" action="/actions/propose" class="confirm">`)
	})
	t.Run("saving the choices writes them into the candidate's file and plans them", func(t *testing.T) {
		_, client, root, proposalPath, orchestrator := servePendingProposal(t)
		choices := url.Values{"proposal": {proposalPath}, "candidates": {"1"}, "candidate-0": {"rules/handover"}, "level-0": {"organizations.dani"}}
		response, body := post(t, client, root, "actions/propose-choices", choices)
		if response.StatusCode != http.StatusSeeOther || response.Header.Get("Location") != "/actions/propose?saved=on&proposal="+url.QueryEscape(proposalPath) {
			t.Fatalf("save: status %d location %q body %q", response.StatusCode, response.Header.Get("Location"), body)
		}
		saved, _ := orchestrator.ProposalFiles.Read(proposalPath)
		if saved.Candidates[0].Include || saved.Candidates[0].Level != "organizations.dani" {
			t.Fatalf("saved %+v", saved.Candidates[0])
		}
		// nothing goes, which propose refuses as it does in a terminal
		_, body = get(t, client, root+response.Header.Get("Location")[1:])
		containsAll(t, body, "The choices are saved in the proposal's files.", "nothing to propose")
		containsNone(t, body, `action="/actions/propose" class="confirm"`)
		choices.Set("include-0", "on")
		_, _ = post(t, client, root, "actions/propose-choices", choices)
		_, body = get(t, client, root+"actions/propose?proposal="+url.QueryEscape(proposalPath))
		containsAll(t, body, "rules/handover  at organizations.dani", `<option value="organizations.dani" selected>organisation dani</option>`)
	})
	t.Run("a conflict waits for its resolution, chosen on the page", func(t *testing.T) {
		_, client, root, proposalPath, orchestrator := servePendingProposal(t)
		document, _ := orchestrator.ProposalFiles.Read(proposalPath)
		document.Candidates[0].Conflict = &proposal.Conflict{With: []string{"organizations.dani.rules.testing"}}
		_ = document.WriteFolder(proposalPath)
		_, body := get(t, client, root+"actions/propose?proposal="+url.QueryEscape(proposalPath))
		containsAll(t, body, "conflicts with organizations.dani.rules.testing", `<input type="radio" name="resolution-0" value="override">`, html.EscapeString("rules/handover conflicts with organizations.dani.rules.testing and is not resolved"))
		containsNone(t, body, `name="include-0"`)
		_, _ = post(t, client, root, "actions/propose-choices", url.Values{"proposal": {proposalPath}, "candidates": {"1"}, "candidate-0": {"rules/handover"}, "level-0": {"organizations.dani.projects.shop"}, "resolution-0": {"override"}})
		_, body = get(t, client, root+"actions/propose?proposal="+url.QueryEscape(proposalPath))
		containsAll(t, body, `<input type="radio" name="resolution-0" value="override" checked>`, "This will write 1 declarations from")
	})
	t.Run("propose runs from the review and leads to the pull request", func(t *testing.T) {
		page, client, root, proposalPath, _ := servePendingProposal(t)
		body := runAction(t, page, client, root, "actions/propose", url.Values{"proposal": {proposalPath}})
		containsAll(t, body, "proposed 1 declarations on branch rein/propose-shop-", `<a class="button" href="https://github.com/Danidani23/dani-agents/pull/1" target="_blank" rel="noopener" data-open-link>Open the pull request</a>`, "review and merge it, then rein sync in each clone of its projects")
		_, body = get(t, client, root+"projects?project=shop")
		containsNone(t, body, "A proposal waits")
	})
	t.Run("a proposal not waiting in a clone here is refused", func(t *testing.T) {
		_, client, root, _, _ := servePendingProposal(t)
		elsewhere := filepath.Join(t.TempDir(), "proposal-elsewhere")
		response, body := get(t, client, root+"actions/propose?proposal="+url.QueryEscape(elsewhere))
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("review answered %d", response.StatusCode)
		}
		containsAll(t, body, "is not a proposal waiting in a project clone on this machine")
		response, _ = post(t, client, root, "actions/propose-choices", url.Values{"proposal": {elsewhere}, "candidates": {"0"}})
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("save answered %d", response.StatusCode)
		}
	})
}
