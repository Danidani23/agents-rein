package web

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Danidani23/agents-rein/internal/adapters/fake"
	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
	"github.com/Danidani23/agents-rein/internal/app/2_services/machine"
	"github.com/Danidani23/agents-rein/internal/ports"
)

// post sends a form from the page's own origin, as the browser does.
func post(t *testing.T, client *http.Client, root string, path string, form url.Values) (*http.Response, string) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, root+path, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatalf("request %s: %v", path, err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Origin", strings.TrimSuffix(root, "/"))
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("post %s: %v", path, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return response, string(body)
}

// cloneOf is the folder of the one project clone the fixture made.
func cloneOf(t *testing.T, orchestrator orchestration.Orchestrator) string {
	t.Helper()
	clones, err := orchestrator.Organizations.ProjectClones()
	if err != nil || len(clones) != 1 {
		t.Fatalf("clones %+v err %v", clones, err)
	}
	return clones[0].ClonePath
}

// waitForRun waits until the page's current action has finished.
func waitForRun(t *testing.T, page *Page) {
	t.Helper()
	current := page.actions.latest()
	if current == nil {
		t.Fatalf("no action was started")
	}
	select {
	case <-current.done:
	case <-time.After(10 * time.Second):
		t.Fatalf("the action %s did not finish", current.Name)
	}
}

// runAction confirms an action's form and returns the page of its run once
// it has finished.
func runAction(t *testing.T, page *Page, client *http.Client, root string, path string, form url.Values) string {
	t.Helper()
	response, body := post(t, client, root, path, form)
	if response.StatusCode != http.StatusSeeOther || response.Header.Get("Location") != "/run" {
		t.Fatalf("confirm %s: status %d location %q body %q", path, response.StatusCode, response.Header.Get("Location"), body)
	}
	waitForRun(t, page)
	_, body = get(t, client, root+"run")
	return body
}

func TestSyncRunsFromTheProjectsPage(t *testing.T) {
	t.Run("the Projects page offers sync and reset for a clone here", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"projects?project=shop")
		folder := url.QueryEscape(cloneOf(t, orchestrator))
		containsAll(t, body, `href="/actions/sync?folder=`+folder+`"`, `href="/actions/sync?all=on"`, `href="/actions/reset-project?folder=`+folder+`"`)
	})
	t.Run("the preview says what sync does and names the files edited by hand", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		response, body := get(t, client, root+"actions/sync?folder="+url.QueryEscape(cloneOf(t, orchestrator)))
		if response.StatusCode != http.StatusOK {
			t.Fatalf("status %d: %s", response.StatusCode, body)
		}
		containsAll(t, body, "This will pull", ".claude/rules/go.md", `<form method="post" action="/actions/sync"`, `name="force"`)
	})
	t.Run("without force, the file edited by hand stops it and the run says so", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		body := runAction(t, page, client, root, "actions/sync", url.Values{"folder": {cloneOf(t, orchestrator)}})
		containsAll(t, body, "Sync shop", "was edited by hand since the last sync: .claude/rules/go.md", "refused")
		containsNone(t, body, "Next:", "<h2>Steps</h2>")
	})
	t.Run("with force, it syncs, keeps the edit in a snapshot and names the next step", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		body := runAction(t, page, client, root, "actions/sync", url.Values{"folder": {cloneOf(t, orchestrator)}, "force": {"on"}})
		containsAll(t, body, "synced organizations.dani.projects.shop", "were kept in the snapshot organizations.dani.projects.shop-", "Next:")
		containsNone(t, body, "refused")
	})
	t.Run("every clone, as sync --all does", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/sync?all=on")
		containsAll(t, body, "every project clone on this machine", "shop")
		body = runAction(t, page, client, root, "actions/sync", url.Values{"all": {"on"}, "force": {"on"}})
		containsAll(t, body, "Sync every clone", "synced organizations.dani.projects.shop")
	})
}

func TestResetProjectRunsFromTheProjectsPage(t *testing.T) {
	page, orchestrator := serveProjects(t, "Danidani23")
	client, root := signIn(t, page)
	folder := cloneOf(t, orchestrator)
	_, body := get(t, client, root+"actions/reset-project?folder="+url.QueryEscape(folder))
	containsAll(t, body, "This will put back the agent&#39;s files", `<form method="post" action="/actions/reset-project"`, `name="no-commit"`)
	body = runAction(t, page, client, root, "actions/reset-project", url.Values{"folder": {folder}})
	containsAll(t, body, "Reset shop", "restored", "Next:")
	clones, _ := orchestrator.Organizations.ProjectClones()
	if len(clones) != 0 {
		t.Fatalf("the clone is still registered: %+v", clones)
	}
}

func TestAnActionIsRefusedOutsideWhatThisMachineHas(t *testing.T) {
	t.Run("a folder that is not a clone rein initialised", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		elsewhere := t.TempDir()
		response, body := get(t, client, root+"actions/sync?folder="+url.QueryEscape(elsewhere))
		if response.StatusCode != http.StatusNotFound || !strings.Contains(body, "is not a project clone") {
			t.Fatalf("preview: status %d body %q", response.StatusCode, body)
		}
		response, _ = post(t, client, root, "actions/reset-project", url.Values{"folder": {elsewhere}})
		if response.StatusCode != http.StatusNotFound || page.actions.latest() != nil {
			t.Fatalf("confirm: status %d, run %+v", response.StatusCode, page.actions.latest())
		}
	})
	t.Run("without a login, it leads to Home and runs nothing", func(t *testing.T) {
		page, orchestrator := serveProjects(t)
		client, root := signIn(t, page)
		response, _ := post(t, client, root, "actions/sync", url.Values{"folder": {cloneOf(t, orchestrator)}})
		if response.StatusCode != http.StatusSeeOther || response.Header.Get("Location") != "/" || page.actions.latest() != nil {
			t.Fatalf("status %d location %q", response.StatusCode, response.Header.Get("Location"))
		}
	})
	t.Run("a form from another origin", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		request, _ := http.NewRequest(http.MethodPost, root+"actions/sync", strings.NewReader(url.Values{"folder": {cloneOf(t, orchestrator)}}.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("Origin", "https://elsewhere.example")
		response, err := client.Do(request)
		if err != nil {
			t.Fatalf("post: %v", err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusForbidden || page.actions.latest() != nil {
			t.Fatalf("status %d", response.StatusCode)
		}
	})
}

func TestTheCheckInThePages(t *testing.T) {
	t.Run("this machine shows what the check found, and the clone what concerns it", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"machine")
		containsAll(t, body, "What the check found", "The check has not run yet")
		folder := cloneOf(t, orchestrator)
		_, err := orchestrator.Findings.Keep([]machine.Finding{{Kind: machine.FindingBehind, Subject: folder, Detail: "dani changed on GitHub since this clone's last sync", Page: "/projects?org=dani&project=shop"}}, true)
		if err != nil {
			t.Fatalf("keep: %v", err)
		}
		_, body = get(t, client, root+"machine")
		containsAll(t, body, "behind", `<a href="/projects?org=dani&amp;project=shop">dani changed on GitHub since this clone&#39;s last sync</a>`, "Checked ")
		_, body = get(t, client, root+"projects?org=dani&project=shop")
		containsAll(t, body, `<p class="notice">dani changed on GitHub since this clone&#39;s last sync</p>`, "Automatic sync: off, turn it on")
	})
	t.Run("the switch turns a clone's automatic sync on and leads back", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		folder := cloneOf(t, orchestrator)
		response, body := post(t, client, root, "actions/auto-sync", url.Values{"folder": {folder}, "on": {"on"}})
		clones, _ := orchestrator.Organizations.ProjectClones()
		if response.StatusCode != http.StatusSeeOther || !clones[0].AutoSync {
			t.Fatalf("status %d body %q clones %+v", response.StatusCode, body, clones)
		}
		response, _ = post(t, client, root, "actions/auto-sync", url.Values{"folder": {t.TempDir()}, "on": {"on"}})
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("a folder that is no clone: status %d", response.StatusCode)
		}
	})
}

func TestLoginAndLogoutFromThePage(t *testing.T) {
	t.Run("log in shows GitHub's code as a step of its own, and ends logged in", func(t *testing.T) {
		page, orchestrator := serveProjects(t)
		client, root := signIn(t, page)
		body := runAction(t, page, client, root, "actions/login", url.Values{})
		containsAll(t, body, "asking GitHub for a code", `<li class="code" data-key="enter this code on GitHub">`, `<code class="code-value">ABCD-1234</code>`, "logged in as Danidani23; the token is in your keychain")
		logins, _ := orchestrator.Credentials.Logins()
		if len(logins) != 1 {
			t.Fatalf("logins %v", logins)
		}
	})
	t.Run("while the approval waits, the code is a step of its own with Copy and Open GitHub; once ended, the code alone", func(t *testing.T) {
		handler := windowWithApprovalWaiting(t)
		body := runPageWith(t, handler, `class="code-value"`)
		containsAll(t, body, `<li class="done" data-key="asking GitHub for a code">`, `<li class="code" data-key="enter this code on GitHub"><span class="text">enter this code on GitHub</span>`,
			`<code class="code-value">ABCD-1234</code><button type="button" class="secondary" data-copy="ABCD-1234">Copy</button><a class="button" href="https://github.com/login/device" target="_blank" rel="noopener" data-open-link>Open GitHub</a>`,
			"type it on GitHub&#39;s page and approve the Agents Rein app; it holds until ", `<li class="running" data-key="waiting for your approval on GitHub"><span class="text">waiting for your approval on GitHub</span>`)
		// nothing leads to GitHub's page before the code's step
		beforeTheCode, _, _ := strings.Cut(body, `data-key="enter this code on GitHub"`)
		containsNone(t, beforeTheCode, "data-open-link")
		visit(handler, http.MethodPost, "/run/cancel", url.Values{})
		body = runPageWith(t, handler, `class="headline`)
		containsAll(t, body, `<code class="code-value">ABCD-1234</code>`)
		containsNone(t, body, "data-copy", "Open GitHub", "it holds until")
	})
	t.Run("log out says what it does first, then deletes the token and keeps the account", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23", "Second")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/logout?login=Danidani23")
		containsAll(t, body, "This will delete the token of Danidani23 from your keychain. The account stays on this machine, logged out", `value="Danidani23"`)
		body = runAction(t, page, client, root, "actions/logout", url.Values{"login": {"Danidani23"}})
		containsAll(t, body, "logged out Danidani23; the account stays")
		logins, _ := orchestrator.Credentials.Logins()
		loggedIn, _, _ := orchestrator.Credentials.Standing("Danidani23")
		if !slices.Contains(logins, "Danidani23") || loggedIn {
			t.Fatalf("logins %v logged in %v", logins, loggedIn)
		}
		_, body = get(t, client, root+"accounts")
		containsAll(t, body, `<span class="warning">logged out</span> <span class="muted">· no token in the keychain</span>`, `<input type="hidden" name="account" value="Danidani23"><button type="submit" class="secondary">Log in</button>`)
		_, body = get(t, client, root+"actions/logout?login=Nobody")
		containsAll(t, body, "Nobody is not an account on this machine")
	})
	t.Run("an account is added on the host chosen, GitLab shown and refused", func(t *testing.T) {
		page, orchestrator := serveProjects(t)
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/account-add")
		containsAll(t, body, `<input type="radio" name="host" value="github" checked> GitHub`, `<input type="radio" name="host" value="gitlab" disabled> GitLab <span class="muted">· planned, not yet supported</span>`)
		body = runAction(t, page, client, root, "actions/account-add", url.Values{"host": {"gitlab"}})
		containsAll(t, body, "gitlab is planned, not yet supported")
		body = runAction(t, page, client, root, "actions/account-add", url.Values{"host": {"github"}})
		containsAll(t, body, `<code class="code-value">ABCD-1234</code>`, "added Danidani23 on GitHub; the token is in your keychain")
		logins, _ := orchestrator.Credentials.Logins()
		if len(logins) != 1 {
			t.Fatalf("logins %v", logins)
		}
	})
	t.Run("an account an organisation acts with cannot be removed; another one can", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23", "Second")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"accounts")
		containsAll(t, body, "<td>Danidani23</td>", "<td>dani</td>", "<td>Second</td>", `href="/actions/account-remove?login=Second"`)
		response, body := get(t, client, root+"actions/account-remove?login=Danidani23")
		if response.StatusCode != http.StatusConflict {
			t.Fatalf("status %d", response.StatusCode)
		}
		containsAll(t, body, "Danidani23 acts for dani. Disconnect each first, with rein org disconnect dani")
		_, body = get(t, client, root+"actions/account-remove?login=Second")
		containsAll(t, body, "This will delete the token of Second from your keychain and forget the account on this machine.")
		body = runAction(t, page, client, root, "actions/account-remove", url.Values{"login": {"Second"}})
		containsAll(t, body, "removed the account Second and its token")
		logins, _ := orchestrator.Credentials.Logins()
		if slices.Contains(logins, "Second") {
			t.Fatalf("logins %v", logins)
		}
	})
	t.Run("the window opens a link out in the browser, an https one only", func(t *testing.T) {
		var opened []string
		handler, _ := windowWith(t, func(link string) error {
			opened = append(opened, link)
			return nil
		})
		answer := visit(handler, http.MethodPost, "/open-link", url.Values{"link": {"https://github.com/login/device"}})
		refused := visit(handler, http.MethodPost, "/open-link", url.Values{"link": {"file:///etc/passwd"}})
		if answer.Code != http.StatusNoContent || refused.Code != http.StatusBadRequest || len(opened) != 1 || opened[0] != "https://github.com/login/device" {
			t.Fatalf("codes %d %d opened %v", answer.Code, refused.Code, opened)
		}
	})
}

func TestTheMachinesActions(t *testing.T) {
	t.Run("reset this machine shows what it does as the CLI says it, then resets", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"actions/reset-machine")
		containsAll(t, body, "reset machine is reset project for everything", "- forget 1 organisations and delete their clones under", "Reset this machine")
		body = runAction(t, page, client, root, "actions/reset-machine", url.Values{})
		containsAll(t, body, "reset done; 0 placements kept because they were not rein&#39;s", "removed  ")
		connected, _, _ := orchestrator.Organizations.List()
		if len(connected) != 0 {
			t.Fatalf("organisations %+v", connected)
		}
	})
	t.Run("a provider's key is removed after its preview; one not kept is said so", func(t *testing.T) {
		page, orchestrator := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		err := orchestrator.Credentials.StoreKey("DEEPSEEK_API_KEY", "sk-test")
		if err != nil {
			t.Fatalf("store: %v", err)
		}
		_, body := get(t, client, root+"actions/key-remove?name=DEEPSEEK_API_KEY")
		containsAll(t, body, "This will remove DEEPSEEK_API_KEY from your keychain")
		body = runAction(t, page, client, root, "actions/key-remove", url.Values{"name": {"DEEPSEEK_API_KEY"}})
		containsAll(t, body, "removed DEEPSEEK_API_KEY from your keychain")
		_, body = get(t, client, root+"actions/key-remove?name=DEEPSEEK_API_KEY")
		containsAll(t, body, "DEEPSEEK_API_KEY is not in your keychain")
	})
	t.Run("update is offered in a browser, never in the app's window", func(t *testing.T) {
		page, _ := serveProjects(t, "Danidani23")
		client, root := signIn(t, page)
		_, body := get(t, client, root+"machine")
		containsAll(t, body, `href="/actions/update"`)
		handler, _ := windowOf(t)
		if visit(handler, http.MethodGet, "/actions/update", nil).Code != http.StatusNotFound || strings.Contains(visit(handler, http.MethodGet, "/machine", nil).Body.String(), `href="/actions/update"`) {
			t.Fatalf("the window offers an update")
		}
	})
}

func TestDistillFromThePage(t *testing.T) {
	page, orchestrator := serveProjects(t, "Danidani23")
	client, root := signIn(t, page)
	_, body := get(t, client, root+"projects?org=dani&project=shop")
	if strings.Contains(body, `/actions/distill?folder=`) {
		t.Fatalf("Distill is offered without a snapshot")
	}
	// the clone's harness as init would have snapshotted it
	folder := cloneOf(t, orchestrator)
	_ = os.WriteFile(filepath.Join(folder, "CLAUDE.md"), []byte("## Style\n\nBe brief.\n"), 0o644)
	_, _, err := orchestrator.Snapshots.Take("claude-code", "organizations.dani.projects.shop", folder, []string{"CLAUDE.md"})
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	_, body = get(t, client, root+"projects?org=dani&project=shop")
	containsAll(t, body, `/actions/distill?folder=`)
	_, body = get(t, client, root+"actions/distill?folder="+url.QueryEscape(cloneOf(t, orchestrator)))
	containsAll(t, body, "This will turn the agent&#39;s files rein took from", "usually takes 5 to 10 minutes")
	body = runAction(t, page, client, root, "actions/distill", url.Values{"folder": {cloneOf(t, orchestrator)}})
	// the fixture's distiller is not there, which the run says, as the CLI does
	containsAll(t, body, "reading the snapshot", "the distiller")
}

// runPageWith fetches the window's run page until it holds text.
func runPageWith(t *testing.T, handler http.Handler, text string) string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		body := visit(handler, http.MethodGet, "/run", nil).Body.String()
		if strings.Contains(body, text) {
			return body
		}
		if time.Now().After(deadline) {
			t.Fatalf("the run page never held %q: %s", text, body)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// windowWithApprovalWaiting is the window of a machine without an account
// whose Add account runs until it is cancelled, GitHub never approving.
func windowWithApprovalWaiting(t *testing.T) http.Handler {
	t.Helper()
	home := t.TempDir()
	approvalWaits := &fake.Host{Login: "Danidani23", Pending: 1 << 30}
	services := orchestration.NewServices(home, approvalWaits, &fake.Repository{}, fake.NewState(), fake.NewDocuments(), []ports.Agent{&fake.Agent{Present: true, HomePath: t.TempDir()}}, &fake.Judge{Unavailable: "no judge"}, &fake.Lock{}, &fake.Keychain{}, &fake.Releases{Latest_: ports.Release{Version: "v0.1.0"}}, "v0.1.0", filepath.Join(home, "bin", "rein"))
	handler, err := Window(orchestration.New(services), "v0.1.0", Interrupt{}, WindowParts{})
	if err != nil {
		t.Fatalf("window: %v", err)
	}
	visit(handler, http.MethodPost, "/actions/account-add", url.Values{"host": {"github"}})
	return handler
}
