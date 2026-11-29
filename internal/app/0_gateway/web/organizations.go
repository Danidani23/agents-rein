package web

import (
	"html/template"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/Danidani23/agents-rein/internal/app/0_gateway/wording"
	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
	"github.com/Danidani23/agents-rein/internal/app/2_services/machine"
)

// organizationsPage lists the connected organisations under the account
// the top bar chose (D67), as rein org list does: each with its
// repository, the account it acts with, whether it is the active one, its
// projects and the clones of them here.
func organizationsPage(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		view := organizationsView{frame: frameOf(request, report, version, "Organisations", "organizations", actions)}
		view.Actions = []pageAction{
			{Icon: "plus", Label: "Create", Hint: "Create an organisation: its repository on GitHub, main protected, connected to this machine", Link: "/actions/org-create"},
			{Icon: "link", Label: "Connect", Hint: "Connect an organisation whose repository exists", Link: "/actions/org-connect"},
		}
		for _, organization := range orchestration.FilterByAccount(report, view.ChosenAccount).Organizations {
			view.Organizations = append(view.Organizations, organizationRowOf(orchestrator, report, organization))
		}
		render(writer, page, view, http.StatusOK)
	})
}

// organizationsView is what the Organisations page shows in its frame.
type organizationsView struct {
	frame
	Organizations []organizationRow
}

// organizationRow is one connected organisation: its name from its
// record, its repository and that repository on the web, "" for a remote
// that is not a web address, the account it acts with, its projects and
// the clones of them here, and its own page; Problem says why its record
// could not be read.
type organizationRow struct {
	Slug       string
	Name       string
	Active     bool
	Repository string
	Link       string
	Login      string
	Projects   int
	ClonesHere int
	Page       string
	Problem    string
}

// organizationRowOf reads one organisation's record from its clone as it
// is, without pulling.
func organizationRowOf(orchestrator orchestration.Orchestrator, report orchestration.StatusReport, organization machine.OrganizationRef) organizationRow {
	repository := strings.TrimSuffix(strings.TrimPrefix(organization.Remote, "https://"), ".git")
	// the owner and the name, the host left to the link and its hover (D72)
	shown := repository
	if strings.HasPrefix(organization.Remote, "https://") {
		_, shown, _ = strings.Cut(repository, "/")
	}
	row := organizationRow{Slug: organization.Slug, Name: organization.Slug, Active: organization.Slug == report.Active, Repository: shown, Login: orchestration.ActingAccount(organization, report.Accounts), Page: "/organizations/" + url.PathEscape(organization.Slug)}
	if strings.HasPrefix(organization.Remote, "https://") {
		row.Link = "https://" + repository
	}
	for _, clone := range report.ProjectClones {
		if clone.Organization == organization.ID {
			row.ClonesHere++
		}
	}
	description, err := orchestrator.DescribeOrganization(organization.Slug)
	if err != nil {
		row.Problem = err.Error()
		return row
	}
	row.Name, row.Projects = description.Name, len(description.Projects)
	return row
}

// organizationPage shows one organisation: what the list says of it, and
// its teams, projects and labels from its clone as it is (D67).
func organizationPage(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		slug := request.PathValue("slug")
		view := organizationView{frame: frameOf(request, report, version, slug, "organizations", actions)}
		index := slices.IndexFunc(report.Organizations, func(organization machine.OrganizationRef) bool { return organization.Slug == slug })
		if index < 0 {
			view.Problem = slug + " is not an organisation connected on this machine"
			render(writer, page, view, http.StatusNotFound)
			return
		}
		view.Organization = organizationRowOf(orchestrator, report, report.Organizations[index])
		view.Title = view.Organization.Name
		description, err := orchestrator.DescribeOrganization(slug)
		// its records change from its page when its clone can be read (P4.10)
		if err == nil {
			query := "?org=" + url.QueryEscape(slug)
			view.Actions = append(view.Actions,
				pageAction{Icon: "users", Label: "New team", Hint: "Create a team: a record that projects name as theirs, pushed to main", Link: "/actions/team-create" + query},
				pageAction{Icon: "folder-plus", Label: "New project", Hint: "Create a project record with its teams, labels and path; rein init binds a clone to it later", Link: "/actions/project-create" + query},
				pageAction{Icon: "tag", Label: "New category", Hint: "Add a label category with its first value, for projects to pick from", Link: "/actions/label-add" + query},
			)
		}
		if !view.Organization.Active {
			view.Actions = append(view.Actions, pageAction{Icon: "circle-check", Label: "Use", Hint: "Make it the active organisation, where commands outside a project go", Link: "/actions/org-use?slug=" + url.QueryEscape(slug)})
		}
		view.Actions = append(view.Actions,
			pageAction{Icon: "unlink", Label: "Disconnect", Hint: "Forget it on this machine and remove its clone; its repository stays", Link: "/actions/org-disconnect?slug=" + url.QueryEscape(slug), UndoesWork: true},
			pageAction{Icon: "trash-2", Label: "Destroy", Hint: "Disconnect it, then the steps to delete its repository by hand; rein never deletes one", Link: "/actions/org-destroy?slug=" + url.QueryEscape(slug), UndoesWork: true},
		)
		if err != nil {
			view.Problem = err.Error()
			render(writer, page, view, http.StatusOK)
			return
		}
		cloned := map[string]bool{}
		for _, clone := range report.Clones {
			cloned[clone.Address] = true
		}
		view.Teams = description.Teams
		view.Labels = description.LabelCategories
		for _, project := range description.Projects {
			view.Projects = append(view.Projects, projectLine{ProjectSummary: project, ClonedHere: cloned[addressOfProject(slug, project.Slug)], Page: "/projects?org=" + url.QueryEscape(slug) + "&project=" + url.QueryEscape(project.Slug)})
		}
		render(writer, page, view, http.StatusOK)
	})
}

// organizationView is one organisation's page.
type organizationView struct {
	frame
	Organization organizationRow
	Teams        []orchestration.TeamSummary
	Projects     []projectLine
	Labels       []orchestration.LabelCategorySummary
}

// projectLine is one project of the organisation, whether it is cloned
// here, and its Projects page.
type projectLine struct {
	orchestration.ProjectSummary
	ClonedHere bool
	Page       string
}

// orgUsePreview says what making an organisation the active one does.
func orgUsePreview(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		slug := request.FormValue("slug")
		view := previewView{frame: frameOf(request, report, version, "Use "+slug, "organizations", actions), Action: "/actions/org-use", Confirm: "Use " + slug, Back: "/organizations/" + url.PathEscape(slug), Busy: actions.runningName()}
		problem, status := connectedProblem(report, slug)
		if problem != "" {
			view.Problem = problem
			render(writer, page, view, status)
			return
		}
		view.Hidden = []formField{{Name: "slug", Value: slug}}
		view.Summary = []string{wording.UseOrganization(slug)}
		render(writer, page, view, http.StatusOK)
	})
}

// orgUseAction makes an organisation the active one, as rein org use does,
// under the machine lock as any change.
func orgUseAction(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		slug := request.FormValue("slug")
		problem, status := connectedProblem(report, slug)
		begin(writer, request, actions, problem, status, "Use "+slug, func(current *run) (done outcome, err error) {
			release, err := lockFor(current, orchestrator, "rein org use "+slug, "")
			if err != nil {
				return joinedOutcome(err)
			}
			defer func() { release(err) }()
			err = orchestrator.Organizations.Use(slug)
			if err != nil {
				return outcome{}, err
			}
			return outcome{Headline: "active organisation: " + slug}, nil
		}, func() previewView {
			return previewView{frame: frameOf(request, report, version, "Use "+slug, "organizations", actions)}
		}, page)
	})
}

// connectedProblem says why slug names no organisation an action can act
// on: no account, or none connected by that slug.
func connectedProblem(report orchestration.StatusReport, slug string) (problem string, status int) {
	if len(report.Logins) == 0 {
		return "not logged in; Add account on Accounts, which opens GitHub's device flow", http.StatusForbidden
	}
	for _, organization := range report.Organizations {
		if organization.Slug == slug {
			return "", 0
		}
	}
	return slug + " is not an organisation connected on this machine", http.StatusNotFound
}

// accountInput asks which account acts, as the CLI asks on a terminal
// when several are logged in; none when one is.
func accountInput(report orchestration.StatusReport) []formInput {
	var logged []string
	for _, account := range report.Accounts {
		if account.LoggedIn {
			logged = append(logged, account.Login)
		}
	}
	if len(logged) < 2 {
		return nil
	}
	return []formInput{{Name: "account", Label: "Account", Value: logged[0], Options: logged, Note: "the account rein acts with for this organisation; it remembers the one you choose"}}
}

// actingLogin is the account the form chose, or the only one logged in.
func actingLogin(request *http.Request, report orchestration.StatusReport) string {
	chosen := request.FormValue("account")
	if chosen != "" {
		return chosen
	}
	for _, account := range report.Accounts {
		if account.LoggedIn {
			return account.Login
		}
	}
	return ""
}

// orgCreatePreview asks what rein org create asks on a terminal: the
// account, the name, the owner, the repository, its visibility and the
// description, each left empty taking the CLI's default.
func orgCreatePreview(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		view := previewView{frame: frameOf(request, report, version, "Create an organisation", "organizations", actions), Action: "/actions/org-create", Confirm: "Create and connect", Back: "/organizations", Busy: actions.runningName()}
		if len(report.Logins) == 0 {
			view.Problem = "not logged in; Add account on Accounts, which opens GitHub's device flow"
			render(writer, page, view, http.StatusForbidden)
			return
		}
		login := actingLogin(request, report)
		// the owners GitHub knows for the account, offered as suggestions; any other name may be typed
		var owners []string
		accessToken, err := orchestrator.Credentials.AccessToken(login)
		if err == nil {
			owners, _ = orchestrator.Hosting.Owners(accessToken)
		}
		view.Summary = []string{wording.CreateOrganizationIntro("github"), wording.CreateOrganizationExplanation}
		view.Inputs = append(accountInput(report),
			formInput{Name: "name", Label: "Organisation name", Note: "the name people see; the address slug is derived from it, lowercase with hyphens"},
			formInput{Name: "owner", Label: "GitHub owner", Value: login, Suggestions: owners, Note: "the account or GitHub organisation the repository is created under"},
			formInput{Name: "repository", Label: "Repository name", Note: "empty: <slug>-agent-settings"},
			formInput{Name: "visibility", Label: "Visibility", Value: "private", Options: []string{"private", "public"}, Note: "private: only people given access; public: everyone"},
			formInput{Name: "description", Label: "Description", Note: "one line, shown on GitHub and in the organisation record; empty: Agent settings of <name>"},
		)
		render(writer, page, view, http.StatusOK)
	})
}

// orgCreateAction creates the organisation, as rein org create does, under
// the machine lock as any change.
func orgCreateAction(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		problem, status := "", 0
		if len(report.Logins) == 0 {
			problem, status = "not logged in; Add account on Accounts, which opens GitHub's device flow", http.StatusForbidden
		}
		createRequest, err := orchestration.CreateOrganizationRequest{Host: "github", Login: actingLogin(request, report), Name: strings.TrimSpace(request.FormValue("name")), Owner: strings.TrimSpace(request.FormValue("owner")), RepositoryName: strings.TrimSpace(request.FormValue("repository")), Private: request.FormValue("visibility") != "public", Description: strings.TrimSpace(request.FormValue("description"))}.WithDefaults()
		if err != nil && problem == "" {
			problem, status = strings.TrimSuffix(err.Error(), "."), http.StatusBadRequest
		}
		name := "Create " + createRequest.Name
		begin(writer, request, actions, problem, status, name, func(current *run) (done outcome, err error) {
			acting := orchestrator
			acting.Progress = current.record
			release, err := lockFor(current, acting, "rein org create --name "+createRequest.Name, "")
			if err != nil {
				return joinedOutcome(err)
			}
			defer func() { release(err) }()
			result, err := acting.CreateOrganization(createRequest)
			if err != nil {
				return outcome{}, err
			}
			lines := wording.OrganizationCreated(result, createRequest.Host)
			return outcome{Headline: lines[0].Text, Lines: linesOf(lines[1:]), Next: "rein init in a project's folder brings the project under it"}, nil
		}, func() previewView {
			return previewView{frame: frameOf(request, report, version, name, "organizations", actions)}
		}, page)
	})
}

// orgConnectPreview asks what rein org connect takes: the remote, and the
// account when several are logged in.
func orgConnectPreview(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		view := previewView{frame: frameOf(request, report, version, "Connect an organisation", "organizations", actions), Action: "/actions/org-connect", Confirm: "Connect", Back: "/organizations", Busy: actions.runningName()}
		if len(report.Logins) == 0 {
			view.Problem = "not logged in; Add account on Accounts, which opens GitHub's device flow"
			render(writer, page, view, http.StatusForbidden)
			return
		}
		view.Summary = []string{wording.ConnectOrganization}
		view.Inputs = append([]formInput{{Name: "remote", Label: "Repository", Note: "its git address, such as https://github.com/acme/agent-settings.git"}}, accountInput(report)...)
		render(writer, page, view, http.StatusOK)
	})
}

// orgConnectAction connects the organisation, as rein org connect does,
// under the machine lock as any change.
func orgConnectAction(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		remote := strings.TrimSpace(request.FormValue("remote"))
		login := actingLogin(request, report)
		problem, status := "", 0
		switch {
		case len(report.Logins) == 0:
			problem, status = "not logged in; Add account on Accounts, which opens GitHub's device flow", http.StatusForbidden
		case remote == "":
			problem, status = "name the repository to connect", http.StatusBadRequest
		}
		// named by the repository alone, since its address would run past the page's bar
		begin(writer, request, actions, problem, status, "Connect "+strings.TrimSuffix(path.Base(remote), ".git"), func(current *run) (done outcome, err error) {
			acting := orchestrator
			acting.Progress = current.record
			release, err := lockFor(current, acting, "rein org connect "+remote, "")
			if err != nil {
				return joinedOutcome(err)
			}
			defer func() { release(err) }()
			result, err := acting.ConnectOrganization(remote, login)
			if err != nil {
				return outcome{}, err
			}
			lines := wording.Connected(result)
			done = outcome{Headline: lines[0], Next: "rein init in a project's folder brings the project under it"}
			for _, line := range lines[1:] {
				done.Lines = append(done.Lines, outcomeLine{Text: line})
			}
			return done, nil
		}, func() previewView {
			return previewView{frame: frameOf(request, report, version, "Connect "+remote, "organizations", actions)}
		}, page)
	})
}

// disconnectVerb names a disconnect, or a destroy, which is a disconnect
// followed by the steps to delete the repository by hand (P4.10).
func disconnectVerb(destroy bool) string {
	if destroy {
		return "Destroy"
	}
	return "Disconnect"
}

// orgDisconnectPreview says what disconnecting an organisation does, from
// the plan rein org destroy shows before it asks.
func orgDisconnectPreview(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template, destroy bool) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		slug := request.FormValue("slug")
		verb := disconnectVerb(destroy)
		view := previewView{frame: frameOf(request, report, version, verb+" "+slug, "organizations", actions), Action: "/actions/org-" + strings.ToLower(verb), Confirm: verb + " " + slug, Back: "/organizations/" + url.PathEscape(slug), Busy: actions.runningName()}
		problem, status := connectedProblem(report, slug)
		if problem != "" {
			view.Problem = problem
			render(writer, page, view, status)
			return
		}
		plan, err := orchestrator.PlanDisconnect(slug)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		view.Hidden = []formField{{Name: "slug", Value: slug}}
		lines := wording.Disconnect(plan)
		view.Summary = []string{lines[0], "The repository stays where it is; rein never deletes one, and connecting it again brings the organisation back."}
		if destroy {
			view.Summary[1] = wording.RepositoryStays(plan.Organization)
		}
		if len(plan.ProjectClones) > 0 {
			view.ItemsHeading = strings.TrimSuffix(lines[1], ":")
			for _, clonePath := range plan.ProjectClones {
				view.Items = append(view.Items, shortPath(clonePath))
			}
		}
		render(writer, page, view, http.StatusOK)
	})
}

// orgDisconnectAction disconnects the organisation, as rein org disconnect
// does, under the machine lock as any change; a destroy then shows the
// steps to delete its repository by hand, as rein org destroy prints them,
// with its settings on the host a link.
func orgDisconnectAction(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template, destroy bool) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		slug := request.FormValue("slug")
		verb := disconnectVerb(destroy)
		problem, status := connectedProblem(report, slug)
		begin(writer, request, actions, problem, status, verb+" "+slug, func(current *run) (done outcome, err error) {
			acting := orchestrator
			acting.Progress = current.record
			release, err := lockFor(current, acting, "rein org "+strings.ToLower(verb)+" "+slug, "")
			if err != nil {
				return joinedOutcome(err)
			}
			defer func() { release(err) }()
			// the organisation as it was, which the destroy's steps name
			var plan orchestration.DisconnectPlan
			if destroy {
				plan, err = acting.PlanDisconnect(slug)
				if err != nil {
					return outcome{}, err
				}
			}
			result, err := acting.DisconnectOrganization(slug)
			if err != nil {
				return outcome{}, err
			}
			lines := wording.Disconnected(slug, result)
			done = outcome{Headline: lines[0], Lines: []outcomeLine{{Text: lines[1]}}, Return: "/organizations", ReturnLabel: "Back to Organisations"}
			if !destroy {
				return done, nil
			}
			organization := plan.Organization
			settingsURL := acting.Hosting.RepositorySettingsURL(organization.Owner, organization.Repository)
			for _, step := range wording.DeletionSteps(organization, settingsURL) {
				done.Lines = append(done.Lines, outcomeLine{Text: step})
			}
			if organization.Owner != "" && organization.Repository != "" {
				done.Link, done.LinkLabel = settingsURL, "Open its settings on "+wording.HostName(organization.Host)
			}
			return done, nil
		}, func() previewView {
			return previewView{frame: frameOf(request, report, version, verb+" "+slug, "organizations", actions)}
		}, page)
	})
}
