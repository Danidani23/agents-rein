package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Danidani23/agents-rein/internal/adapters/fake"
	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
	"github.com/Danidani23/agents-rein/internal/ports"
)

// ledHome checks that a response leads to Home.
func ledHome(t *testing.T, response *http.Response, what string) {
	t.Helper()
	if response.StatusCode != http.StatusSeeOther || response.Header.Get("Location") != "/" {
		t.Errorf("%s: status %d location %q, expected Home", what, response.StatusCode, response.Header.Get("Location"))
	}
}

func TestHome(t *testing.T) {
	t.Run("without an account, Home is a login per host, the other entries inactive and no menus in the top bar", func(t *testing.T) {
		page := servePage(t, false)
		client, root := signIn(t, page)
		_, body := get(t, client, root)
		containsAll(t, body, `<a class="brand" href="/">`, `<a href="/" aria-current="page">Home</a>`, `<span class="inactive" aria-disabled="true" title="Log in on Home first">This machine</span>`,
			`<span class="inactive" aria-disabled="true" title="Log in on Home first">Agents</span>`,
			`<form method="post" action="/actions/account-add" class="inline"><input type="hidden" name="host" value="github"><button type="submit">Log in with GitHub</button></form>`,
			`<span class="muted">GitLab · planned, not yet supported</span>`)
		containsNone(t, body, `href="/machine"`, `href="/organizations"`, `class="switch"`, "What rein knows")
	})
	t.Run("without an account, every other page and action leads to Home; the way in and the stylesheet answer", func(t *testing.T) {
		page := servePage(t, false)
		client, root := signIn(t, page)
		for _, path := range []string{"machine", "organizations", "organizations/dani", "projects?org=dani", "notifications", "accounts", "agents", "actions/reset-machine", "nowhere"} {
			response, _ := get(t, client, root+path)
			ledHome(t, response, path)
		}
		response, _ := post(t, client, root, "actions/reset-machine", url.Values{})
		ledHome(t, response, "the reset confirmed")
		if page.actions.latest() != nil {
			t.Fatalf("an action ran: %+v", page.actions.latest())
		}
		for _, path := range []string{"actions/account-add", "static/rein.css"} {
			response, _ := get(t, client, root+path)
			if response.StatusCode != http.StatusOK {
				t.Errorf("%s: status %d", path, response.StatusCode)
			}
		}
	})
	t.Run("with every account logged out, one login per account", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23", "Second")
		for _, login := range []string{"Danidani23", "Second"} {
			err := orchestrator.Credentials.Logout(login)
			if err != nil {
				t.Fatalf("logout %s: %v", login, err)
			}
		}
		client, root := signIn(t, page)
		_, body := get(t, client, root)
		containsAll(t, body, "Every account on this machine is logged out",
			`<input type="hidden" name="account" value="Danidani23"><button type="submit">Log in as Danidani23</button></form> <span class="muted">on GitHub · no token in the keychain</span>`,
			`<button type="submit">Log in as Second</button>`)
		containsNone(t, body, "Log in with GitHub")
		response, _ := get(t, client, root+"projects?project=shop")
		ledHome(t, response, "projects")
	})
	t.Run("an account added from Home opens the rest", func(t *testing.T) {
		page, _ := serveProjects(t)
		client, root := signIn(t, page)
		body := runAction(t, page, client, root, "actions/account-add", url.Values{"host": {"github"}})
		containsAll(t, body, `<code class="code-value">ABCD-1234</code>`, "added Danidani23 on GitHub")
		_, body = get(t, client, root)
		containsAll(t, body, "What rein knows", `<a href="/machine">This machine</a>`)
		response, _ := get(t, client, root+"machine")
		if response.StatusCode != http.StatusOK {
			t.Fatalf("This machine: status %d", response.StatusCode)
		}
	})
	t.Run("logged in, Home counts what rein knows, each count leading to its page", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23", "Second")
		err := orchestrator.Credentials.Logout("Second")
		if err != nil {
			t.Fatalf("logout: %v", err)
		}
		client, root := signIn(t, page)
		_, body := get(t, client, root)
		containsAll(t, body,
			`<a class="tile needs-you" href="/notifications"><span class="tile-count">1</span><span class="tile-label">Notifications</span></a>`,
			`<a class="tile" href="/accounts"><span class="tile-count">2</span><span class="tile-label">Accounts</span><span class="tile-detail">1 logged out</span></a>`,
			`<a class="tile" href="/organizations"><span class="tile-count">1</span><span class="tile-label">Organisations</span>`,
			`<a class="tile" href="/organizations"><span class="tile-count">1</span><span class="tile-label">Teams</span></a>`,
			`<a class="tile" href="/projects"><span class="tile-count">2</span><span class="tile-label">Projects</span><span class="tile-detail">1 cloned here</span></a>`,
			`<a class="tile" href="/machine"><span class="tile-count">0</span><span class="tile-label">Proposals waiting</span>`,
			`<a class="tile" href="/organizations"><span class="tile-count">8</span><span class="tile-label">Rules</span></a>`,
			`<a class="tile" href="/organizations"><span class="tile-count">1</span><span class="tile-label">Skills</span></a>`,
			`<a class="tile" href="/organizations"><span class="tile-count">0</span><span class="tile-label">Tool servers</span></a>`)
		_, body = get(t, client, root+"?account=Second")
		containsAll(t, body,
			`<a class="tile" href="/accounts?account=Second"><span class="tile-count">1</span><span class="tile-label">Accounts</span><span class="tile-detail">1 logged out</span></a>`,
			`<a class="tile" href="/organizations?account=Second"><span class="tile-count">0</span><span class="tile-label">Organisations</span>`,
			`<a class="tile" href="/organizations?account=Second"><span class="tile-count">0</span><span class="tile-label">Rules</span></a>`)
	})
	t.Run("in the window without a login, the questions a command waits on still answer", func(t *testing.T) {
		home := t.TempDir()
		state := fake.NewState()
		state.Current.Accounts = fake.Accounts("Danidani23")
		services := orchestration.NewServices(home, &fake.Host{Login: "Danidani23"}, &fake.Repository{}, state, fake.NewDocuments(), []ports.Agent{&fake.Agent{Present: true, HomePath: t.TempDir()}}, &fake.Judge{Unavailable: "no judge"}, &fake.Lock{}, &fake.Keychain{}, &fake.Releases{Latest_: ports.Release{Version: "v0.1.0"}}, "v0.1.0", filepath.Join(home, "bin", "rein"))
		handler, err := Window(orchestration.New(services), "v0.1.0", Interrupt{}, WindowParts{})
		if err != nil {
			t.Fatalf("window: %v", err)
		}
		if page := visit(handler, http.MethodGet, "/confirmations", nil).Body.String(); !strings.Contains(page, "Nothing waits") {
			t.Fatalf("confirmations: %s", page)
		}
		if page := visit(handler, http.MethodGet, "/machine", nil).Body.String(); !strings.Contains(page, `<meta http-equiv="refresh" content="0; url=/">`) {
			t.Fatalf("This machine: %s", page)
		}
	})
}
