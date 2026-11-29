package web

import (
	"html/template"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
	"github.com/Danidani23/agents-rein/internal/app/2_services/machine"
)

// frame is what every page shows around its content: its title, its entry
// in the menu, the version, how many things need you, and the two menus of
// the top bar, the organisation and the account the page is narrowed to,
// every account at first (D62). The choice travels in the address as org
// and account and changes only what is shown, never the active
// organisation or the account that acts.
type frame struct {
	Title   string
	Current string
	Version string
	// LoggedIn says whether an account of this machine is logged in;
	// without one, the menu's entries other than Home are inactive and the
	// top bar shows no menus (D68).
	LoggedIn bool
	// HomeLink, MachineLink, OrganizationsLink, ProjectsLink,
	// AccountsLink, AgentsLink and NotificationsLink are the menu's
	// entries, the choice carried.
	HomeLink            string
	MachineLink         string
	OrganizationsLink   string
	ProjectsLink        string
	AccountsLink        string
	AgentsLink          string
	NotificationsLink   string
	OrganizationChoices []choice
	ChosenOrganization  string
	// AccountChoices are every account and each one, ChosenAccount the one
	// chosen, "" for every account.
	AccountChoices []choice
	ChosenAccount  string
	// Notifications counts what needs you, on every account (D63).
	Notifications int
	// Actions are what can be done on the page as a whole, the buttons of
	// its action bar (D65); a page without one shows its title alone.
	Actions []pageAction
	// Problem says why the address asks for something this machine does
	// not have.
	Problem string
	// RunName is the action running now or run last, RunActive whether it
	// still runs; while it does, a bar on every other page leads to it, and
	// the menu holds pages only (D71).
	RunName   string
	RunActive bool
	// InWindow is set in the app's window, Waiting the questions there.
	InWindow bool
	Waiting  int
	// organization is the chosen organisation, userLogin the login whose
	// user level the Projects page resolves, the chosen account or the one
	// the organisation acts with; query is the address's own.
	organization machine.OrganizationRef
	userLogin    string
	query        url.Values
}

// pageAction is one square of a page's action bar (D65, Q62 a): its icon,
// the short name under it, the hint shown on hover and focus, the preview
// it leads to, where the action is confirmed as its command is, and
// whether it undoes work, which draws it apart.
type pageAction struct {
	Icon       string
	Label      string
	Hint       string
	Link       string
	UndoesWork bool
}

// choice is one entry of a menu: what it shows, where it leads, a note
// beside it, and whether it is the one shown now.
type choice struct {
	Label  string
	Link   string
	Note   string
	Chosen bool
}

// switchView is one menu: its label, the entry shown now, and every entry.
type switchView struct {
	Label   string
	Chosen  string
	Choices []choice
}

// The planned lengths of the values the pages show (D72): a longer value is
// cut with an ellipsis and shown whole on hover.
const (
	nameLength        = 32
	pathLength        = 48
	descriptionLength = 64
)

// templateFunctions are what the templates call: switchOf builds a menu,
// chosenOf names the entry of a menu shown now, icon draws an icon, and
// cutName, cutPath and cutDescription show a value at its planned length.
var templateFunctions = template.FuncMap{
	"icon": iconOf,
	"cutName": func(name string) template.HTML {
		return cutEnd(name, nameLength)
	},
	"cutPath": func(path string) template.HTML {
		return cutStart(path, pathLength)
	},
	"cutDescription": func(description string) template.HTML {
		return cutEnd(description, descriptionLength)
	},
	"switchOf": func(label string, chosen string, choices []choice) switchView {
		return switchView{Label: label, Chosen: chosen, Choices: choices}
	},
	"chosenOf": func(choices []choice) string {
		for _, entry := range choices {
			if entry.Chosen {
				return entry.Label
			}
		}
		return ""
	},
}

// cutEnd is text up to length characters, a longer one cut at its end with
// an ellipsis and whole in its title, which shows on hover.
func cutEnd(text string, length int) template.HTML {
	characters := []rune(text)
	if len(characters) <= length {
		return template.HTML(template.HTMLEscapeString(text))
	}
	return cutWithTitle(text, string(characters[:length-1])+"…")
}

// cutStart is cutEnd cut at the start instead, for a path, whose end names
// the folder or the file itself.
func cutStart(text string, length int) template.HTML {
	characters := []rune(text)
	if len(characters) <= length {
		return template.HTML(template.HTMLEscapeString(text))
	}
	return cutWithTitle(text, "…"+string(characters[len(characters)-length+1:]))
}

// cutWithTitle shows shown, the whole text in its title.
func cutWithTitle(whole string, shown string) template.HTML {
	return template.HTML(`<span class="cut" title="` + template.HTMLEscapeString(whole) + `">` + template.HTMLEscapeString(shown) + `</span>`)
}

// iconOf is the icon of that name from icons/, Lucide's (ISC licence,
// beside them), drawn inline so it takes the text's colour and hidden from
// screen readers, which read the action's name; "" for a name not there.
func iconOf(name string) template.HTML {
	content, err := assets.ReadFile("icons/" + name + ".svg")
	if err != nil {
		return ""
	}
	return template.HTML(strings.Replace(string(content), "<svg", `<svg aria-hidden="true"`, 1))
}

// frameOf reads the choice from the request: the organisation named, or
// the active one; the account named, or every account.
func frameOf(request *http.Request, report orchestration.StatusReport, version string, title string, current string, actions *runner) frame {
	query := request.URL.Query()
	shown := frame{Title: title, Current: current, Version: version, LoggedIn: anyLoggedIn(report), query: query, InWindow: actions.confirmations != nil, Waiting: len(actions.confirmations.list())}
	latest := actions.latest()
	if latest != nil {
		shown.RunName, shown.RunActive = latest.Name, !latest.isFinished()
	}
	notifications := orchestration.NotificationsOf(report, actions.confirmations.Waiting())
	shown.Notifications = len(notifications)
	carried := carry(query, "org", "account")
	shown.HomeLink = link("/", carried)
	shown.MachineLink = link("/machine", carried)
	shown.OrganizationsLink = link("/organizations", carried)
	shown.ProjectsLink = link("/projects", carried)
	shown.AccountsLink = link("/accounts", carried)
	shown.AgentsLink = link("/agents", carried)
	shown.NotificationsLink = link("/notifications", carried)
	named := query.Get("org")
	for _, organization := range report.Organizations {
		if organization.Slug == named || (named == "" && organization.Slug == report.Active) {
			shown.organization = organization
		}
	}
	if named != "" && shown.organization.Slug == "" {
		shown.Problem = named + " is not an organisation connected here"
	}
	shown.ChosenOrganization = shown.organization.Slug
	for _, organization := range report.Organizations {
		target := carry(query, "account")
		target.Set("org", organization.Slug)
		shown.OrganizationChoices = append(shown.OrganizationChoices, choice{Label: organization.Slug, Link: link(request.URL.Path, target), Chosen: organization.Slug == shown.ChosenOrganization})
	}
	shown.ChosenAccount = query.Get("account")
	if shown.ChosenAccount != "" && !slices.Contains(report.Logins, shown.ChosenAccount) {
		shown.Problem = shown.ChosenAccount + " is not an account on this machine"
	}
	shown.userLogin = shown.ChosenAccount
	if shown.userLogin == "" {
		shown.userLogin = orchestration.ActingAccount(shown.organization, report.Accounts)
	}
	if len(report.Logins) > 0 {
		every := carry(query, "org", "project")
		shown.AccountChoices = append(shown.AccountChoices, choice{Label: "All accounts", Link: link(request.URL.Path, every), Note: noteOf(len(notifications)), Chosen: shown.ChosenAccount == ""})
	}
	for _, login := range report.Logins {
		target := carry(query, "org", "project")
		target.Set("account", login)
		shown.AccountChoices = append(shown.AccountChoices, choice{Label: login, Link: link(request.URL.Path, target), Note: noteOf(len(orchestration.ForAccount(notifications, login))), Chosen: login == shown.ChosenAccount})
	}
	return shown
}

// noteOf is the note a menu entry shows for what needs you, none for
// nothing.
func noteOf(count int) string {
	switch count {
	case 0:
		return ""
	case 1:
		return "1 needs you"
	}
	return strconv.Itoa(count) + " need you"
}

// carry keeps the named values of the address that are set.
func carry(query url.Values, keys ...string) url.Values {
	carried := url.Values{}
	for _, key := range keys {
		value := query.Get(key)
		if value != "" {
			carried.Set(key, value)
		}
	}
	return carried
}

// link is path with values as its query, or path alone without any.
func link(path string, values url.Values) string {
	encoded := values.Encode()
	if encoded == "" {
		return path
	}
	return path + "?" + encoded
}
