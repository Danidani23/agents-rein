package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
)

func TestTheOrganizationsPage(t *testing.T) {
	t.Run("the list shows each organisation with its repository, account, projects and clones here", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"organizations")
		containsAll(t, body, `<a href="/organizations" aria-current="page">Organisations</a>`, `<a class="action" href="/actions/org-create"`, "lucide-plus", `<a class="action" href="/actions/org-connect"`, "lucide-link",
			// the slug and the status are values of their own, the repository its owner and name (D72)
			"<td><a href=\"/organizations/dani\">Dani</a></td>\n        <td><code>dani</code></td>\n        <td><span class=\"pill\">active</span></td>",
			`data-open-link>Danidani23/dani-agents</a>`, "<td>Danidani23</td>\n        <td>2</td>\n        <td>1</td>", `href="/actions/org-disconnect?slug=dani"`)
		// the active one is not offered to be made active
		containsNone(t, body, `href="/actions/org-use?slug=dani"`)
		// another account's filter leaves it out
		_, body = get(t, client, root+"organizations?account=Other")
		containsAll(t, body, "No organisation connected for Other.")
	})
	t.Run("a long repository is cut at its start, whole on hover", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23")
		_, err := orchestrator.CreateOrganization(orchestration.CreateOrganizationRequest{Name: "Acme", Owner: "Danidani23", RepositoryName: "acme-agent-settings-for-every-team-and-every-project", Private: true})
		if err != nil {
			t.Fatalf("second organisation: %v", err)
		}
		client, root := signIn(t, page)
		_, body := get(t, client, root+"organizations")
		repository := "Danidani23/acme-agent-settings-for-every-team-and-every-project"
		containsAll(t, body, `<span class="cut" title="`+repository+`">…`+repository[len(repository)-pathLength+1:]+"</span>")
	})
	t.Run("an organisation's page shows its teams, projects and labels", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"organizations/dani")
		containsAll(t, body, "<h1>Dani</h1>", `<a class="action undoes-work" href="/actions/org-disconnect?slug=dani"`, "1 of its 2 projects", "<td>Web</td><td><code>web</code></td>", "<code>blog</code>, <code>shop</code>",
			`<a href="/projects?org=dani&amp;project=shop">Shop</a>`, "cloned here", "<code>language</code>")
		containsNone(t, body, `href="/actions/org-use?slug=dani"`)
		response, body := get(t, client, root+"organizations/nowhere")
		if response.StatusCode != http.StatusNotFound || !strings.Contains(body, "nowhere is not an organisation connected on this machine") {
			t.Fatalf("unknown organisation answered %d: %s", response.StatusCode, body)
		}
	})
	t.Run("create asks what org create asks and refuses a name without a letter or a digit", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/org-create")
		containsAll(t, body, "org create makes a new org repository on GitHub", `<input type="text" name="name" value="">`, `<input type="text" name="owner" value="Danidani23" list="owner-suggestions"><datalist id="owner-suggestions"><option value="Danidani23"></datalist>`,
			`<select name="visibility"><option value="private" selected>private</option><option value="public">public</option></select>`, "empty: &lt;slug&gt;-agent-settings")
		response, body := post(t, client, root, "actions/org-create", url.Values{"name": {"!!!"}})
		if response.StatusCode != http.StatusBadRequest || !strings.Contains(body, "the name must contain at least one letter or digit") {
			t.Fatalf("create answered %d: %s", response.StatusCode, body)
		}
	})
	t.Run("connect asks for the repository and runs org connect", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/org-connect")
		containsAll(t, body, "rein clones the organisation&#39;s repository", `<input type="text" name="remote" value="">`)
		response, _ := post(t, client, root, "actions/org-connect", url.Values{"remote": {""}})
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("an empty remote answered %d", response.StatusCode)
		}
		body = runAction(t, page, client, root, "actions/org-connect", url.Values{"remote": {"https://github.com/Danidani23/dani-agents.git"}})
		containsAll(t, body, "refused:", "already connected")
		// the action is named by its repository, never by its address, which overflowed the menu
		containsAll(t, body, "<h1>Connect dani-agents</h1>")
		containsNone(t, body, "Connect https://")
	})
	t.Run("use and disconnect run from their previews", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/org-use?slug=dani")
		containsAll(t, body, "This will make dani the active organisation")
		body = runAction(t, page, client, root, "actions/org-use", url.Values{"slug": {"dani"}})
		containsAll(t, body, "active organisation: dani")
		_, body = get(t, client, root+"actions/org-disconnect?slug=dani")
		containsAll(t, body, "This will disconnect dani on this machine: forget it, remove its clone at", "forget 1 project registrations.", "These project clones keep their generated files until rein reset project runs in them", "rein never deletes one")
		body = runAction(t, page, client, root, "actions/org-disconnect", url.Values{"slug": {"dani"}})
		containsAll(t, body, "disconnected dani: removed the clone at", "no active organisation")
		_, body = get(t, client, root+"organizations")
		containsAll(t, body, "No organisation connected.")
	})
}
