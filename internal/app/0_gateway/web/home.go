package web

import (
	"html/template"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/Danidani23/agents-rein/internal/app/0_gateway/wording"
	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
	"github.com/Danidani23/agents-rein/internal/app/2_services/address"
)

// homePage is where the logo and the menu's first entry lead (D68): while
// no account of this machine is logged in, only the way in, a login per
// host for the first account or one per account to log in again;
// otherwise the counts of what rein knows, under the account filter, each
// leading to the page that lists them. Every count reads this machine's
// state and the organisations' clones as they are, never the network.
func homePage(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		view := homeView{frame: frameOf(request, report, version, "Home", "home", actions)}
		if !view.LoggedIn {
			if len(report.Accounts) == 0 {
				view.Hosts = hosts
			}
			for _, account := range report.Accounts {
				view.LoggedOut = append(view.LoggedOut, accountRow{Login: account.Login, Host: wording.HostName(account.Host), Reason: account.Reason})
			}
			render(writer, page, view, http.StatusOK)
			return
		}
		narrowed := orchestration.FilterByAccount(report, view.ChosenAccount)
		notifications := orchestration.ForAccount(orchestration.NotificationsOf(report, actions.confirmations.Waiting()), view.ChosenAccount)
		needsYou := tile{Count: len(notifications), Label: "Notifications", Link: view.NotificationsLink, NeedsYou: len(notifications) > 0}
		if len(notifications) == 0 {
			needsYou.Detail = "nothing needs you"
		}
		loggedOut := 0
		for _, account := range narrowed.Accounts {
			if !account.LoggedIn {
				loggedOut++
			}
		}
		accounts := tile{Count: len(narrowed.Accounts), Label: "Accounts", Detail: "all logged in", Link: view.AccountsLink}
		if loggedOut > 0 {
			accounts.Detail = strconv.Itoa(loggedOut) + " logged out"
		}
		teams, projects := 0, 0
		declared := map[string]int{}
		for _, organization := range narrowed.Organizations {
			description, err := orchestrator.DescribeOrganization(organization.Slug)
			if err != nil {
				view.Problems = append(view.Problems, organization.Slug+": "+err.Error())
				continue
			}
			teams += len(description.Teams)
			projects += len(description.Projects)
			declarations, err := orchestrator.ListDeclarations(organization.Slug, "")
			if err != nil {
				view.Problems = append(view.Problems, organization.Slug+": "+err.Error())
				continue
			}
			for _, declaration := range declarations {
				declared[declaration.Kind]++
			}
		}
		known := orchestrator.Agents()
		installed := 0
		for _, agent := range known {
			if agent.Installed {
				installed++
			}
		}
		agents := tile{Count: installed, Label: "Agents installed", Link: view.AgentsLink}
		if len(known) > 0 {
			agents.Detail = "of " + strconv.Itoa(len(known)) + " rein knows"
		}
		view.Counts = []tile{
			needsYou,
			accounts,
			{Count: len(narrowed.Organizations), Label: "Organisations", Detail: "connected here", Link: view.OrganizationsLink},
			{Count: teams, Label: "Teams", Link: view.OrganizationsLink},
			{Count: projects, Label: "Projects", Detail: strconv.Itoa(len(narrowed.Clones)) + " cloned here", Link: view.ProjectsLink},
			{Count: len(narrowed.Pending), Label: "Proposals waiting", Detail: "distilled, not sent", Link: view.MachineLink},
			agents,
		}
		for _, kind := range declarationKinds {
			view.Declarations = append(view.Declarations, tile{Count: declared[kind.name], Label: kind.label, Link: view.OrganizationsLink})
		}
		render(writer, page, view, http.StatusOK)
	})
}

// homeView is what Home shows in its frame: Hosts and LoggedOut while no
// account is logged in, the hosts a first account is added on or the
// accounts to log in again; otherwise Counts, what rein knows,
// Declarations, what the organisations' repositories hold by kind, and
// Problems, each organisation whose clone could not be read.
type homeView struct {
	frame
	Hosts        []formChoice
	LoggedOut    []accountRow
	Counts       []tile
	Declarations []tile
	Problems     []string
}

// tile is one count of Home: the number, what it counts, a note under
// it, the page that lists them, and whether something needs you.
type tile struct {
	Count    int
	Label    string
	Detail   string
	Link     string
	NeedsYou bool
}

// declarationKinds are the kinds Home counts, in its order, each with the
// name it shows.
var declarationKinds = []struct{ name, label string }{
	{address.Rules, "Rules"},
	{address.Skills, "Skills"},
	{address.Hooks, "Hooks"},
	{address.Permissions, "Permissions"},
	{address.MCPServers, "Tool servers"},
}

// openWithoutLogin are the addresses that answer while no account is
// logged in (D68): Home with the way in, the login and the account's
// adding, the run that shows the host's code, and the window's questions
// that a command such as rein reset machine, which needs no login, waits
// on.
var openWithoutLogin = []string{"/", "/actions/login", "/actions/account-add", "/run", "/run/events", "/run/cancel", "/confirmations", "/confirmations/answer"}

// behindLogin leads every other request to Home while no account of this
// machine is logged in, so an inactive menu entry is no way round it.
func behindLogin(orchestrator orchestration.Orchestrator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if strings.HasPrefix(request.URL.Path, "/static/") || slices.Contains(openWithoutLogin, request.URL.Path) {
			next.ServeHTTP(writer, request)
			return
		}
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		if !anyLoggedIn(report) {
			http.Redirect(writer, request, "/", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(writer, request)
	})
}

// anyLoggedIn says whether an account of this machine is logged in, as
// the keychain holds its token (Q70 a).
func anyLoggedIn(report orchestration.StatusReport) bool {
	for _, account := range report.Accounts {
		if account.LoggedIn {
			return true
		}
	}
	return false
}
