// Package wording is the sentences rein's CLI and its pages both show
// (D60): what a command will do, what it did and what comes next, built
// from the orchestration's plain data, so the terminal and the page say
// the same thing. Each gateway lays them out its own way: the CLI prints a
// line each, a warning on the error stream; the page lists them, a warning
// marked.
package wording

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
	"github.com/Danidani23/agents-rein/internal/app/2_services/distill"
	"github.com/Danidani23/agents-rein/internal/app/2_services/machine"
	"github.com/Danidani23/agents-rein/internal/app/2_services/proposal"
)

// Line is one sentence of what a command did; Warning marks what needs the
// developer's eye.
type Line struct {
	Text    string
	Warning bool
}

// Outcome is what a command did: its headline, its lines, the next step,
// and the lines that close it after the next step.
type Outcome struct {
	Headline string
	Lines    []Line
	Next     string
	Closing  []Line
}

// ResetProject is what reset project says before it asks: what it will do
// to the clone at folder, and the explanation behind its question.
func ResetProject(folder string) (summary string, explanation string) {
	summary = fmt.Sprintf("This will put back the agent's files rein init moved out of %s, take the rein block out of .gitignore, forget the clone on this machine, and commit the put-back.", folder)
	explanation = "The files come back from their snapshots in rein's store exactly as they were. The commit holds only the files that were tracked and .gitignore; pushing it is yours. The snapshots stay until rein reset machine."
	return summary, explanation
}

// Restored is what reset project did.
func Restored(result orchestration.RestoreResult) Outcome {
	done := Outcome{Headline: fmt.Sprintf("restored %s, formerly %s", result.Folder, result.Address), Next: "the clone is as before rein init; rein init puts it under rein again, rein org destroy and rein reset machine take the rest off this machine"}
	if len(result.Restored) > 0 {
		done.Lines = append(done.Lines, Line{Text: "put back: " + strings.Join(result.Restored, ", ")})
	} else {
		done.Lines = append(done.Lines, Line{Text: "nothing to put back: init had moved nothing out"})
	}
	if len(result.InsertsRemoved) > 0 {
		done.Lines = append(done.Lines, Line{Text: "removed sync's files: " + strings.Join(result.InsertsRemoved, ", ")})
	}
	if len(result.InsertsKept) > 0 {
		done.Lines = append(done.Lines, Line{Text: "kept, edited by hand since sync wrote them: " + strings.Join(result.InsertsKept, ", "), Warning: true})
	}
	if result.IgnoreRemoved {
		done.Lines = append(done.Lines, Line{Text: ".gitignore: rein block removed"})
	}
	switch {
	case result.Commit != "":
		done.Lines = append(done.Lines, Line{Text: "committed " + result.Commit[:min(7, len(result.Commit))] + ": restore agent settings from rein (rein reset project)"})
	case result.CommitError != "":
		done.Lines = append(done.Lines, Line{Text: "the put-back is staged but not committed: " + result.CommitError, Warning: true})
	default:
		done.Lines = append(done.Lines, Line{Text: "the put-back is staged, not committed"})
	}
	return done
}

// SyncNext is what comes after a sync.
const SyncNext = "a new session in the clone reads the harness, and /clear loads it in an open one; a change to it is proposed with rein distill and rein propose, never edited in the clone"

// SyncedNotes are what a sync of one clone says beside the files it
// wrote: an edit kept in a snapshot, files not written by rein, the
// compiler's notes, the variables its tool servers lack, and an agent that
// has not trusted the folder yet.
func SyncedNotes(synced orchestration.CloneSync) []Line {
	var lines []Line
	snapshot := filepath.Base(synced.SnapshotPath)
	if synced.SnapshotPath != "" && len(synced.Modified) > 0 {
		lines = append(lines, Line{Text: fmt.Sprintf("your edits to %s were kept in the snapshot %s before being overwritten", strings.Join(synced.Modified, ", "), snapshot)})
	}
	if len(synced.Foreign) > 0 {
		lines = append(lines, Line{Text: "not written by rein, so in no other clone and not in the organisation's repository: " + strings.Join(synced.Foreign, ", "), Warning: true})
		if synced.SnapshotPath != "" {
			lines = append(lines, Line{Text: fmt.Sprintf("the files not from rein are in the snapshot %s; rein distill --snapshot %s turns them into a proposal", snapshot, snapshot)})
		} else {
			lines = append(lines, Line{Text: "a sync with force keeps the files not from rein in a snapshot for rein distill"})
		}
	}
	for _, note := range synced.Notes {
		lines = append(lines, Line{Text: "note: " + note})
	}
	if len(synced.UnsetVariables) > 0 {
		lines = append(lines, Line{Text: fmt.Sprintf("the tool servers of %s need %s in your shell, not set", synced.Address, strings.Join(synced.UnsetVariables, ", ")), Warning: true})
	}
	for _, untrusted := range synced.Untrusted {
		lines = append(lines, Line{Text: fmt.Sprintf("%s has not trusted this folder yet, so rein's tool server stays pending; start it there once and accept the trust dialog: cd %s && %s", untrusted.Agent, synced.Folder, untrusted.Command), Warning: true})
	}
	return lines
}

// LoggedIn is what a login ends with.
func LoggedIn(login string) string {
	return "logged in as " + login + "; the token is in your keychain"
}

// LogOut is what a logout says before it asks, and LoggedOut what it ends
// with: the account stays, logged out (D61).
func LogOut(login string) string {
	return "This will delete the token of " + login + " from your keychain. The account stays on this machine, logged out, and the organisations that act with it wait until it logs in again."
}

func LoggedOut(login string) string {
	return "logged out " + login + "; the account stays, and rein login " + login + " logs it in again"
}

// HostName is how a host is named to a person.
func HostName(host string) string {
	switch host {
	case "github":
		return "GitHub"
	case "gitlab":
		return "GitLab"
	}
	return host
}

// AccountAdded is what adding an account ends with.
func AccountAdded(result orchestration.AddAccountResult) string {
	if result.Known {
		return result.Login + " is an account on this machine already; its token is renewed and in your keychain"
	}
	return "added " + result.Login + " on " + HostName(result.Host) + "; the token is in your keychain"
}

// RemoveAccount is what removing an account says before it asks: what goes,
// or, while organisations act with it, why it cannot go yet.
func RemoveAccount(plan orchestration.RemoveAccountPlan) (summary string, refused string) {
	login := plan.Account.Login
	if len(plan.Acting) > 0 {
		return "", login + " acts for " + strings.Join(plan.Acting, ", ") + ". Disconnect each first, with rein org disconnect " + plan.Acting[0] + ", then remove the account."
	}
	return "This will delete the token of " + login + " from your keychain and forget the account on this machine.", ""
}

// AccountRemoved is what removing an account ends with.
func AccountRemoved(login string) string {
	return "removed the account " + login + " and its token"
}

// Update is what rein update says of its plan: where this rein stands, and
// either how it is updated, the confirmation's summary and explanation
// when rein replaces itself, or why it does not.
func Update(plan orchestration.UpdatePlan) (lines []string, summary string, explanation string, refused string) {
	switch {
	case !plan.Newer && plan.Latest != plan.Current:
		return []string{fmt.Sprintf("rein %s is the latest release; this build, %s, is newer than it", plan.Latest, plan.Current)}, "", "", ""
	case !plan.Newer:
		return []string{fmt.Sprintf("rein %s is the latest release, and this is it", plan.Latest)}, "", "", ""
	}
	lines = []string{fmt.Sprintf("rein %s is available; this is %s", plan.Latest, plan.Current)}
	switch {
	case plan.Command != "":
		lines = append(lines, fmt.Sprintf("this rein was installed by %s, which updates it: %s", plan.InstalledBy, plan.Command))
	case plan.Advice != "":
		lines = append(lines, fmt.Sprintf("this rein at %s came from %s; %s", plan.Executable, plan.InstalledBy, plan.Advice))
	case !plan.Self:
		refused = fmt.Sprintf("this rein at %s was not installed by a package manager or the install script, so rein does not replace it; install the new release the way this one was installed", plan.Executable)
	case !plan.Writable:
		refused = fmt.Sprintf("%s cannot be replaced: its folder is not writable", plan.Executable)
	default:
		summary = fmt.Sprintf("This will download rein %s for this machine, verify it against the release's checksum file, and put it in place of %s.", plan.Latest, plan.Executable)
		explanation = "The archive comes from the GitHub release of Danidani23/agents-rein. A build that fails the checksum is not installed. The running command finishes; the next rein is the new one."
	}
	return lines, summary, explanation, refused
}

// Updated is what an update ends with.
func Updated(replaced string, version string) string {
	return fmt.Sprintf("updated %s to rein %s", replaced, version)
}

// ResetMachine is what reset machine says it will do, one line each.
func ResetMachine(plan orchestration.ResetPlan) []string {
	summary := []string{"This will:", fmt.Sprintf("- put back %d initialised projects and commit the put-back in each:", len(plan.ProjectClones))}
	for _, project := range plan.ProjectClones {
		summary = append(summary, fmt.Sprintf("    %s  (%s)", project.ClonePath, project.Address))
	}
	summary = append(summary, fmt.Sprintf("- remove %d placements rein made in your agent's home; your own files are untouched", len(plan.Placements)))
	for _, placed := range plan.Placements {
		summary = append(summary, "    "+placed.Path)
	}
	if len(plan.Imports) > 0 {
		summary = append(summary, fmt.Sprintf("- remove %d imports under %s", len(plan.Imports), plan.ImportsFolder))
	}
	summary = append(summary, fmt.Sprintf("- forget %d organisations and delete their clones under %s; the remotes stay", len(plan.Organizations), plan.OrgClonesFolder))
	summary = append(summary, fmt.Sprintf("- remove the proposals under %s, and erase rein's store %s, with the ledger and the snapshots, and its key; your logins stay", plan.ProposalsFolder, plan.Store))
	return summary
}

// ResetMachineExplanation is what stands behind reset machine's question.
const ResetMachineExplanation = "reset machine is reset project for everything, then forgetting. Every initialised project is put back as rein reset project does: the files init moved out return from their snapshots, the rein block leaves .gitignore, and the put-back is committed. Every link or copy rein made in an agent's home is removed, dangling ones included; one that points somewhere rein did not record is left alone and reported. Then the organisations are forgotten and their clones deleted, the proposals removed, and rein's store, with the ledger and the snapshots, is erased with its key; your logins stay, their tokens in the keychain. The remotes on GitHub are never touched. A project whose restore fails stops the reset before anything is wiped, so no snapshot is ever lost."

// MachineReset is what reset machine did after the projects it put back,
// which Restored words: the placements, the clones and what was wiped.
func MachineReset(result orchestration.ResetResult) Outcome {
	done := Outcome{Headline: fmt.Sprintf("reset done; %d placements kept because they were not rein's", result.Kept), Next: "the machine is as before rein; rein login and rein org connect bring it back"}
	for _, unplaced := range result.Placements {
		switch {
		case unplaced.Removed:
			done.Lines = append(done.Lines, Line{Text: "removed  " + unplaced.Path})
		case unplaced.Reason != "":
			done.Lines = append(done.Lines, Line{Text: "skipped  " + unplaced.Path + ": " + unplaced.Reason, Warning: true})
		default:
			done.Lines = append(done.Lines, Line{Text: "gone     " + unplaced.Path})
		}
	}
	for _, organizationID := range result.RemovedOrgClones {
		done.Lines = append(done.Lines, Line{Text: "removed  clone " + organizationID})
	}
	done.Lines = append(done.Lines, Line{Text: "removed  " + strings.Join(result.Wiped, ", ")})
	return done
}

// ProjectReset is how reset machine says a project it did not put back.
func ProjectReset(project orchestration.ProjectReset) Line {
	if project.Failed {
		return Line{Text: "failed   " + project.Folder + ": " + project.Skipped, Warning: true}
	}
	return Line{Text: "skipped  " + project.Folder + ": " + project.Skipped, Warning: true}
}

// KeyRemove is what removing a provider's key says before it asks, and
// KeyRemoved what it ends with.
func KeyRemove(name string) string {
	return "This will remove " + name + " from your keychain; a distiller that names it then reads it from your environment, or rein key set keeps it again."
}

func KeyRemoved(name string) string {
	return "removed " + name + " from your keychain"
}

// Distilled is what distill did: each candidate with its verdict, notes,
// the distiller's judgement and whom it reaches; the distiller's line; the
// counts; the proposal written; what is in conflict or fails the lint; the
// next step; and, last, the distiller's conversation (Q49). A blank line
// parts the groups.
func Distilled(result orchestration.DistillResult) Outcome {
	document := result.Proposal
	done := Outcome{Headline: fmt.Sprintf("distilled %d candidates for %s from the snapshot %s", len(document.Candidates), result.Level, filepath.Base(document.Snapshot.Path))}
	counts := map[string]int{}
	var conflicts, failing []proposal.Candidate
	for _, candidate := range document.Candidates {
		counts[candidate.Compared.Verdict]++
		line := fmt.Sprintf("  %-10s %-24s %s", candidate.Compared.Verdict, candidate.Kind+"/"+candidate.ID, strings.Join(candidate.Sources, ", "))
		if len(candidate.Compared.Related) > 0 {
			line += "  = " + strings.Join(candidate.Compared.Related, ", ")
		}
		done.Lines = append(done.Lines, Line{Text: line})
		for _, note := range candidate.Notes {
			done.Lines = append(done.Lines, Line{Text: "             note: " + note})
		}
		if candidate.Judge != nil {
			done.Lines = append(done.Lines, Line{Text: "             distiller: " + judgementLine(candidate)})
		}
		// whom a declaration for the organisation or a team reaches (D40)
		if reached, found := result.Reaches[candidate.Kind+"/"+candidate.ID]; found {
			projects := "no project yet"
			if len(reached) > 0 {
				projects = strings.Join(reached, ", ")
			}
			done.Lines = append(done.Lines, Line{Text: "             reaches: " + projects})
		}
		if candidate.Conflict != nil {
			conflicts = append(conflicts, candidate)
		}
		if len(result.LintErrors[candidate.Kind+"/"+candidate.ID]) > 0 {
			failing = append(failing, candidate)
		}
	}
	distiller := fmt.Sprintf("distiller: %s %s", document.Judge.Backend, document.Judge.Status)
	// an answer sent back is said after the fact, not only by the spinner (P2.58)
	if len(document.Judge.Rejected) > 0 {
		distiller += ", after its first answer was sent back for: " + strings.Join(document.Judge.Rejected, "; ")
	}
	if len(document.Judge.Problems) > 0 {
		distiller += ": " + strings.Join(document.Judge.Problems, "; ")
	}
	done.Lines = append(done.Lines, Line{Text: distiller})
	for _, skipped := range document.Skipped {
		done.Lines = append(done.Lines, Line{Text: "  skipped    " + skipped})
	}
	done.Lines = append(done.Lines, Line{Text: fmt.Sprintf("%d new, %d identical to an existing declaration, %d sharing an id with another level", counts[distill.VerdictNew], counts[distill.VerdictIdentical], counts[distill.VerdictSameID])})
	done.Lines = append(done.Lines, Line{}, Line{Text: "written to " + result.File})
	// the files in conflict or failing the lint close the output, each a full path the terminal opens
	if len(conflicts) > 0 {
		done.Lines = append(done.Lines, Line{}, Line{Text: fmt.Sprintf("%d in conflict, which rein propose waits for: drop, override or amend each", len(conflicts)), Warning: true})
		for _, candidate := range conflicts {
			done.Lines = append(done.Lines, Line{Text: fmt.Sprintf("  %s  with %s", filepath.Join(result.File, proposal.CandidateFileName(candidate)), strings.Join(candidate.Conflict.With, ", "))})
		}
	}
	if len(failing) > 0 {
		done.Lines = append(done.Lines, Line{}, Line{Text: fmt.Sprintf("%d failing the lint, which rein propose refuses: mend the text under files in each", len(failing)), Warning: true})
		for _, candidate := range failing {
			for _, message := range result.LintErrors[candidate.Kind+"/"+candidate.ID] {
				done.Lines = append(done.Lines, Line{Text: fmt.Sprintf("  %s  %s", filepath.Join(result.File, proposal.CandidateFileName(candidate)), message)})
			}
		}
	}
	switch {
	case len(conflicts) > 0 && len(failing) > 0:
		done.Next = "set conflict.resolution in each file in conflict, mend the files that fail the lint, review the rest, then rein propose opens the pull request"
	case len(conflicts) > 0:
		done.Next = "set conflict.resolution in each file in conflict, review the rest, then rein propose opens the pull request"
	case len(failing) > 0:
		done.Next = "mend the files that fail the lint, review the rest, then rein propose opens the pull request"
	default:
		done.Next = "review and edit it, then rein propose opens the pull request"
	}
	// the last line opens the distiller's conversation, which claude keeps out of its picker (Q49)
	if result.Conversation != "" {
		done.Closing = []Line{{}, {Text: "the distiller's conversation, to read or go on with it: " + result.Conversation}}
	}
	return done
}

// judgementLine renders a judgement on one line, with the level
// the candidate goes to and its labels.
func judgementLine(candidate proposal.Candidate) string {
	judgement := candidate.Judge
	line := judgement.Verdict
	// the distiller may quote one declaration twice; it is named once
	var named []string
	for _, quote := range judgement.Quotes {
		if slices.Contains(named, quote.Address) {
			continue
		}
		named = append(named, quote.Address)
		line += " with " + quote.Address
	}
	switch judgement.Suggestion {
	case "lift":
		line += "; lift to " + candidate.Level
		if len(candidate.ApplyIf) > 0 {
			line += ", applyIf " + strings.Join(candidate.ApplyIf, " ")
		} else if judgement.Everywhere != "" {
			line += ", every project: " + judgement.Everywhere
		}
	case "drop":
		line += "; drop, left out"
	default:
		line += "; " + judgement.Suggestion + " at " + candidate.Level
	}
	return line + ": " + judgement.Reason
}

// Distill is what distill from a clone says before it runs.
func Distill(folder string) string {
	return fmt.Sprintf("This will turn the agent's files rein took from %s into candidate declarations of its project, compare each with what the organisation declares, ask the distiller where each belongs, which usually takes 5 to 10 minutes, and write them as one proposal in the clone's .rein/proposals/, to review before propose. Nothing goes into the organisation's repository.", folder)
}

// Propose is what propose says of its plan before it asks: how many
// declarations from source go where, the documents and the label changes
// beside them, and each candidate's placement.
func Propose(source string, plan orchestration.ProposalPlan) []string {
	lines := []string{fmt.Sprintf("This will write %d declarations from %s on a branch of the org clone of %s, push the branch\nand open a pull request on GitHub:", len(plan.Included), source, plan.Organization)}
	if len(plan.Documents) > 0 {
		lines = append(lines, fmt.Sprintf("and write %d documents into the project's clone, uncommitted: %s", len(plan.Documents), strings.Join(plan.Documents, ", ")))
	}
	for _, change := range plan.Labels {
		lines = append(lines, "  label: "+change)
	}
	return append(lines, Placement(plan)...)
}

// ProposeExplanation is what stands behind propose's question.
const ProposeExplanation = "Nothing reaches main: the pull request is reviewed by the code owners, and rein review checks it. If a step fails, the branch is removed again."

// Placement is each candidate with its verdict, level and labels, the ones
// the proposal excludes, and the ones left out as identical.
func Placement(plan orchestration.ProposalPlan) []string {
	var lines []string
	for _, planned := range plan.Included {
		line := fmt.Sprintf("  %-10s %s/%s  at %s", planned.Verdict, planned.Kind, planned.ID, planned.Level)
		if len(planned.ApplyIf) > 0 {
			line += ", applyIf " + strings.Join(planned.ApplyIf, " ")
		}
		if len(planned.Related) > 0 {
			line += "  same id at " + strings.Join(planned.Related, ", ")
		}
		lines = append(lines, line)
	}
	for _, planned := range plan.Excluded {
		excludedBy := planned.Judge
		if excludedBy == "" {
			excludedBy = "by the proposal"
		}
		lines = append(lines, fmt.Sprintf("  excluded   %s/%s  %s", planned.Kind, planned.ID, excludedBy))
	}
	for _, planned := range plan.LeftOut {
		lines = append(lines, fmt.Sprintf("  left out   %s/%s  identical to %s", planned.Kind, planned.ID, strings.Join(planned.Related, ", ")))
	}
	return lines
}

// Proposed is what propose did: its headline, each candidate's placement
// with the label changes, then, after the pull request, where the
// proposal and the documents went, and the next step.
func Proposed(result orchestration.ProposeResult) (headline string, placement []string, after []string, next string) {
	headline = fmt.Sprintf("proposed %d declarations on branch %s", len(result.Included), result.Branch)
	placement = Placement(result.ProposalPlan)
	for _, change := range result.Labels {
		placement = append(placement, "  label: "+change)
	}
	if result.HistoryFile != "" {
		after = append(after, "the proposal moved to "+result.HistoryFile)
	}
	next = "review and merge it, then rein sync in each clone of its projects"
	if len(result.Documents) > 0 {
		after = append(after, "written into the project's clone, uncommitted: "+strings.Join(result.Documents, ", "))
		next = "commit the documents in the project's repository; review and merge the pull request, then rein sync in each clone of its projects"
	}
	return headline, placement, after, next
}

// AgentState is where an agent rein knows of stands on this machine: found
// or not, and whether rein writes its settings or plans to (P7.6).
func AgentState(agent orchestration.AgentStatus) string {
	switch {
	case agent.Installed && agent.Supported:
		return "installed, rein writes its settings"
	case agent.Supported:
		return "not installed; rein writes its settings once it is"
	case agent.Installed:
		return "installed, not supported yet"
	}
	return "not installed, planned"
}

// Connected is what a connect did, org connect's and org create's.
func Connected(result orchestration.ConnectResult) []string {
	lines := []string{fmt.Sprintf("connected %s (%s) at %s", result.Slug, result.Name, result.OrgClonePath)}
	if result.BecameActive {
		lines = append(lines, "active organisation: "+result.Slug)
	}
	for _, snapshotPath := range result.SnapshotPaths {
		lines = append(lines, "snapshot of an agent's local settings, kept in rein's store on this machine: "+filepath.Base(snapshotPath))
	}
	return lines
}

// OrganizationCreated is what org create did on the host, a main left
// unprotected a warning, then what the connect did.
func OrganizationCreated(result orchestration.CreateResult, host string) []Line {
	visibility := "private"
	if !result.Private {
		visibility = "public"
	}
	lines := []Line{{Text: fmt.Sprintf("created %s/%s (%s) at %s", result.Owner, result.RepositoryName, visibility, result.Remote)}}
	if result.Adopted {
		lines = []Line{{Text: fmt.Sprintf("adopted the empty repository %s/%s at %s", result.Owner, result.RepositoryName, result.Remote)}}
	}
	if result.ProtectionRefused != "" {
		lines = append(lines, Line{Text: fmt.Sprintf("warning: main is not protected; %s said: %s", HostName(host), result.ProtectionRefused), Warning: true})
	} else {
		lines = append(lines, Line{Text: "protected main: pull requests with a code-owner review"})
	}
	for _, line := range Connected(result.Connected) {
		lines = append(lines, Line{Text: line})
	}
	return lines
}

// Disconnect is what disconnecting an organisation will do on this
// machine, before it is asked.
func Disconnect(plan orchestration.DisconnectPlan) []string {
	lines := []string{fmt.Sprintf("This will disconnect %s on this machine: forget it, remove its clone at %s and forget %d project registrations.", plan.Organization.Slug, plan.OrgClonePath, len(plan.ProjectClones))}
	if len(plan.ProjectClones) > 0 {
		lines = append(lines, "These project clones keep their generated files until rein reset project runs in them:")
		for _, clonePath := range plan.ProjectClones {
			lines = append(lines, "  "+clonePath)
		}
	}
	return lines
}

// Disconnected is what a disconnect did, and which organisation is active
// after it.
func Disconnected(slug string, result orchestration.DisconnectResult) []string {
	lines := []string{fmt.Sprintf("disconnected %s: removed the clone at %s and %d project registrations", slug, result.OrgClonePath, result.RemovedProjectClones)}
	if result.ActiveAfter == "" {
		return append(lines, "no active organisation")
	}
	return append(lines, "active organisation: "+result.ActiveAfter)
}

// CreateOrganizationIntro is what org create makes, before it asks.
func CreateOrganizationIntro(host string) string {
	return "org create makes a new org repository on " + HostName(host) + " for an organisation's agent settings: " +
		"the repository, a first commit with the organisation record, the seeded label registry and " +
		"CODEOWNERS, protection of main so changes come through reviewed pull requests, and the " +
		"connection of this machine to it. Connecting takes a snapshot of your agents' local settings " +
		"into rein's store on this machine, as the record of what was there before rein; nothing " +
		"of them goes to " + HostName(host) + "."
}

// CreateOrganizationExplanation is what stands behind org create's question.
const CreateOrganizationExplanation = "The repository is created under the owner you chose, with you as its code owner, and this " +
	"machine connects to it. Nothing is placed into any agent yet; that is sync. Rein never deletes " +
	"a repository: if a step fails, the empty repository stays and running org create again adopts it."

// UseOrganization is what making an organisation the active one does.
func UseOrganization(slug string) string {
	return "This will make " + slug + " the active organisation: the one commands without a project go to, such as rein init for a new project. A project already initialised stays bound to its own organisation."
}

// ConnectOrganization is what connecting an organisation does.
const ConnectOrganization = "rein clones the organisation's repository, checks that it holds exactly one organisation record, keeps the clone under ~/.rein/orgs/ and adds the organisation to this machine; the first one connected becomes the active one. Connecting takes a snapshot of your agents' local settings into rein's store on this machine, as the record of what was there before rein."

// RepositoryStays is what destroy says of the org repository before it
// asks: rein never deletes it (D26).
func RepositoryStays(organization machine.OrganizationRef) string {
	return repositoryPhrase(organization) + " stays; rein never deletes a repository. The steps to delete it by hand follow."
}

// repositoryPhrase names the org repository for people: owner/name on the
// host when the record knows them, the remote otherwise.
func repositoryPhrase(organization machine.OrganizationRef) string {
	if organization.Owner == "" || organization.Repository == "" {
		return "The remote " + organization.Remote
	}
	label := HostName(organization.Host)
	if label == organization.Host {
		label = "the host"
	}
	return "The repository " + organization.Owner + "/" + organization.Repository + " on " + label
}

// DeletionSteps is what a person does to delete the org repository by
// hand, since rein never does (D26); settingsURL is the host's page for
// it.
func DeletionSteps(organization machine.OrganizationRef, settingsURL string) []string {
	const afterwards = "Afterwards rein reset machine removes what is left of rein on this machine."
	if organization.Owner == "" || organization.Repository == "" {
		return []string{fmt.Sprintf("The remote %s is untouched; delete it where it lives if you want it gone.", organization.Remote), afterwards}
	}
	repository := organization.Owner + "/" + organization.Repository
	return []string{
		fmt.Sprintf("To delete %s on %s by hand:", repository, HostName(organization.Host)),
		"  1. Open " + settingsURL,
		"  2. At the bottom of the page, under Danger Zone, choose Delete this repository.",
		fmt.Sprintf("  3. Type %s to confirm; %s asks for your password or passkey.", repository, HostName(organization.Host)),
		afterwards,
	}
}

// RecordWritten and RecordRewritten stand behind creating and changing a
// team or a project record, RegistryWritten behind changing the label
// registry: each goes to main directly, as the organisation's owner may
// (D13).
const (
	RecordWritten   = "The record is written into the organisation's clone, committed and pushed. If the push is rejected, the clone is put back as the remote has it and nothing changes."
	RecordRewritten = "The record is rewritten in the organisation's clone, committed and pushed. If the push is rejected, the clone is put back as the remote has it and nothing changes."
	RegistryWritten = "The registry file is written in the organisation's clone, committed and pushed. If the push is rejected, the clone is put back as the remote has it and nothing changes."
	// ProjectWritten and ProjectRewritten are the same for a project.
	ProjectWritten   = RecordWritten + " The fingerprint that binds a clone to the project is added by rein init."
	ProjectRewritten = RecordRewritten + " Declarations apply by the new labels at the next sync of its clones."
)

// TeamCreateIntro is what team create makes, before it asks.
const TeamCreateIntro = "team create adds a team to an organisation: a record in the org repository that projects " +
	"name as theirs. The record is committed and pushed to main directly, as the organisation's " +
	"owner may do."

// ProjectCreateIntro is what project create makes, before it asks.
const ProjectCreateIntro = "project create adds a project to an organisation: a record in the org repository that says " +
	"which teams it belongs to and what it is, through labels from the registry. The record is " +
	"committed and pushed to main directly, as the organisation's owner may do. Binding a clone " +
	"to the project is rein init, later."

// LabelCategoryExplanation is what a label category is, when one is added.
const LabelCategoryExplanation = "A category groups values a project picks from, such as language or kind. Declarations apply by category:value, so a new category is a new way to say which projects a declaration is for."

// TeamCreated is what team create did.
func TeamCreated(result orchestration.CreateTeamResult) []string {
	return []string{fmt.Sprintf("created team %s (%s) in %s", result.Slug, result.Name, result.Organization), "record: " + result.RelativePath + ", pushed to main"}
}

// TeamEdited is what team edit did.
func TeamEdited(result orchestration.EditTeamResult) []string {
	return []string{fmt.Sprintf("changed team %s (%s) in %s: description", result.Slug, result.Name, result.Organization), "record: " + result.RelativePath + ", pushed to main"}
}

// ProjectCreated is what project create did.
func ProjectCreated(result orchestration.CreateProjectResult) []string {
	return []string{fmt.Sprintf("created project %s (%s) in %s for the team(s) %s", result.Slug, result.Name, result.Organization, strings.Join(result.Teams, ", ")), "record: " + result.RelativePath + ", pushed to main"}
}

// ProjectEdited is what project edit did.
func ProjectEdited(result orchestration.EditProjectResult) []string {
	return []string{fmt.Sprintf("changed project %s (%s) in %s: %s", result.Slug, result.Name, result.Organization, strings.Join(result.Changed, ", ")), "record: " + result.RelativePath + ", pushed to main"}
}

// LabelRegistryEdited is what label add, remove or set did.
func LabelRegistryEdited(operation orchestration.LabelOperation, result orchestration.LabelRegistryResult) []string {
	var done string
	switch {
	case operation == orchestration.LabelAdd && result.CreatedCategory:
		done = fmt.Sprintf("created the category %s with %s:%s in %s", result.Category, result.Category, result.Value, result.Organization)
	case operation == orchestration.LabelAdd:
		done = fmt.Sprintf("added %s:%s to the registry of %s", result.Category, result.Value, result.Organization)
	case operation == orchestration.LabelRemove:
		done = fmt.Sprintf("removed %s:%s from the registry of %s", result.Category, result.Value, result.Organization)
	default:
		required, multiple := "optional", "one value per project"
		if result.Required {
			required = "required"
		}
		if result.Multiple {
			multiple = "several values per project"
		}
		done = fmt.Sprintf("the category %s in %s is %s, %s", result.Category, result.Organization, required, multiple)
	}
	return []string{done, "registry: " + result.RelativePath + ", pushed to main"}
}
