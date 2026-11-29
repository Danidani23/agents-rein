package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// refusedWith checks that a form was refused with the status and the
// reason.
func refusedWith(t *testing.T, response *http.Response, body string, status int, reason string) {
	t.Helper()
	if response.StatusCode != status || !strings.Contains(body, reason) {
		t.Fatalf("expected %d with %q, got %d: %s", status, reason, response.StatusCode, body)
	}
}

func TestChangesOnAnOrganizationPage(t *testing.T) {
	t.Run("the page offers new teams, projects and categories in its bar and each row's changes", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"organizations/dani")
		containsAll(t, body, `<a class="action" href="/actions/team-create?org=dani"`, "lucide-users", `<a class="action" href="/actions/project-create?org=dani"`, "lucide-folder-plus", `<a class="action" href="/actions/label-add?org=dani"`, "lucide-tag",
			`<a class="action undoes-work" href="/actions/org-destroy?slug=dani"`, "lucide-trash-2",
			`href="/actions/team-edit?org=dani&team=web">Edit</a>`, `href="/actions/project-edit?org=dani&project=shop">Edit</a>`,
			`href="/actions/label-add?org=dani&category=kind">Add value</a>`, `href="/actions/label-remove?org=dani&category=kind">Remove value</a>`, `href="/actions/label-set?org=dani&category=kind">Change</a>`)
	})
	t.Run("a team is created and edited, an unchanged description refused", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/team-create?org=dani")
		containsAll(t, body, "team create adds a team to an organisation", `<input type="hidden" name="org" value="dani">`, `<input type="text" name="name" value="">`)
		response, body := post(t, client, root, "actions/team-create", url.Values{"org": {"dani"}, "name": {"!!!"}})
		refusedWith(t, response, body, http.StatusBadRequest, "the name must contain at least one letter or digit")
		body = runAction(t, page, client, root, "actions/team-create", url.Values{"org": {"dani"}, "name": {"Data"}, "description": {"the data team"}})
		containsAll(t, body, "created team data (Data) in dani", "pushed to main", `<a class="button secondary" href="/organizations/dani">Back to Dani</a>`)
		_, body = get(t, client, root+"organizations/dani")
		containsAll(t, body, "<code>data</code>", "the data team")
		_, body = get(t, client, root+"actions/team-edit?org=dani&team=data")
		containsAll(t, body, `<input type="hidden" name="team" value="data">`, `<input type="text" name="description" value="the data team">`)
		response, body = post(t, client, root, "actions/team-edit", url.Values{"org": {"dani"}, "team": {"data"}, "description": {"the data team"}})
		refusedWith(t, response, body, http.StatusBadRequest, "nothing changed on team data")
		body = runAction(t, page, client, root, "actions/team-edit", url.Values{"org": {"dani"}, "team": {"data"}, "description": {"data and analytics"}})
		containsAll(t, body, "changed team data (Data) in dani: description")
		response, body = get(t, client, root+"actions/team-edit?org=dani&team=nowhere")
		refusedWith(t, response, body, http.StatusNotFound, "does not exist in dani")
	})
	t.Run("a project is created with its teams and labels, a missing team or required label refused", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/project-create?org=dani")
		containsAll(t, body, "project create adds a project", `<input type="checkbox" name="team" value="web"> Web`, `<input type="radio" name="label.kind" value="service"> service`,
			`<input type="radio" name="label.data" value="" checked> none`, `<input type="checkbox" name="label.language" value="go"> go`, `<input type="text" name="path" value=".">`)
		response, body := post(t, client, root, "actions/project-create", url.Values{"org": {"dani"}, "name": {"Docs"}})
		refusedWith(t, response, body, http.StatusBadRequest, "pick at least one team")
		response, body = post(t, client, root, "actions/project-create", url.Values{"org": {"dani"}, "name": {"Docs"}, "team": {"web"}})
		refusedWith(t, response, body, http.StatusBadRequest, "pick a value of the required label categories kind")
		body = runAction(t, page, client, root, "actions/project-create", url.Values{"org": {"dani"}, "name": {"Docs"}, "team": {"web"}, "label.kind": {"library"}, "label.language": {"go", "dart"}, "label.data": {""}, "path": {"."}})
		containsAll(t, body, "created project docs (Docs) in dani for the team(s) web", "Back to Dani")
		_, body = get(t, client, root+"organizations/dani")
		containsAll(t, body, `<a href="/projects?org=dani&amp;project=docs">Docs</a>`, "<code>kind:library</code>", "<code>language:dart</code>")
	})
	t.Run("a project is edited from its values, an unchanged one refused", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/project-edit?org=dani&project=shop")
		containsAll(t, body, "Edit project Shop", `<input type="checkbox" name="team" value="web" checked>`, `<input type="checkbox" name="label.language" value="go" checked>`)
		form := url.Values{"org": {"dani"}, "project": {"shop"}, "team": {"web"}, "label.language": {"go"}, "path": {"."}}
		response, body := post(t, client, root, "actions/project-edit", form)
		refusedWith(t, response, body, http.StatusBadRequest, "pick a value of the required label categories kind")
		form.Set("label.kind", "service")
		body = runAction(t, page, client, root, "actions/project-edit", form)
		containsAll(t, body, "changed project shop (Shop) in dani: labels")
		response, body = post(t, client, root, "actions/project-edit", form)
		refusedWith(t, response, body, http.StatusBadRequest, "nothing changed on project shop")
	})
	t.Run("the registry: a value added and removed, a carried one refused, a category changed and one added", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/label-add?org=dani&category=kind")
		containsAll(t, body, "Add a value to kind", "Its values now", "<code>cli</code>", `<input type="hidden" name="category" value="kind">`, `<input type="text" name="value" value="">`)
		body = runAction(t, page, client, root, "actions/label-add", url.Values{"org": {"dani"}, "category": {"kind"}, "value": {"worker"}, "description": {"a background worker"}})
		containsAll(t, body, "added kind:worker to the registry of dani", "registry: ", "pushed to main")
		_, body = get(t, client, root+"actions/label-remove?org=dani&category=language")
		containsAll(t, body, `<input type="radio" name="value" value="go" disabled> go <span class="muted">· carried by shop; edit them first</span>`, `<input type="radio" name="value" value="rust"> rust`)
		body = runAction(t, page, client, root, "actions/label-remove", url.Values{"org": {"dani"}, "category": {"kind"}, "value": {"worker"}})
		containsAll(t, body, "removed kind:worker from the registry of dani")
		_, body = get(t, client, root+"actions/label-set?org=dani&category=data")
		containsAll(t, body, `<input type="radio" name="required" value="optional" checked>`, `<input type="radio" name="multiple" value="one" checked>`)
		response, body := post(t, client, root, "actions/label-set", url.Values{"org": {"dani"}, "category": {"data"}, "required": {"optional"}, "multiple": {"one"}})
		refusedWith(t, response, body, http.StatusBadRequest, "nothing changed on the category data")
		body = runAction(t, page, client, root, "actions/label-set", url.Values{"org": {"dani"}, "category": {"data"}, "required": {"required"}, "multiple": {"one"}})
		containsAll(t, body, "the category data in dani is required, one value per project")
		_, body = get(t, client, root+"actions/label-add?org=dani")
		containsAll(t, body, "Add a label category to Dani", `<input type="text" name="category" value="">`, "First value", `<input type="checkbox" name="required">`, `<input type="checkbox" name="multiple">`)
		response, body = post(t, client, root, "actions/label-add", url.Values{"org": {"dani"}, "category": {"Bad Name"}, "value": {"x"}})
		refusedWith(t, response, body, http.StatusBadRequest, "the category is lowercase letters, digits and single hyphens only")
		body = runAction(t, page, client, root, "actions/label-add", url.Values{"org": {"dani"}, "category": {"compliance"}, "value": {"sox"}, "required": {"on"}})
		containsAll(t, body, "created the category compliance with compliance:sox in dani")
		_, body = get(t, client, root+"organizations/dani")
		containsAll(t, body, "<code>compliance</code>", "one value, required")
	})
	t.Run("destroy disconnects, then shows the steps to delete the repository by hand", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/org-destroy?slug=dani")
		containsAll(t, body, "This will disconnect dani on this machine", "The repository Danidani23/dani-agents on GitHub stays; rein never deletes a repository.", `<form method="post" action="/actions/org-destroy"`, "Destroy dani")
		body = runAction(t, page, client, root, "actions/org-destroy", url.Values{"slug": {"dani"}})
		containsAll(t, body, "disconnected dani: removed the clone at", "To delete Danidani23/dani-agents on GitHub by hand:", "1. Open https://github.com/Danidani23/dani-agents/settings", "Danger Zone",
			`<a class="button" href="https://github.com/Danidani23/dani-agents/settings" target="_blank" rel="noopener" data-open-link>Open its settings on GitHub</a>`, `<a class="button secondary" href="/organizations">Back to Organisations</a>`)
	})
}
