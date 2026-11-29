package web

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/Danidani23/agents-rein/internal/app/0_gateway/wording"
	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
	"github.com/Danidani23/agents-rein/internal/app/2_services/address"
	"github.com/Danidani23/agents-rein/internal/app/2_services/scaffold"
)

// The changes on an organisation's page (P4.10): its teams, its projects
// and its label registry, each written to the org repository's main as
// rein team, project and label do. Each asks in a form what the CLI asks
// on a terminal, the form its confirmation, and runs under the machine
// lock through the pattern of P4.3.

// organizationLink is an organisation's own page.
func organizationLink(slug string) string {
	return "/organizations/" + url.PathEscape(slug)
}

// describedOrganization is the organisation a change on its page names, as
// its clone has it; problem says why no change can be asked of it, status
// what the refusal answers with.
func describedOrganization(orchestrator orchestration.Orchestrator, report orchestration.StatusReport, slug string) (description orchestration.OrganizationDescription, problem string, status int) {
	problem, status = connectedProblem(report, slug)
	if problem != "" {
		return description, problem, status
	}
	description, err := orchestrator.DescribeOrganization(slug)
	if err != nil {
		return description, err.Error(), http.StatusInternalServerError
	}
	return description, "", 0
}

// changeForm fills a change's form from the organisation as its clone has
// it: its title, its button and its questions, or the reason it is
// refused.
type changeForm func(view *previewView, description orchestration.OrganizationDescription, request *http.Request) (problem string, status int)

// organizationChangePreview shows a change's form for the organisation the
// request names, Back leading to its page.
func organizationChangePreview(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template, action string, fill changeForm) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		slug := request.FormValue("org")
		view := previewView{frame: frameOf(request, report, version, slug, "organizations", actions), Action: action, Back: organizationLink(slug), Busy: actions.runningName()}
		description, problem, status := describedOrganization(orchestrator, report, slug)
		if problem == "" {
			view.Hidden = []formField{{Name: "org", Value: slug}}
			problem, status = fill(&view, description, request)
		}
		if problem != "" {
			view.Problem = problem
			render(writer, page, view, status)
			return
		}
		render(writer, page, view, http.StatusOK)
	})
}

// organizationChange is a change read from its form: the run's name, the
// command it is on a terminal, which the machine lock shows and joins (R3),
// and the change itself, run with the run's progress.
type organizationChange struct {
	name    string
	command string
	change  func(acting orchestration.Orchestrator) ([]string, error)
}

// changeReader reads a change's form against the organisation, or says why
// it is refused.
type changeReader func(description orchestration.OrganizationDescription, request *http.Request) (change organizationChange, problem string, status int)

// organizationChangeAction runs the change the form asked for, under the
// machine lock as any change, its outcome leading back to the
// organisation's page.
func organizationChangeAction(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template, read changeReader) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		slug := request.FormValue("org")
		description, problem, status := describedOrganization(orchestrator, report, slug)
		change := organizationChange{name: slug}
		if problem == "" {
			change, problem, status = read(description, request)
		}
		begin(writer, request, actions, problem, status, change.name, func(current *run) (done outcome, err error) {
			acting := orchestrator
			acting.Progress = current.record
			release, err := lockFor(current, acting, change.command, "")
			if err != nil {
				return joinedOutcome(err)
			}
			defer func() { release(err) }()
			lines, err := change.change(acting)
			if err != nil {
				return outcome{}, err
			}
			done = outcome{Headline: lines[0], Return: organizationLink(slug), ReturnLabel: "Back to " + description.Name}
			for _, line := range lines[1:] {
				done.Lines = append(done.Lines, outcomeLine{Text: line})
			}
			return done, nil
		}, func() previewView {
			return previewView{frame: frameOf(request, report, version, change.name, "organizations", actions)}
		}, page)
	})
}

// teamCreateForm asks what rein team create asks: the name and the
// description.
func teamCreateForm(view *previewView, description orchestration.OrganizationDescription, request *http.Request) (string, int) {
	view.Title, view.Confirm = "Create a team in "+description.Name, "Create team"
	view.Summary = []string{wording.TeamCreateIntro, wording.RecordWritten}
	view.Inputs = []formInput{
		{Name: "name", Label: "Team name", Note: "the name people see; its slug is derived from it, lowercase with hyphens, and never changes"},
		{Name: "description", Label: "Description", Note: "one line about what the team does; empty for none"},
	}
	return "", 0
}

func readTeamCreate(description orchestration.OrganizationDescription, request *http.Request) (organizationChange, string, int) {
	name := strings.TrimSpace(request.FormValue("name"))
	if scaffold.SlugOf(name) == "" {
		return organizationChange{name: "Create a team"}, "the name must contain at least one letter or digit", http.StatusBadRequest
	}
	createRequest := orchestration.CreateTeamRequest{Organization: description.Slug, Name: name, Description: strings.TrimSpace(request.FormValue("description"))}
	return organizationChange{name: "Create team " + name, command: "rein team create --org " + description.Slug + " --name " + name, change: func(acting orchestration.Orchestrator) ([]string, error) {
		result, err := acting.CreateTeam(createRequest)
		if err != nil {
			return nil, err
		}
		return wording.TeamCreated(result), nil
	}}, "", 0
}

// teamOf is the team the request names, or why there is none.
func teamOf(description orchestration.OrganizationDescription, request *http.Request) (team orchestration.TeamSummary, problem string) {
	slug := request.FormValue("team")
	for _, team := range description.Teams {
		if team.Slug == slug {
			return team, ""
		}
	}
	return team, fmt.Sprintf("team %q does not exist in %s", slug, description.Slug)
}

// teamEditForm asks what rein team edit asks: the description, the
// current one to start from.
func teamEditForm(view *previewView, description orchestration.OrganizationDescription, request *http.Request) (string, int) {
	team, problem := teamOf(description, request)
	if problem != "" {
		return problem, http.StatusNotFound
	}
	view.Title, view.Confirm = "Edit team "+team.Name, "Save"
	view.Summary = []string{wording.RecordRewritten}
	view.Hidden = append(view.Hidden, formField{Name: "team", Value: team.Slug})
	view.Inputs = []formInput{{Name: "description", Label: "Description", Value: team.Description, Note: "one line about what the team does; its slug and its name never change"}}
	return "", 0
}

func readTeamEdit(description orchestration.OrganizationDescription, request *http.Request) (organizationChange, string, int) {
	team, problem := teamOf(description, request)
	if problem != "" {
		return organizationChange{name: "Edit a team"}, problem, http.StatusNotFound
	}
	change := organizationChange{name: "Edit team " + team.Slug, command: "rein team edit " + team.Slug + " --org " + description.Slug}
	edited := strings.TrimSpace(request.FormValue("description"))
	if edited == team.Description {
		return change, "nothing changed on team " + team.Slug, http.StatusBadRequest
	}
	editRequest := orchestration.EditTeamRequest{Organization: description.Slug, Slug: team.Slug, Description: edited}
	change.change = func(acting orchestration.Orchestrator) ([]string, error) {
		result, err := acting.EditTeam(editRequest)
		if err != nil {
			return nil, err
		}
		return wording.TeamEdited(result), nil
	}
	return change, "", 0
}

// projectInputs asks what rein project create asks after the name: the
// description, the teams, a group for each label category, one value or
// several as the category takes, and the path, starting from project.
func projectInputs(description orchestration.OrganizationDescription, project orchestration.ProjectSummary) []formInput {
	inputs := []formInput{{Name: "description", Label: "Description", Value: project.Description, Note: "one line about what the project is; empty for none"}}
	teams := formInput{Name: "team", Label: "Teams", Several: true, Note: "the teams it belongs to, at least one; their declarations apply to it"}
	for _, team := range description.Teams {
		teams.Boxes = append(teams.Boxes, formChoice{Value: team.Slug, Label: team.Name, Note: team.Slug, Checked: slices.Contains(project.Teams, team.Slug)})
	}
	inputs = append(inputs, teams)
	for _, category := range description.LabelCategories {
		group := formInput{Name: "label." + category.Category, Label: "Label " + category.Category, Several: category.Multiple}
		carried := false
		for _, value := range category.Values {
			checked := slices.Contains(project.Labels, category.Category+":"+value.Value)
			carried = carried || checked
			group.Boxes = append(group.Boxes, formChoice{Value: value.Value, Label: value.Value, Note: value.Description, Checked: checked})
		}
		switch {
		case category.Required && category.Multiple:
			group.Note = "required: at least one"
		case category.Required:
			group.Note = "required: one"
		case category.Multiple:
			group.Note = "any that apply, or none"
		default:
			group.Note = "one, or none"
			group.Boxes = append([]formChoice{{Value: "", Label: "none", Checked: !carried}}, group.Boxes...)
		}
		inputs = append(inputs, group)
	}
	path := project.Path
	if path == "" {
		path = "."
	}
	return append(inputs, formInput{Name: "path", Label: "Path", Value: path, Note: "its folder inside its repository: the root, ., unless it is a monorepo"})
}

// projectAnswers reads the project form against the organisation: the
// teams, at least one, and the labels, a value of every required category
// among them; problem says what is missing.
func projectAnswers(description orchestration.OrganizationDescription, request *http.Request) (teams []string, labels []string, path string, problem string) {
	err := request.ParseForm()
	if err != nil {
		return nil, nil, "", err.Error()
	}
	teams = request.Form["team"]
	if len(teams) == 0 {
		return nil, nil, "", "pick at least one team; a project belongs to at least one"
	}
	var missing []string
	for _, category := range description.LabelCategories {
		picked := false
		for _, value := range request.Form["label."+category.Category] {
			if value != "" {
				labels = append(labels, category.Category+":"+value)
				picked = true
			}
		}
		if category.Required && !picked {
			missing = append(missing, category.Category)
		}
	}
	if len(missing) > 0 {
		return nil, nil, "", "pick a value of the required label categories " + strings.Join(missing, ", ")
	}
	path = strings.TrimSpace(request.FormValue("path"))
	if path == "" {
		path = "."
	}
	return teams, labels, path, ""
}

// projectCreateForm asks what rein project create asks: the name, then the
// rest; an organisation without a team has no project yet to make.
func projectCreateForm(view *previewView, description orchestration.OrganizationDescription, request *http.Request) (string, int) {
	if len(description.Teams) == 0 {
		return description.Slug + " has no teams yet; create a team first, since a project belongs to at least one", http.StatusConflict
	}
	view.Title, view.Confirm = "Create a project in "+description.Name, "Create project"
	view.Summary = []string{wording.ProjectCreateIntro, wording.ProjectWritten}
	view.Inputs = append([]formInput{{Name: "name", Label: "Project name", Note: "the name people see; its slug is derived from it, lowercase with hyphens, and never changes"}}, projectInputs(description, orchestration.ProjectSummary{})...)
	return "", 0
}

func readProjectCreate(description orchestration.OrganizationDescription, request *http.Request) (organizationChange, string, int) {
	name := strings.TrimSpace(request.FormValue("name"))
	if scaffold.SlugOf(name) == "" {
		return organizationChange{name: "Create a project"}, "the name must contain at least one letter or digit", http.StatusBadRequest
	}
	change := organizationChange{name: "Create project " + name, command: "rein project create --org " + description.Slug + " --name " + name}
	teams, labels, path, problem := projectAnswers(description, request)
	if problem != "" {
		return change, problem, http.StatusBadRequest
	}
	createRequest := orchestration.CreateProjectRequest{Organization: description.Slug, Name: name, Description: strings.TrimSpace(request.FormValue("description")), Teams: teams, Labels: labels, Path: path}
	change.change = func(acting orchestration.Orchestrator) ([]string, error) {
		result, err := acting.CreateProject(createRequest)
		if err != nil {
			return nil, err
		}
		return wording.ProjectCreated(result), nil
	}
	return change, "", 0
}

// projectOfOrganization is the project the request names, or why there is
// none.
func projectOfOrganization(description orchestration.OrganizationDescription, request *http.Request) (project orchestration.ProjectSummary, problem string) {
	slug := request.FormValue("project")
	for _, project := range description.Projects {
		if project.Slug == slug {
			return project, ""
		}
	}
	return project, fmt.Sprintf("project %q does not exist in %s", slug, description.Slug)
}

// projectEditForm asks what rein project edit asks on a terminal, the
// project's values to start from.
func projectEditForm(view *previewView, description orchestration.OrganizationDescription, request *http.Request) (string, int) {
	project, problem := projectOfOrganization(description, request)
	if problem != "" {
		return problem, http.StatusNotFound
	}
	view.Title, view.Confirm = "Edit project "+project.Name, "Save"
	view.Summary = []string{wording.ProjectRewritten, "Its slug, its name and the fingerprint that binds its clones never change here."}
	view.Hidden = append(view.Hidden, formField{Name: "project", Value: project.Slug})
	view.Inputs = projectInputs(description, project)
	return "", 0
}

func readProjectEdit(description orchestration.OrganizationDescription, request *http.Request) (organizationChange, string, int) {
	project, problem := projectOfOrganization(description, request)
	if problem != "" {
		return organizationChange{name: "Edit a project"}, problem, http.StatusNotFound
	}
	change := organizationChange{name: "Edit project " + project.Slug, command: "rein project edit " + project.Slug + " --org " + description.Slug}
	teams, labels, path, problem := projectAnswers(description, request)
	if problem != "" {
		return change, problem, http.StatusBadRequest
	}
	edited := strings.TrimSpace(request.FormValue("description"))
	currentPath := project.Path
	if currentPath == "" {
		currentPath = "."
	}
	if edited == project.Description && sameMembers(teams, project.Teams) && sameMembers(labels, project.Labels) && path == currentPath {
		return change, "nothing changed on project " + project.Slug, http.StatusBadRequest
	}
	editRequest := orchestration.EditProjectRequest{Organization: description.Slug, Slug: project.Slug, Description: edited, Teams: teams, Labels: labels, Path: path}
	change.change = func(acting orchestration.Orchestrator) ([]string, error) {
		result, err := acting.EditProject(editRequest)
		if err != nil {
			return nil, err
		}
		return wording.ProjectEdited(result), nil
	}
	return change, "", 0
}

// sameMembers says whether two lists hold the same entries in any order.
func sameMembers(left []string, right []string) bool {
	sortedLeft, sortedRight := slices.Clone(left), slices.Clone(right)
	slices.Sort(sortedLeft)
	slices.Sort(sortedRight)
	return slices.Equal(sortedLeft, sortedRight)
}

// categoryOf is the label category the request names, or why there is
// none.
func categoryOf(description orchestration.OrganizationDescription, request *http.Request) (category orchestration.LabelCategorySummary, problem string) {
	name := request.FormValue("category")
	for _, category := range description.LabelCategories {
		if category.Category == name {
			return category, ""
		}
	}
	return category, fmt.Sprintf("category %q is not in the registry of %s", name, description.Slug)
}

// slugProblem is why an answer is no slug, "" when it is one.
func slugProblem(what string, answer string) string {
	if address.IsSlug(answer) {
		return ""
	}
	return what + " is lowercase letters, digits and single hyphens only, with no hyphen at either end"
}

// labelAddForm asks what rein label add asks: for a category the request
// names, the new value and its description; for none, a new category with
// its first value, and whether every project carries one and may carry
// several.
func labelAddForm(view *previewView, description orchestration.OrganizationDescription, request *http.Request) (string, int) {
	valueInputs := []formInput{
		{Name: "value", Label: "Value", Note: "lowercase letters, digits and single hyphens, such as worker"},
		{Name: "description", Label: "Description", Note: "what the value means, one line; empty for none"},
	}
	if request.FormValue("category") == "" {
		view.Title, view.Confirm = "Add a label category to "+description.Name, "Add category"
		view.Summary = []string{wording.LabelCategoryExplanation, wording.RegistryWritten}
		view.Inputs = append([]formInput{{Name: "category", Label: "Category", Note: "lowercase letters, digits and single hyphens, such as stack or compliance"}}, valueInputs...)
		view.Inputs[1].Label = "First value"
		view.Options = []formOption{
			{Name: "required", Label: "Every project must carry one of its values"},
			{Name: "multiple", Label: "A project may carry several of its values"},
		}
		return "", 0
	}
	category, problem := categoryOf(description, request)
	if problem != "" {
		return problem, http.StatusNotFound
	}
	view.Title, view.Confirm = "Add a value to "+category.Category, "Add value"
	view.Summary = []string{wording.RegistryWritten}
	view.Hidden = append(view.Hidden, formField{Name: "category", Value: category.Category})
	view.ItemsHeading = "Its values now"
	for _, value := range category.Values {
		view.Items = append(view.Items, value.Value)
	}
	view.Inputs = valueInputs
	return "", 0
}

func readLabelAdd(description orchestration.OrganizationDescription, request *http.Request) (organizationChange, string, int) {
	category, value := strings.TrimSpace(request.FormValue("category")), strings.TrimSpace(request.FormValue("value"))
	change := organizationChange{name: "Add " + category + ":" + value, command: "rein label add " + category + ":" + value + " --org " + description.Slug}
	problem := slugProblem("the category", category)
	if problem == "" {
		problem = slugProblem("the value", value)
	}
	if problem != "" {
		return change, problem, http.StatusBadRequest
	}
	required, multiple := request.FormValue("required") == "on", request.FormValue("multiple") == "on"
	registryRequest := orchestration.LabelRegistryRequest{Organization: description.Slug, Operation: orchestration.LabelAdd, Category: category, Value: value, Description: strings.TrimSpace(request.FormValue("description")), Required: &required, Multiple: &multiple}
	change.change = labelRegistryChange(registryRequest)
	return change, "", 0
}

// labelRegistryChange runs a change of the registry.
func labelRegistryChange(registryRequest orchestration.LabelRegistryRequest) func(acting orchestration.Orchestrator) ([]string, error) {
	return func(acting orchestration.Orchestrator) ([]string, error) {
		result, err := acting.EditLabelRegistry(registryRequest)
		if err != nil {
			return nil, err
		}
		return wording.LabelRegistryEdited(registryRequest.Operation, result), nil
	}
}

// labelRemoveForm offers each value of the category to remove; one a
// project carries, or the last of its category, is shown and refused, as
// rein label remove refuses it.
func labelRemoveForm(view *previewView, description orchestration.OrganizationDescription, request *http.Request) (string, int) {
	category, problem := categoryOf(description, request)
	if problem != "" {
		return problem, http.StatusNotFound
	}
	view.Title, view.Confirm = "Remove a value of "+category.Category, "Remove"
	view.Summary = []string{wording.RegistryWritten}
	view.Hidden = append(view.Hidden, formField{Name: "category", Value: category.Category})
	for _, value := range category.Values {
		choice := formChoice{Name: "value", Value: value.Value, Label: value.Value, Note: value.Description}
		var carriers []string
		for _, project := range description.Projects {
			if slices.Contains(project.Labels, category.Category+":"+value.Value) {
				carriers = append(carriers, project.Slug)
			}
		}
		switch {
		case len(category.Values) == 1:
			choice.Disabled, choice.Note = true, "the last value of its category, which keeps at least one"
		case len(carriers) > 0:
			choice.Disabled, choice.Note = true, "carried by "+strings.Join(carriers, ", ")+"; edit them first"
		}
		view.Choices = append(view.Choices, choice)
	}
	return "", 0
}

func readLabelRemove(description orchestration.OrganizationDescription, request *http.Request) (organizationChange, string, int) {
	category, problem := categoryOf(description, request)
	if problem != "" {
		return organizationChange{name: "Remove a label"}, problem, http.StatusNotFound
	}
	value := request.FormValue("value")
	change := organizationChange{name: "Remove " + category.Category + ":" + value, command: "rein label remove " + category.Category + ":" + value + " --org " + description.Slug}
	if value == "" {
		return change, "pick the value to remove", http.StatusBadRequest
	}
	change.change = labelRegistryChange(orchestration.LabelRegistryRequest{Organization: description.Slug, Operation: orchestration.LabelRemove, Category: category.Category, Value: value})
	return change, "", 0
}

// labelSetForm asks what rein label set takes: whether the category is
// required and whether a project may carry several of its values, as it
// is now to start from.
func labelSetForm(view *previewView, description orchestration.OrganizationDescription, request *http.Request) (string, int) {
	category, problem := categoryOf(description, request)
	if problem != "" {
		return problem, http.StatusNotFound
	}
	view.Title, view.Confirm = "Change the category "+category.Category, "Save"
	view.Summary = []string{"A required category holds for every project created or edited from now on. One value per project is refused while a project carries several; edit it first.", wording.RegistryWritten}
	view.Hidden = append(view.Hidden, formField{Name: "category", Value: category.Category})
	view.Inputs = []formInput{
		{Name: "required", Label: "Required", Boxes: []formChoice{
			{Value: "required", Label: "required", Note: "every project must carry one of its values", Checked: category.Required},
			{Value: "optional", Label: "optional", Note: "a project may carry none", Checked: !category.Required},
		}},
		{Name: "multiple", Label: "Values per project", Boxes: []formChoice{
			{Value: "several", Label: "several", Note: "a project may carry several of its values", Checked: category.Multiple},
			{Value: "one", Label: "one", Note: "a project carries one value at most", Checked: !category.Multiple},
		}},
	}
	return "", 0
}

func readLabelSet(description orchestration.OrganizationDescription, request *http.Request) (organizationChange, string, int) {
	category, problem := categoryOf(description, request)
	if problem != "" {
		return organizationChange{name: "Change a label category"}, problem, http.StatusNotFound
	}
	required, multiple := request.FormValue("required") == "required", request.FormValue("multiple") == "several"
	flags := map[bool]string{true: " --required", false: " --optional"}[required] + map[bool]string{true: " --multiple", false: " --single"}[multiple]
	change := organizationChange{name: "Change " + category.Category, command: "rein label set " + category.Category + flags + " --org " + description.Slug}
	if required == category.Required && multiple == category.Multiple {
		return change, "nothing changed on the category " + category.Category, http.StatusBadRequest
	}
	change.change = labelRegistryChange(orchestration.LabelRegistryRequest{Organization: description.Slug, Operation: orchestration.LabelSet, Category: category.Category, Required: &required, Multiple: &multiple})
	return change, "", 0
}
