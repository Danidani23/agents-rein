package web

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Danidani23/agents-rein/internal/adapters/fake"
	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
	"github.com/Danidani23/agents-rein/internal/ports"
)

func TestTheAgentsPage(t *testing.T) {
	t.Run("each agent is one line, its logo and name a pill, the installed ones highlighted", func(t *testing.T) {
		home := t.TempDir()
		state := fake.NewState()
		state.Current.Accounts = fake.Accounts("Danidani23")
		services := orchestration.NewServices(home, &fake.Host{Login: "Danidani23"}, &fake.Repository{}, state, fake.NewDocuments(), []ports.Agent{&fake.Agent{Present: true, HomePath: t.TempDir(), HarnessFormat: "claude-code"}}, &fake.Judge{Unavailable: "no judge"}, &fake.Lock{}, &fake.Keychain{Tokens: map[string]ports.Token{"Danidani23": {Login: "Danidani23", AccessToken: "token", ExpiresAt: time.Now().Add(time.Hour)}}}, &fake.Releases{Latest_: ports.Release{Version: "v0.1.0"}}, "v0.1.0", filepath.Join(home, "bin", "rein"))
		services.Catalogue = &fake.Catalogue{Agents: []ports.KnownAgent{{Name: "cursor", Title: "Cursor", Command: "agent"}, {Name: "fake-agent", Title: "Fake", Command: "fake", Installed: true}}}
		handler, err := Window(orchestration.New(services), "v0.1.0", Interrupt{}, WindowParts{})
		if err != nil {
			t.Fatalf("window: %v", err)
		}
		body := visit(handler, http.MethodGet, "/agents", nil).Body.String()
		// the supported agent first; one without a logo of its own gets the terminal
		containsAll(t, body, `<a href="/agents" aria-current="page">Agents</a>`, `<span class="agent-pill installed">`, "lucide-terminal", `<span class="agent-name">Fake</span></span></td>
        <td><code>fake</code></td>
        <td>installed, rein writes its settings</td>`,
			`<svg aria-hidden="true" role="img" fill="currentColor"`, "<title>Cursor</title>", `<span class="agent-name">Cursor</span></span></td>
        <td><code>agent</code></td>
        <td class="muted">not installed, planned</td>`, "<h2>About this list</h2>")
		if strings.Count(body, "agent-pill installed") != 1 || strings.Index(body, ">Fake<") > strings.Index(body, ">Cursor<") {
			t.Fatalf("the installed one is not alone or not first: %s", body)
		}
	})
}
