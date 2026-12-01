package orchestration

import (
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Danidani23/agents-rein/internal/app/2_services/address"
	"github.com/Danidani23/agents-rein/internal/app/2_services/distill"
	"github.com/Danidani23/agents-rein/internal/app/2_services/layouts"
	"github.com/Danidani23/agents-rein/internal/app/2_services/lint"
	"github.com/Danidani23/agents-rein/internal/app/2_services/proposal"

	"github.com/Danidani23/agents-rein/internal/app/2_services/declaration"
	"github.com/Danidani23/agents-rein/internal/app/2_services/machine"
	"github.com/Danidani23/agents-rein/internal/app/2_services/proposalfiles"
	"github.com/Danidani23/agents-rein/internal/app/2_services/refusal"
	"github.com/Danidani23/agents-rein/internal/app/2_services/resolve"
	"github.com/Danidani23/agents-rein/internal/ports"
)

// PlacementStatus is one placement and whether its target still exists.
type PlacementStatus struct {
	machine.Placement
	TargetExists bool
}

// CloneStatus is one initialised project clone with the drift of what sync
// wrote: how many files are as written, edited by hand, or gone.
type CloneStatus struct {
	machine.ProjectClone
	Inserts  int
	Modified int
	Missing  int
	// Snapshot is what became of the project's latest snapshot: not
	// distilled, pending in a proposal, or proposed; "" without a snapshot.
	Snapshot string
}

// StatusReport is everything status shows.
type StatusReport struct {
	// Logins are the logins of the accounts on this machine, Accounts the
	// accounts with whether each is logged in (D25, D61).
	Logins        []string
	Accounts      []AccountStatus
	Agents        []string
	Home          string
	Placements    []PlacementStatus
	Missing       int
	Organizations []machine.OrganizationRef
	Active        string
	ProjectClones []machine.ProjectClone
	Clones        []CloneStatus
	Imports       []machine.Import
	// Pending are the proposals waiting in the clones and the home.
	Pending []PendingProposal
	// Findings are what the check last found; Release is a release of rein
	// newer than Version, this one, that the last look at the releases
	// found, "" when none (D63).
	Findings []machine.Finding
	Release  string
	Version  string
}

// NotificationsRequest is what the list of what needs you is read for:
// Account narrows it to one account's and the machine's own; Waiting are
// the confirmations the app's window holds, which only the app knows.
type NotificationsRequest struct {
	Account string
	Waiting []ports.Confirmation
}

// Notifications is what needs you on this machine (D63), changing nothing.
func (orchestrator Orchestrator) Notifications(request NotificationsRequest) ([]Notification, error) {
	report, err := orchestrator.Status()
	if err != nil {
		return nil, err
	}
	return ForAccount(NotificationsOf(report, request.Waiting), request.Account), nil
}

// AccountStatus is one account of this machine: whether it is logged in,
// or why not, and the organisations that act with it.
type AccountStatus struct {
	machine.Account
	LoggedIn      bool
	Reason        string
	Organizations []string
}

// Status reads across the services and changes nothing. It runs without a
// login: a machine without one is reported, not refused.
func (orchestrator Orchestrator) Status() (StatusReport, error) {
	services := orchestrator.Services
	report := StatusReport{Home: services.Home, Agents: services.Placements.InstalledAgents(), Version: services.ReinVersion}
	logins, err := services.Credentials.Logins()
	if err != nil {
		return StatusReport{}, err
	}
	report.Logins = logins
	placed, imports, err := services.Placements.List()
	if err != nil {
		return StatusReport{}, err
	}
	for _, placement := range placed {
		exists := services.Placements.TargetExists(placement)
		if !exists {
			report.Missing++
		}
		report.Placements = append(report.Placements, PlacementStatus{Placement: placement, TargetExists: exists})
	}
	report.Imports = imports
	report.Organizations, report.Active, err = services.Organizations.List()
	if err != nil {
		return StatusReport{}, err
	}
	accounts, err := services.Credentials.Accounts()
	if err != nil {
		return StatusReport{}, err
	}
	for _, account := range accounts {
		status := AccountStatus{Account: account}
		status.LoggedIn, status.Reason, err = services.Credentials.Standing(account.Login)
		if err != nil {
			return StatusReport{}, err
		}
		for _, organization := range report.Organizations {
			if organization.Login == account.Login || (organization.Login == "" && len(accounts) == 1) {
				status.Organizations = append(status.Organizations, organization.Slug)
			}
		}
		report.Accounts = append(report.Accounts, status)
	}
	record, err := services.Findings.Load()
	if err != nil {
		return StatusReport{}, err
	}
	report.Findings = record.Findings
	checked, found := services.Updates.Cached()
	if found && checked.Newer {
		report.Release = checked.Latest
	}
	report.ProjectClones, err = services.Organizations.ProjectClones()
	if err != nil {
		return StatusReport{}, err
	}
	homePending, err := services.ProposalFiles.ListPending(services.ProposalFiles.HomePendingFolder())
	if err != nil {
		return StatusReport{}, err
	}
	for _, entry := range homePending {
		report.Pending = append(report.Pending, PendingProposal{Path: entry.Path, ID: entry.Proposal.ID, Level: entry.Proposal.DistilledFrom, Candidates: len(entry.Proposal.Candidates), DistilledAt: entry.Proposal.DistilledAt})
	}
	for _, clone := range report.ProjectClones {
		pending, err := services.ProposalFiles.ListPending(proposalfiles.PendingFolderOf(clone.ClonePath))
		if err != nil {
			return StatusReport{}, err
		}
		for _, entry := range pending {
			report.Pending = append(report.Pending, PendingProposal{Path: entry.Path, ID: entry.Proposal.ID, Level: entry.Proposal.DistilledFrom, Candidates: len(entry.Proposal.Candidates), DistilledAt: entry.Proposal.DistilledAt})
		}
		status, err := cloneStatusOf(services, clone, pending)
		if err != nil {
			return StatusReport{}, err
		}
		report.Clones = append(report.Clones, status)
	}
	return report, nil
}

// cloneStatusOf is the drift of what sync wrote into a clone and what became
// of its latest snapshot.
func cloneStatusOf(services Services, clone machine.ProjectClone, pending []proposalfiles.Pending) (CloneStatus, error) {
	status := CloneStatus{ProjectClone: clone, Snapshot: snapshotFate(services, clone, pending)}
	inserts, err := services.Ledger.InsertsOf(clone.Organization, clone.ClonePath)
	if err != nil {
		return CloneStatus{}, err
	}
	recorded := map[string]string{}
	for _, insert := range inserts {
		recorded[insert.Path] = insert.SHA256
	}
	verification := services.WorkingCopy.Verify(clone.ClonePath, recorded)
	status.Inserts = len(inserts)
	status.Modified = len(verification.Modified)
	status.Missing = len(verification.Missing)
	return status, nil
}

// SyncedFile is one file sync wrote into a clone: its path in the clone,
// the declaration it came from, when it was written, and what became of it
// since: one of SyncedAsWritten, SyncedEditedByHand, SyncedMissing.
type SyncedFile struct {
	Path      string
	Address   string
	WrittenAt time.Time
	State     string
}

// What became of a file sync wrote.
const (
	SyncedAsWritten    = "as written"
	SyncedEditedByHand = "edited by hand"
	SyncedMissing      = "missing"
)

// SyncedFiles lists what sync wrote into the initialised clone at
// clonePath, in path order, each checked against the hash it was written
// with. It changes nothing.
func (orchestrator Orchestrator) SyncedFiles(clonePath string) ([]SyncedFile, error) {
	services := orchestrator.Services
	clones, err := services.Organizations.ProjectClones()
	if err != nil {
		return nil, err
	}
	var clone machine.ProjectClone
	found := false
	for _, registered := range clones {
		if registered.ClonePath == clonePath {
			clone, found = registered, true
		}
	}
	if !found {
		return nil, refusal.New(clonePath + " is not a project clone rein initialised on this machine")
	}
	inserts, err := services.Ledger.InsertsOf(clone.Organization, clone.ClonePath)
	if err != nil {
		return nil, err
	}
	recorded := map[string]string{}
	for _, insert := range inserts {
		recorded[insert.Path] = insert.SHA256
	}
	verification := services.WorkingCopy.Verify(clone.ClonePath, recorded)
	states := map[string]string{}
	for _, relative := range verification.Modified {
		states[relative] = SyncedEditedByHand
	}
	for _, relative := range verification.Missing {
		states[relative] = SyncedMissing
	}
	var files []SyncedFile
	for _, insert := range inserts {
		state, changed := states[insert.Path]
		if !changed {
			state = SyncedAsWritten
		}
		files = append(files, SyncedFile{Path: insert.Path, Address: insert.Address, WrittenAt: insert.WrittenAt, State: state})
	}
	return files, nil
}

// SettingsOutside is what a project folder holds that agents read as
// settings and rein did not write (D77): the files in a known layout, and
// the Markdown no layout names that only looks like settings (D78), both
// in path order.
type SettingsOutside struct {
	Folder     string
	Found      []layouts.Setting
	LookAlikes []layouts.LookAlike
}

// SettingsOutsideRein looks through the project folder directory is in for
// the files of every known layout: the agents' rein writes for, as their
// adapters name them, then the table's rows. The layouts' own places are
// walked on disk, ignored files included, since rein's block in .gitignore
// hides .claude; the files read in every folder and the signs come from
// git's lists of what it tracks, does not track and ignores, never from a
// folder it ignores whole. In a clone rein initialised, what sync wrote is
// left out. It changes nothing.
func (orchestrator Orchestrator) SettingsOutsideRein(directory string) (SettingsOutside, error) {
	services := orchestrator.Services
	location, err := services.WorkingCopy.Locate(directory)
	if err != nil {
		return SettingsOutside{}, refusal.New(directory + " is not in a git repository with a commit")
	}
	folder := location.Folder
	written, err := writtenBySync(services, folder)
	if err != nil {
		return SettingsOutside{}, err
	}
	var rows []layouts.Row
	for _, agent := range services.Snapshots.Agents {
		rows = append(rows, layouts.ForAgent(agent.Name(), agent.Format(), agent.ProjectHarnessPaths(), agent.PersonalPaths()))
	}
	rows = append(rows, layouts.Known()...)
	candidates := map[string]bool{}
	for _, relative := range services.WorkingCopy.FilesUnder(folder, layouts.Roots(rows)) {
		candidates[relative] = true
	}
	tracked, err := services.WorkingCopy.TrackedFiles(folder)
	if err != nil {
		return SettingsOutside{}, err
	}
	untracked, err := services.WorkingCopy.UntrackedFiles(folder)
	if err != nil {
		return SettingsOutside{}, err
	}
	ignored, err := services.WorkingCopy.Ignored(folder)
	if err != nil {
		return SettingsOutside{}, err
	}
	for _, listed := range [][]string{tracked, untracked, ignored} {
		for _, relative := range listed {
			// a folder git ignores whole is never looked into
			if !strings.HasSuffix(relative, "/") {
				candidates[relative] = true
			}
		}
	}
	outside := SettingsOutside{Folder: folder}
	// a tracked file deleted from the folder is not there to take in
	for _, relative := range services.WorkingCopy.Present(folder, slices.Sorted(maps.Keys(candidates))) {
		if written[relative] {
			continue
		}
		setting, found := layouts.Match(rows, relative)
		if found {
			outside.Found = append(outside.Found, setting)
			continue
		}
		if !layouts.IsMarkdown(relative) {
			continue
		}
		lookAlike, found := layouts.SignOf(relative, services.WorkingCopy.ReadFile(folder, relative))
		if found {
			outside.LookAlikes = append(outside.LookAlikes, lookAlike)
		}
	}
	return outside, nil
}

// writtenBySync is the paths sync wrote into folder when it is a clone
// rein initialised, by its record of what it wrote; none otherwise.
func writtenBySync(services Services, folder string) (map[string]bool, error) {
	written := map[string]bool{}
	clones, err := services.Organizations.ProjectClones()
	if err != nil {
		return nil, err
	}
	for _, clone := range clones {
		if clone.ClonePath != folder {
			continue
		}
		inserts, err := services.Ledger.InsertsOf(clone.Organization, clone.ClonePath)
		if err != nil {
			return nil, err
		}
		for _, insert := range inserts {
			written[insert.Path] = true
		}
	}
	return written, nil
}

// skillListingCap is the most of a skill's description Claude Code lists
// ([docs](https://code.claude.com/docs/en/skills#skill-descriptions-are-cut-short)).
const skillListingCap = 1536

// ProjectHere is the initialised project a folder is in, which status shows
// first (D41): its record, the agents sync writes for, what it resolves by
// kind, and how much of that the agent loads.
type ProjectHere struct {
	CloneStatus
	Teams  []string
	Labels []string
	// Agents are the agents sync writes for, those whose harness rein
	// compiles.
	Agents []string
	// Settings counts the declarations the project resolves, by kind;
	// AlwaysOn and ByPath split the rules by whether they carry paths.
	Settings map[string]int
	AlwaysOn int
	ByPath   int
	// EverySession is the characters of the rules without paths, which
	// load into every session; SkillListing those of the skills' names and
	// descriptions, which the agent keeps listed on every turn.
	EverySession int
	SkillListing int
	// Problem says why the settings are not known, "" when they are.
	Problem string
	// Pending are the proposals waiting in the clone.
	Pending []PendingProposal
}

// ProjectHere finds the initialised project clone directory is in and
// describes it; found is false outside one, which is no error. It reads
// the org clone as it is and changes nothing.
func (orchestrator Orchestrator) ProjectHere(directory string) (here ProjectHere, found bool, err error) {
	services := orchestrator.Services
	location, err := services.WorkingCopy.Locate(directory)
	if err != nil {
		return ProjectHere{}, false, nil
	}
	clones, err := services.Organizations.ProjectClones()
	if err != nil {
		return ProjectHere{}, false, err
	}
	var clone machine.ProjectClone
	for _, registered := range clones {
		if registered.ClonePath == location.Folder {
			clone, found = registered, true
		}
	}
	if !found {
		return ProjectHere{}, false, nil
	}
	pending, err := services.ProposalFiles.ListPending(proposalfiles.PendingFolderOf(clone.ClonePath))
	if err != nil {
		return ProjectHere{}, false, err
	}
	here.CloneStatus, err = cloneStatusOf(services, clone, pending)
	if err != nil {
		return ProjectHere{}, false, err
	}
	for _, entry := range pending {
		here.Pending = append(here.Pending, PendingProposal{Path: entry.Path, ID: entry.Proposal.ID, Level: entry.Proposal.DistilledFrom, Candidates: len(entry.Proposal.Candidates), DistilledAt: entry.Proposal.DistilledAt})
	}
	// sync writes for the agents whose harness rein compiles, Claude Code's today
	for _, agent := range services.Snapshots.Agents {
		if agent.Format() == "claude-code" {
			here.Agents = append(here.Agents, agent.Name())
		}
	}
	here.Settings = map[string]int{}
	parsed, err := address.Parse(clone.Address)
	if err != nil {
		here.Problem = err.Error()
		return here, true, nil
	}
	resolution, err := orchestrator.ResolveProject(parsed.OrganizationSlug(), parsed.ID(), "")
	if err != nil {
		here.Problem = err.Error()
		return here, true, nil
	}
	here.Teams, here.Labels = resolution.Teams, resolution.Labels
	if len(resolution.Result.Problems) > 0 {
		here.Problem = fmt.Sprintf("%d problems, which rein resolve shows", len(resolution.Result.Problems))
	}
	for _, chosen := range resolution.Result.Chosen {
		here.Settings[chosen.Kind]++
		for relative, content := range chosen.Files {
			switch {
			case chosen.Kind == address.Rules && strings.HasSuffix(relative, ".md"):
				rule, _, _ := declaration.ParseRuleDeclaration(relative, []byte(content))
				if len(rule.Paths) > 0 {
					here.ByPath++
					continue
				}
				here.AlwaysOn++
				_, body, _, _ := declaration.SplitFrontmatter(content)
				here.EverySession += len(body)
			case chosen.Kind == address.Skills && path.Base(relative) == "SKILL.md":
				skill, _, _ := declaration.ParseSkill(relative, path.Dir(relative), []byte(content))
				here.SkillListing += len(skill.Name) + min(len(skill.Description), skillListingCap)
			}
		}
	}
	return here, true, nil
}

// ResetPlan is what a reset would put back and remove; the gateway shows
// it and asks.
type ResetPlan struct {
	Placements      []machine.Placement
	Imports         []machine.Import
	Organizations   []machine.OrganizationRef
	ProjectClones   []machine.ProjectClone
	ImportsFolder   string
	OrgClonesFolder string
	ProposalsFolder string
	// Store is rein's store, with the state, the ledger and the snapshots.
	Store string
}

// CheckLine is one line about the clone folder is in, from what the check
// last found, for Claude Code's status line (P5.6); "" when the folder is
// in no clone or nothing was found for it. It changes nothing.
func (orchestrator Orchestrator) CheckLine(folder string) (string, error) {
	clones, err := orchestrator.Organizations.ProjectClones()
	if err != nil {
		return "", err
	}
	clonePath := ""
	for _, clone := range clones {
		inside := folder == clone.ClonePath || strings.HasPrefix(folder, clone.ClonePath+string(filepath.Separator))
		if inside && len(clone.ClonePath) > len(clonePath) {
			clonePath = clone.ClonePath
		}
	}
	if clonePath == "" {
		return "", nil
	}
	record, err := orchestrator.Findings.Load()
	if err != nil {
		return "", err
	}
	var said []string
	differing := 0
	for _, finding := range record.Findings {
		if finding.Subject != clonePath {
			continue
		}
		switch finding.Kind {
		case machine.FindingSynced:
			said = append(said, finding.Detail+"; /clear loads it")
		case machine.FindingFailed:
			said = append(said, finding.Detail)
		case machine.FindingBehind:
			said = append(said, finding.Detail+"; rein sync writes it")
		case machine.FindingEdited, machine.FindingMissing:
			differing++
		}
	}
	if differing > 0 {
		said = append(said, fmt.Sprintf("%d of sync's files differ from what it wrote; rein status names them", differing))
	}
	if len(said) == 0 {
		return "", nil
	}
	return "rein: " + strings.Join(said, " · "), nil
}

// UpdatePlan is what rein update would do: the releases compared, how
// this rein was installed and so how it is updated, and whether rein can
// put the new one in place itself.
type UpdatePlan struct {
	Current    string
	Latest     string
	Newer      bool
	Executable string
	// InstalledBy is the install's kind; Command updates a managed one,
	// Advice says how to update one no command updates.
	InstalledBy string
	Command     string
	Advice      string
	// Self says rein replaces itself, Writable that its folder lets it.
	Self     bool
	Writable bool
}

// RemoveAccountPlan is what removing an account does: the account, and the
// organisations that act with it, which hold the removal back.
type RemoveAccountPlan struct {
	Account machine.Account
	Acting  []string
}

// PlanRemoveAccount says what removing an account does, changing nothing
// (D60). An organisation connected before accounts were remembered acts
// with the only account.
func (orchestrator Orchestrator) PlanRemoveAccount(login string) (RemoveAccountPlan, error) {
	services := orchestrator.Services
	account, err := services.Credentials.Account(login)
	if err != nil {
		return RemoveAccountPlan{}, err
	}
	logins, err := services.Credentials.Logins()
	if err != nil {
		return RemoveAccountPlan{}, err
	}
	organizations, _, err := services.Organizations.List()
	if err != nil {
		return RemoveAccountPlan{}, err
	}
	plan := RemoveAccountPlan{Account: account}
	for _, organization := range organizations {
		if organization.Login == login || (organization.Login == "" && len(logins) == 1) {
			plan.Acting = append(plan.Acting, organization.Slug)
		}
	}
	return plan, nil
}

// PlanUpdate asks for the latest release and says what an update would do;
// it changes nothing.
func (orchestrator Orchestrator) PlanUpdate() (UpdatePlan, error) {
	service := orchestrator.Updates
	checked, err := service.CheckNow()
	if err != nil {
		return UpdatePlan{}, refusal.New("the latest release could not be read: " + err.Error())
	}
	install := service.HowInstalled()
	return UpdatePlan{Current: checked.Current, Latest: checked.Latest, Newer: checked.Newer, Executable: service.Executable, InstalledBy: install.Kind, Command: install.Command, Advice: install.Advice, Self: install.Self, Writable: service.Writable()}, nil
}

// Update puts the latest release in place of this rein, verified against
// the release's checksum file, and returns the path it replaced.
func (orchestrator Orchestrator) Update() (replaced string, version string, err error) {
	latest, err := orchestrator.Updates.Releases.Latest()
	if err != nil {
		return "", "", refusal.New(err.Error())
	}
	replaced, err = orchestrator.Updates.SelfUpdate(latest)
	if err != nil {
		return "", "", refusal.New(err.Error())
	}
	return replaced, latest.Version, nil
}

// StoredDocument is one document of rein's store, by its name and size.
type StoredDocument struct {
	Name  string
	Bytes int
}

// StoreDocuments names what rein's store holds and where it is (D51).
func (orchestrator Orchestrator) StoreDocuments() (where string, documents []StoredDocument, err error) {
	names, err := orchestrator.Documents.List("")
	if err != nil {
		return "", nil, err
	}
	for _, name := range names {
		content, _, err := orchestrator.Documents.Read(name)
		if err != nil {
			return "", nil, err
		}
		documents = append(documents, StoredDocument{Name: name, Bytes: len(content)})
	}
	return orchestrator.Documents.Where(), documents, nil
}

// StoreDocument is one document of rein's store as it was written.
func (orchestrator Orchestrator) StoreDocument(name string) ([]byte, error) {
	content, found, err := orchestrator.Documents.Read(name)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, refusal.New(fmt.Sprintf("rein's store holds no %s; rein store lists what it holds", name))
	}
	return content, nil
}

// PlanReset reads the state and says what a reset would do.
func (orchestrator Orchestrator) PlanReset() (ResetPlan, error) {
	services := orchestrator.Services
	placed, imports, err := services.Placements.List()
	if err != nil {
		return ResetPlan{}, err
	}
	connected, _, err := services.Organizations.List()
	if err != nil {
		return ResetPlan{}, err
	}
	projects, err := services.Organizations.ProjectClones()
	if err != nil {
		return ResetPlan{}, err
	}
	return ResetPlan{
		Placements:      placed,
		Imports:         imports,
		Organizations:   connected,
		ProjectClones:   projects,
		ImportsFolder:   services.Placements.ImportsFolder(),
		OrgClonesFolder: services.Clones.OrgClonesFolder(),
		ProposalsFolder: services.ProposalFiles.Folder(),
		Store:           services.Documents.Where(),
	}, nil
}

// TeamSummary is a team as a question lists it.
type TeamSummary struct {
	Slug        string
	Name        string
	Description string
	// Projects are the slugs of the projects on the team.
	Projects []string
}

// LabelValueSummary is one registered value of a category.
type LabelValueSummary struct {
	Value       string
	Description string
}

// LabelCategorySummary is one category of the registry with its values.
type LabelCategorySummary struct {
	Category string
	Required bool
	Multiple bool
	Values   []LabelValueSummary
}

// ProjectSummary is a project record as the gateway shows and edits it.
type ProjectSummary struct {
	Slug        string
	Name        string
	Description string
	Teams       []string
	Labels      []string
	Path        string
}

// OrganizationDescription is an organisation as the gateway needs it to ask
// its questions: its teams and its label registry, sorted.
type OrganizationDescription struct {
	Slug         string
	Name         string
	OrgClonePath string
	// UserLevel is the acting user's own level in this organisation.
	UserLevel       string
	Teams           []TeamSummary
	Projects        []ProjectSummary
	LabelCategories []LabelCategorySummary
}

// DescribeOrganization reads the organisation's clone, the named one or the
// active one, and changes nothing.
func (orchestrator Orchestrator) DescribeOrganization(slug string) (OrganizationDescription, error) {
	services := orchestrator.Services
	organization, orgClonePath, err := resolveOrganization(services, slug)
	if err != nil {
		return OrganizationDescription{}, err
	}
	tree, err := services.Records.Tree(orgClonePath)
	if err != nil {
		return OrganizationDescription{}, err
	}
	description := OrganizationDescription{Slug: organization.Slug, Name: tree.Organization.Name, OrgClonePath: orgClonePath, UserLevel: userLevelOf(organization)}
	for _, teamSlug := range sortedKeys(tree.Teams) {
		summary := TeamSummary{Slug: teamSlug, Name: tree.Teams[teamSlug].Name, Description: tree.Teams[teamSlug].Description}
		for _, projectSlug := range sortedKeys(tree.Projects) {
			for _, memberOf := range tree.Projects[projectSlug].Teams {
				if memberOf == teamSlug {
					summary.Projects = append(summary.Projects, projectSlug)
				}
			}
		}
		description.Teams = append(description.Teams, summary)
	}
	for _, projectSlug := range sortedKeys(tree.Projects) {
		project := tree.Projects[projectSlug]
		description.Projects = append(description.Projects, ProjectSummary{Slug: projectSlug, Name: project.Name, Description: project.Description, Teams: project.Teams, Labels: project.Labels, Path: project.Path})
	}
	for _, category := range sortedKeys(tree.Labels) {
		summary := LabelCategorySummary{Category: category, Required: tree.Labels[category].Required, Multiple: tree.Labels[category].Multiple}
		registered := tree.Labels[category]
		for _, value := range registered.LabelValues() {
			summary.Values = append(summary.Values, LabelValueSummary{Value: value, Description: registered.Labels[value]})
		}
		description.LabelCategories = append(description.LabelCategories, summary)
	}
	return description, nil
}

func sortStrings(items []string) {
	sort.Strings(items)
}

// ProjectMatch is a project record as seen from a clone.
type ProjectMatch struct {
	Organization string
	Project      string
	Name         string
	Address      string
}

// ProjectLocation is what init learns about a folder before it changes
// anything: where the repository is, its fingerprint, the records across
// the connected organisations that carry that fingerprint and path, the
// records of the active organisation that are not bound yet, and whether
// this machine already initialised the folder.
type ProjectLocation struct {
	Root string
	// RepositoryName is the repository's name from its origin, or the
	// folder's; the default name of a project created on the spot.
	RepositoryName string
	Path           string
	Folder         string
	Fingerprint    []string
	Matches        []ProjectMatch
	Unbound        []ProjectMatch
	Initialized    string
}

// LocateProject reads the repository around directory and the connected
// organisations, and changes nothing. Outside a repository, or in one
// without commits, it is a refusal.
func (orchestrator Orchestrator) LocateProject(directory string) (ProjectLocation, error) {
	services := orchestrator.Services
	location, err := services.WorkingCopy.Locate(directory)
	if err != nil {
		return ProjectLocation{}, err
	}
	result := ProjectLocation{Root: location.Root, RepositoryName: services.WorkingCopy.RepositoryName(location.Root), Path: location.Path, Folder: location.Folder, Fingerprint: location.Fingerprint}
	registered, err := services.Organizations.ProjectClones()
	if err != nil {
		return ProjectLocation{}, err
	}
	for _, project := range registered {
		if project.ClonePath == location.Folder {
			result.Initialized = project.Address
		}
	}
	connected, active, err := services.Organizations.List()
	if err != nil {
		return ProjectLocation{}, err
	}
	for _, organization := range connected {
		_, orgClonePath, err := services.Organizations.Lookup(organization.Slug)
		if err != nil {
			return ProjectLocation{}, err
		}
		tree, err := services.Records.Tree(orgClonePath)
		if err != nil {
			return ProjectLocation{}, err
		}
		for _, slug := range sortedKeys(tree.Projects) {
			project := tree.Projects[slug]
			match := ProjectMatch{Organization: organization.Slug, Project: slug, Name: project.Name, Address: projectAddress(organization.Slug, slug)}
			switch {
			case sameFingerprint(project.Fingerprint, location.Fingerprint) && project.Path == location.Path:
				result.Matches = append(result.Matches, match)
			case len(project.Fingerprint) == 0 && organization.Slug == active:
				result.Unbound = append(result.Unbound, match)
			}
		}
	}
	return result, nil
}

func projectAddress(organizationSlug string, projectSlug string) string {
	return "organizations." + organizationSlug + ".projects." + projectSlug
}

func sameFingerprint(recorded []string, found []string) bool {
	if len(recorded) == 0 || len(recorded) != len(found) {
		return false
	}
	sortedRecorded := append([]string(nil), recorded...)
	sort.Strings(sortedRecorded)
	return strings.Join(sortedRecorded, ",") == strings.Join(found, ",")
}

// projectRecordOf finds one project record in a tree.
func projectRecordOf(tree declaration.Tree, slug string) (declaration.Project, bool) {
	project, found := tree.Projects[slug]
	return project, found
}

// Resolution is what a project resolves: the declarations that apply, in
// level order, what was skipped and what is wrong.
type Resolution struct {
	Organization string
	Project      string
	Address      string
	Labels       []string
	Teams        []string
	User         string
	Result       resolve.Result
}

// ResolveProject runs the resolution for a project of the named or active
// organisation, with the user level of userLogin, and changes nothing. An
// empty userLogin is the login that acts on the organisation.
func (orchestrator Orchestrator) ResolveProject(organizationSlug string, projectSlug string, userLogin string) (Resolution, error) {
	services := orchestrator.Services
	organization, orgClonePath, err := resolveOrganization(services, organizationSlug)
	if err != nil {
		return Resolution{}, err
	}
	tree, err := services.Records.Tree(orgClonePath)
	if err != nil {
		return Resolution{}, err
	}
	userSlug := userSlugOf(organization)
	if userLogin != "" {
		userSlug = strings.ToLower(userLogin)
	}
	context, found := resolve.ContextOf(tree, projectSlug, userSlug, services.Clock())
	if !found {
		return Resolution{}, refusal.New("project " + projectSlug + " does not exist in " + organization.Slug + "; projects are " + strings.Join(sortedKeys(tree.Projects), ", "))
	}
	declarations, err := resolve.LoadDeclarations(orgClonePath)
	if err != nil {
		return Resolution{}, err
	}
	return Resolution{Organization: organization.Slug, Project: projectSlug, Address: projectAddress(organization.Slug, projectSlug), Labels: context.Labels, Teams: context.Teams, User: userSlug, Result: resolve.Resolve(declarations, context)}, nil
}

// PlanProposal says what ProposeDeclarations would do with the request:
// each included candidate at its level, the identical ones left out, the
// excluded ones named. It pulls the org clone and changes nothing else.
func (orchestrator Orchestrator) PlanProposal(request ProposeRequest) (ProposalPlan, error) {
	prepared, err := prepareProposal(orchestrator.Services, request)
	if err != nil {
		return ProposalPlan{}, err
	}
	return prepared.ProposalPlan, nil
}

// PendingProposal is a proposal waiting in a folder.
type PendingProposal struct {
	Path        string
	ID          string
	Level       string
	Candidates  int
	DistilledAt time.Time
}

// PendingProposals lists the proposals waiting under the project folder
// around directory, or under the home's pending folder when directory is
// not inside an initialised project.
func (orchestrator Orchestrator) PendingProposals(directory string) ([]PendingProposal, error) {
	services := orchestrator.Services
	folder := services.ProposalFiles.HomePendingFolder()
	location, err := services.WorkingCopy.Locate(directory)
	if err == nil {
		folder = proposalfiles.PendingFolderOf(location.Folder)
	}
	pending, err := services.ProposalFiles.ListPending(folder)
	if err != nil {
		return nil, err
	}
	var listed []PendingProposal
	for _, entry := range pending {
		listed = append(listed, PendingProposal{Path: entry.Path, ID: entry.Proposal.ID, Level: entry.Proposal.DistilledFrom, Candidates: len(entry.Proposal.Candidates), DistilledAt: entry.Proposal.DistilledAt})
	}
	return listed, nil
}

// DisconnectPlan is what disconnecting an organisation does on this
// machine: its clone goes, and the projects registered for it, whose clones
// keep what sync wrote until rein reset project runs in each.
type DisconnectPlan struct {
	Organization  machine.OrganizationRef
	OrgClonePath  string
	ProjectClones []string
}

// PlanDisconnect says what DisconnectOrganization would do with the
// organisation of that slug. It changes nothing.
func (orchestrator Orchestrator) PlanDisconnect(slug string) (DisconnectPlan, error) {
	organization, orgClonePath, err := orchestrator.Organizations.Lookup(slug)
	if err != nil {
		return DisconnectPlan{}, err
	}
	projectClones, err := orchestrator.Organizations.ProjectClones()
	if err != nil {
		return DisconnectPlan{}, err
	}
	plan := DisconnectPlan{Organization: organization, OrgClonePath: orgClonePath}
	for _, projectClone := range projectClones {
		if projectClone.Organization == organization.ID {
			plan.ProjectClones = append(plan.ProjectClones, projectClone.ClonePath)
		}
	}
	return plan, nil
}

// AgentStatus is one coding agent rein knows of, and whether rein writes
// its settings: it has an adapter whose format rein compiles.
type AgentStatus struct {
	ports.KnownAgent
	Supported bool
}

// Agents lists the coding agents rein knows of, the supported ones first,
// each with whether it is installed here (P7.6). It changes nothing.
func (orchestrator Orchestrator) Agents() []AgentStatus {
	if orchestrator.Catalogue == nil {
		return nil
	}
	supported := map[string]bool{}
	for _, agent := range orchestrator.Snapshots.Agents {
		supported[agent.Name()] = agent.Format() != ""
	}
	var listed []AgentStatus
	for _, known := range orchestrator.Catalogue.Known() {
		listed = append(listed, AgentStatus{KnownAgent: known, Supported: supported[known.Name]})
	}
	sort.SliceStable(listed, func(left int, right int) bool {
		return listed[left].Supported && !listed[right].Supported
	})
	return listed
}

// ProposalReview is a pending proposal as the page reviews it (P4.9): the
// document with its candidates, and the levels a candidate may go to: the
// organisation, the project's teams, the project and the user's own, then
// any other level a candidate already names.
type ProposalReview struct {
	Path     string
	Proposal proposal.Proposal
	Levels   []string
}

// ReviewProposal reads the pending proposal at proposalPath and the levels
// its project offers, from the organisation's clone as it is. It changes
// nothing.
func (orchestrator Orchestrator) ReviewProposal(proposalPath string) (ProposalReview, error) {
	services := orchestrator.Services
	document, err := services.ProposalFiles.Read(proposalPath)
	if err != nil {
		return ProposalReview{}, err
	}
	organization, orgClonePath, err := services.Organizations.Lookup(document.Organization)
	if err != nil {
		return ProposalReview{}, err
	}
	tree, err := services.Records.Tree(orgClonePath)
	if err != nil {
		return ProposalReview{}, err
	}
	organizationLevel := address.Organizations + "." + organization.Slug
	levels := []string{organizationLevel}
	distilledFrom, err := address.Parse(document.DistilledFrom)
	if err == nil && distilledFrom.Kind() == address.Projects {
		for _, team := range tree.Projects[distilledFrom.ID()].Teams {
			levels = append(levels, organizationLevel+"."+address.Teams+"."+team)
		}
		levels = append(levels, document.DistilledFrom)
	}
	levels = append(levels, userLevelOf(organization))
	for _, candidate := range document.Candidates {
		if !slices.Contains(levels, candidate.Level) {
			levels = append(levels, candidate.Level)
		}
	}
	return ProposalReview{Path: proposalPath, Proposal: document, Levels: levels}, nil
}

// DeclarationDescription is a declaration as the gateway shows and edits
// it: its place and its selectors.
type DeclarationDescription struct {
	Organization string
	Address      string
	Level        string
	Kind         string
	ID           string
	Selectors    declaration.Selectors
	Files        []string
}

// DescribeDeclaration reads one declaration from the org clone and changes
// nothing.
func (orchestrator Orchestrator) DescribeDeclaration(organizationSlug string, declarationAddress string) (DeclarationDescription, error) {
	located, err := locateDeclaration(orchestrator.Services, organizationSlug, declarationAddress)
	if err != nil {
		return DeclarationDescription{}, err
	}
	files, selectors, err := readDeclaration(located)
	if err != nil {
		return DeclarationDescription{}, err
	}
	description := DeclarationDescription{Organization: located.organization.Slug, Address: declarationAddress, Level: located.level, Kind: located.kind, ID: located.id, Selectors: selectors, Files: sortedKeys(files)}
	return description, nil
}

// ListDeclarations reads every declaration of an organisation from its
// clone, the ones at level when given, sorted by address.
func (orchestrator Orchestrator) ListDeclarations(organizationSlug string, level string) ([]DeclarationDescription, error) {
	services := orchestrator.Services
	organization, orgClonePath, err := resolveOrganization(services, organizationSlug)
	if err != nil {
		return nil, err
	}
	catalogue, err := distill.LoadCatalogue(orgClonePath)
	if err != nil {
		return nil, err
	}
	var listed []DeclarationDescription
	for _, entry := range catalogue.Entries {
		if level != "" && entry.Level != level {
			continue
		}
		located := declarationLocation{organization: organization, orgClonePath: orgClonePath, level: entry.Level, levelPath: levelPathOf(entry.Level), kind: entry.Kind, id: entry.ID}
		files, selectors, err := readDeclaration(located)
		if err != nil {
			return nil, err
		}
		listed = append(listed, DeclarationDescription{Organization: organization.Slug, Address: entry.Address, Level: entry.Level, Kind: entry.Kind, ID: entry.ID, Selectors: selectors, Files: sortedKeys(files)})
	}
	sort.Slice(listed, func(left, right int) bool { return listed[left].Address < listed[right].Address })
	return listed, nil
}

// Lint lints the harness files under folder, as rein lint does, but what
// the repository holding it ignores, such as a scratch folder whose clone
// of an org repository would read as this project's own (Q88 a); a folder
// outside a repository is linted whole.
func (orchestrator Orchestrator) Lint(folder string) (lint.Report, error) {
	ignored, err := orchestrator.Services.WorkingCopy.Ignored(folder)
	if err != nil {
		return lint.Report{}, err
	}
	return lint.Run(folder, ignored...)
}

// RefreshOrganization pulls the org clone and then describes the
// organisation, so a listing shows what main holds.
func (orchestrator Orchestrator) RefreshOrganization(slug string) (OrganizationDescription, error) {
	services := orchestrator.Services
	organization, orgClonePath, err := resolveOrganization(services, slug)
	if err != nil {
		return OrganizationDescription{}, err
	}
	err = services.Records.Pull(accessOf(organization), orgClonePath)
	if err != nil {
		return OrganizationDescription{}, err
	}
	return orchestrator.DescribeOrganization(organization.Slug)
}

// snapshotFate says what became of a project's latest snapshots, by the
// hash a proposal records over all of them, one per agent in distill's
// order: pending in the clone, proposed in the history, or not distilled yet.
func snapshotFate(services Services, clone machine.ProjectClone, pending []proposalfiles.Pending) string {
	stored, err := services.Snapshots.Latest(clone.Address)
	if err != nil || len(stored) == 0 {
		return ""
	}
	var contents [][]byte
	for _, snapshot := range stored {
		content, err := services.Snapshots.Content(snapshot.Path)
		if err != nil {
			return ""
		}
		contents = append(contents, content)
	}
	digest := proposal.DigestOf(contents...)
	for _, entry := range pending {
		if entry.Proposal.Snapshot.SHA256 == digest {
			return "snapshot distilled, proposal pending at " + entry.Path
		}
	}
	parsed, err := address.Parse(clone.Address)
	if err == nil {
		history, _ := services.ProposalFiles.History(parsed.OrganizationSlug())
		for _, entry := range history {
			if entry.Proposal.Snapshot.SHA256 == digest {
				return "snapshot distilled and proposed, " + entry.Proposal.PullRequest
			}
		}
	}
	return "snapshot not distilled yet; rein distill"
}

// DistillerKeyName is the variable that holds the key of the named or
// active organisation's distiller, which rein key set and remove act on
// when no name is given (Q59). It reads the org clone and changes nothing.
func (orchestrator Orchestrator) DistillerKeyName(organizationSlug string) (string, error) {
	organization, orgClonePath, err := resolveOrganization(orchestrator.Services, organizationSlug)
	if err != nil {
		return "", err
	}
	tree, err := orchestrator.Services.Records.Tree(orgClonePath)
	if err != nil {
		return "", err
	}
	if tree.Providers.Distiller == nil {
		return "", refusal.New(fmt.Sprintf("%s declares no distiller provider in %s; name the variable: rein key set NAME", organization.Slug, declaration.ProvidersFile))
	}
	return tree.Providers.Distiller.KeyVariable, nil
}
