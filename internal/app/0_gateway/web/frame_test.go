package web

import (
	"strings"
	"testing"

	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
)

func TestTheUserMenuShowsTheProjectAsAnotherLogin(t *testing.T) {
	page, _ := serveProjects(t, "Danidani23", "Other")
	client, root := signIn(t, page)
	_, body := get(t, client, root+"projects?project=shop")
	containsAll(t, body, `href="/projects?account=Other&amp;project=shop"`, `href="/projects?account=Danidani23&amp;project=shop"`, `href="/projects?project=shop"`, "All accounts", "<code>mine</code>")
	_, body = get(t, client, root+"projects?project=shop&account=Other")
	containsAll(t, body, "User other", "the login Other", "<code>theirs</code>")
	containsNone(t, body, "<code>mine</code>")
}

func TestTheOrganisationMenuListsTheConnectedOrganisations(t *testing.T) {
	page, orchestrator := serveProjects(t, "Danidani23")
	_, err := orchestrator.CreateOrganization(orchestration.CreateOrganizationRequest{Name: "Acme", Owner: "Danidani23", RepositoryName: "acme-agents", Private: true})
	if err != nil {
		t.Fatalf("second organisation: %v", err)
	}
	client, root := signIn(t, page)
	_, body := get(t, client, root+"projects?org=dani&project=shop")
	containsAll(t, body, `href="/projects?org=acme"`, `href="/projects?org=dani"`, "Project shop")
	_, body = get(t, client, root+"projects?org=acme")
	containsAll(t, body, "No project in acme yet")
	containsNone(t, body, "Project shop")
}

func TestTheNotificationsAndTheAccountFilter(t *testing.T) {
	page, orchestrator := serveProjects(t, "Danidani23", "Second")
	err := orchestrator.Credentials.Logout("Second")
	if err != nil {
		t.Fatalf("logout: %v", err)
	}
	client, root := signIn(t, page)
	t.Run("the menu counts what needs you, and each account in the top bar its own", func(t *testing.T) {
		_, body := get(t, client, root)
		containsAll(t, body, `Notifications <span class="count" aria-label="1 need you">1</span>`, `<summary>All accounts</summary>`, `All accounts <span class="muted">· 1 needs you</span>`, `Second <span class="muted">· 1 needs you</span>`)
	})
	t.Run("the page lists each with its account, narrowed to one account", func(t *testing.T) {
		_, body := get(t, client, root+"notifications")
		containsAll(t, body, `<td class="nowrap warning">logged-out</td><td>Second</td>`, `<a href="/accounts">no token in the keychain; log in again</a>`)
		_, body = get(t, client, root+"notifications?account=Danidani23")
		containsAll(t, body, "Nothing needs you on Danidani23")
	})
	t.Run("This machine shows one account's organisations and projects", func(t *testing.T) {
		_, body := get(t, client, root+"machine?account=Second")
		containsAll(t, body, `<span class="muted">none connected</span>`)
		containsNone(t, body, "<td>dani</td>")
		_, body = get(t, client, root+"machine?account=Danidani23")
		containsAll(t, body, `<a href="/projects?account=Danidani23&amp;org=dani&amp;project=shop">shop</a>`)
	})
}

func TestEachPageHasItsActionBar(t *testing.T) {
	page, _ := serveProjects(t, "Danidani23")
	client, root := signIn(t, page)
	for _, example := range []struct {
		path    string
		squares []string
	}{
		{"machine", []string{`<a class="action" href="/actions/update" aria-label="Update: Update rein to its latest release" data-hint="Update rein to its latest release">`, "lucide-download", "<span>Update</span>", `<a class="action undoes-work" href="/actions/reset-machine"`, "lucide-rotate-ccw", "<span>Reset</span>"}},
		{"accounts", []string{`<a class="action" href="/actions/account-add"`, "lucide-user-plus", "<span>Add account</span>"}},
		{"projects?project=shop", []string{`<a class="action" href="/actions/sync?all=on"`, "lucide-refresh-cw", "<span>Sync all</span>"}},
	} {
		_, body := get(t, client, root+example.path)
		// each square's icon is drawn inline and left to the name for a screen reader
		containsAll(t, body, append([]string{`<div class="action-bar">`, `<div class="actions" role="toolbar"`, `<svg aria-hidden="true"`}, example.squares...)...)
	}
	// a page without an action of its own shows its title alone in the bar
	_, body := get(t, client, root+"notifications")
	_, bar, found := strings.Cut(body, `<div class="action-bar">`)
	bar, _, _ = strings.Cut(bar, "</div>")
	if !found || !strings.Contains(bar, "<h1>Notifications</h1>") || strings.Contains(bar, `class="actions"`) {
		t.Errorf("the Notifications page's action bar should hold its title alone, got %q", bar)
	}
}

func TestValuesAreCutAtTheirPlannedLength(t *testing.T) {
	t.Run("a value no longer than its planned length stays whole, escaped", func(t *testing.T) {
		if shown := cutEnd("a<b", nameLength); shown != "a&lt;b" {
			t.Fatalf("shown %q", shown)
		}
	})
	t.Run("a longer name is cut at its end and whole on hover", func(t *testing.T) {
		name := "an organisation with a name far too long for a table"
		expected := `<span class="cut" title="` + name + `">` + string([]rune(name)[:nameLength-1]) + "…</span>"
		if shown := cutEnd(name, nameLength); string(shown) != expected {
			t.Fatalf("shown %q, expected %q", shown, expected)
		}
	})
	t.Run("a longer path is cut at its start, so its own folder stays in view", func(t *testing.T) {
		path := "/Users/dani/GitHub/dani/clients/acme/projects/agents-rein-settings"
		shown := string(cutStart(path, pathLength))
		if !strings.HasSuffix(shown, "…"+path[len(path)-pathLength+1:]+"</span>") || !strings.Contains(shown, `title="`+path+`"`) {
			t.Fatalf("shown %q", shown)
		}
	})
	t.Run("the title escapes what it holds", func(t *testing.T) {
		shown := string(cutEnd(`a "quoted" <name> that runs on and on past its length`, nameLength))
		if !strings.Contains(shown, `title="a &#34;quoted&#34; &lt;name&gt; that runs on and on past its length"`) {
			t.Fatalf("shown %q", shown)
		}
	})
}
