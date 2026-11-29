package web

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Danidani23/agents-rein/internal/app/0_gateway/wording"
	"github.com/Danidani23/agents-rein/internal/app/1_orchestration"
	"github.com/Danidani23/agents-rein/internal/app/2_services/proposal"
	"github.com/Danidani23/agents-rein/internal/ports"
)

// Propose from the page (P4.9): the review shows a pending proposal's
// candidates with what the distiller and the comparison said, and asks
// what rein propose leaves to the candidates' files: whether each goes,
// its level, and the resolution of a conflict. Saving the choices writes
// them into those files; below them, the plan rein propose prints says
// what the choices as saved will do, and confirming it runs propose.

// proposeView is the review of one pending proposal.
type proposeView struct {
	frame
	Proposal    string
	Folder      string
	DistilledAt string
	Candidates  []candidateRow
	Saved       bool
	// Plan is what propose will do with the choices as saved, Refused why
	// it will not, Busy the action running now, which holds both back.
	Plan        []string
	Explanation string
	Refused     string
	Busy        string
	Back        string
}

// candidateRow is one candidate with what the page lets the developer
// choose of it: whether it goes, or its conflict's resolution, and its
// level.
type candidateRow struct {
	Index       int
	Name        string
	Compared    string
	Distiller   string
	Notes       []string
	Include     bool
	Conflict    string
	Resolutions []formChoice
	Levels      []levelChoice
}

// levelChoice is one level a candidate may go to.
type levelChoice struct {
	Value    string
	Label    string
	Selected bool
}

// resolutionNotes say what each resolution of a conflict does, as the
// candidate's file says it.
var resolutionNotes = []struct{ resolution, note string }{
	{proposal.ResolutionDrop, "the existing declaration holds"},
	{proposal.ResolutionOverride, "this one replaces it where the two disagree, refused against a required one"},
	{proposal.ResolutionAmend, "the existing one is wrong and changes in a proposal of its own"},
}

// pendingIn is the proposal at proposalPath when it waits in a project
// clone of this machine, and that clone; problem says why it is not one,
// and status what the refusal answers with.
func pendingIn(report orchestration.StatusReport, proposalPath string) (pending orchestration.PendingProposal, clone orchestration.CloneStatus, problem string, status int) {
	if len(report.Logins) == 0 {
		return pending, clone, "not logged in; Log in on This machine, which opens GitHub's device flow", http.StatusForbidden
	}
	for _, entry := range report.Pending {
		if entry.Path != proposalPath {
			continue
		}
		for _, candidate := range report.Clones {
			if strings.HasPrefix(entry.Path, candidate.ClonePath+string(filepath.Separator)) {
				return entry, candidate, "", 0
			}
		}
	}
	return pending, clone, proposalPath + " is not a proposal waiting in a project clone on this machine", http.StatusNotFound
}

// proposePreview shows the review of the pending proposal named, and the
// plan of its choices as saved, made under the machine lock since it pulls
// the organisation's clone, as rein propose does before it asks.
func proposePreview(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		pending, clone, problem, status := pendingIn(report, request.FormValue("proposal"))
		view := proposeView{frame: frameOf(request, report, version, "Propose", "projects", actions), Back: "/projects", Busy: actions.runningName(), Saved: request.FormValue("saved") == "on"}
		if problem != "" {
			view.Problem = problem
			render(writer, page, view, status)
			return
		}
		view.Title = "Propose " + projectOf(clone)
		view.Back = "/projects?project=" + projectOf(clone)
		review, err := orchestrator.ReviewProposal(pending.Path)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		view.Proposal, view.Folder, view.DistilledAt = pending.Path, shortPath(pending.Path), pending.DistilledAt.Local().Format(timeLayout)
		view.Candidates = candidateRowsOf(review)
		if view.Busy != "" {
			render(writer, page, view, http.StatusOK)
			return
		}
		// a holder of its own, so a rein propose waiting in line never joins the preview (R3)
		release := func(error) {}
		if orchestrator.Lock != nil {
			release, err = orchestrator.Lock.Acquire(request.Context(), ports.LockHolder{Command: "the preview of rein propose", Caller: "the page", Folder: clone.ClonePath}, nil)
			if err != nil {
				http.Error(writer, err.Error(), http.StatusConflict)
				return
			}
		}
		plan, err := orchestrator.PlanProposal(orchestration.ProposeRequest{Source: pending.Path})
		release(nil)
		if err != nil {
			view.Refused = strings.TrimSuffix(err.Error(), ".")
			render(writer, page, view, http.StatusOK)
			return
		}
		view.Plan = wording.Propose(view.Folder, plan)
		view.Explanation = wording.ProposeExplanation
		render(writer, page, view, http.StatusOK)
	})
}

// candidateRowsOf is each candidate of the review as the page lists it,
// with the levels its project offers.
func candidateRowsOf(review orchestration.ProposalReview) []candidateRow {
	var rows []candidateRow
	for index, candidate := range review.Proposal.Candidates {
		row := candidateRow{Index: index, Name: candidate.Kind + "/" + candidate.ID, Compared: candidate.Compared.Verdict, Notes: candidate.Notes, Include: candidate.Include}
		if len(candidate.Compared.Related) > 0 {
			row.Compared += " · " + strings.Join(candidate.Compared.Related, ", ")
		}
		if candidate.Judge != nil {
			row.Distiller = candidate.Judge.Suggestion + ": " + candidate.Judge.Reason
		}
		if candidate.Conflict != nil {
			row.Conflict = "conflicts with " + strings.Join(candidate.Conflict.With, ", ")
			for _, resolution := range resolutionNotes {
				row.Resolutions = append(row.Resolutions, formChoice{Name: "resolution-" + strconv.Itoa(index), Value: resolution.resolution, Label: resolution.resolution, Note: resolution.note, Checked: candidate.Conflict.Resolution == resolution.resolution})
			}
		}
		for _, level := range review.Levels {
			row.Levels = append(row.Levels, levelChoice{Value: level, Label: levelNameOf(level), Selected: level == candidate.Level})
		}
		rows = append(rows, row)
	}
	return rows
}

// proposeChoicesAction writes the review's choices into the proposal's
// files, after waiting for its turn at the machine lock as any change does
// (D56), and leads back to the review, which then plans them.
func proposeChoicesAction(orchestrator orchestration.Orchestrator) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		pending, clone, problem, status := pendingIn(report, request.FormValue("proposal"))
		if problem != "" {
			http.Error(writer, problem, status)
			return
		}
		count, err := strconv.Atoi(request.FormValue("candidates"))
		if err != nil {
			http.Error(writer, "the form names no count of candidates", http.StatusBadRequest)
			return
		}
		var choices []proposal.Choice
		for index := range count {
			field := func(name string) string { return request.FormValue(fmt.Sprintf("%s-%d", name, index)) }
			kind, id, _ := strings.Cut(field("candidate"), "/")
			choices = append(choices, proposal.Choice{Index: index, Kind: kind, ID: id, Include: field("include") == "on", Level: field("level"), Resolution: field("resolution")})
		}
		release := func(error) {}
		if orchestrator.Lock != nil {
			release, err = orchestrator.Lock.Acquire(request.Context(), ports.LockHolder{Command: "the choices of rein propose", Caller: "the page", Folder: clone.ClonePath}, nil)
			if err != nil {
				http.Error(writer, err.Error(), http.StatusConflict)
				return
			}
		}
		err = orchestrator.ProposalFiles.SaveChoices(pending.Path, choices)
		release(err)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusConflict)
			return
		}
		http.Redirect(writer, request, "/actions/propose?saved=on&proposal="+url.QueryEscape(pending.Path), http.StatusSeeOther)
	})
}

// proposeAction runs propose of the pending proposal named, as rein
// propose does with it, under the machine lock.
func proposeAction(orchestrator orchestration.Orchestrator, version string, actions *runner, page *template.Template) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		report, err := orchestrator.Status()
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		pending, clone, problem, status := pendingIn(report, request.FormValue("proposal"))
		name := "Propose " + projectOf(clone)
		begin(writer, request, actions, problem, status, name, func(current *run) (done outcome, err error) {
			acting := orchestrator
			acting.Progress = current.record
			release, err := lockFor(current, acting, "rein propose", clone.ClonePath)
			if err != nil {
				return joinedOutcome(err)
			}
			defer func() { release(err) }()
			result, err := acting.ProposeDeclarations(orchestration.ProposeRequest{Source: pending.Path})
			if err != nil {
				return outcome{}, err
			}
			headline, placement, after, next := wording.Proposed(result)
			done = outcome{Headline: headline, Next: next, Link: result.PullRequestURL, LinkLabel: "Open the pull request"}
			for _, line := range append(placement, after...) {
				done.Lines = append(done.Lines, outcomeLine{Text: line})
			}
			return done, nil
		}, func() previewView {
			return previewView{frame: frameOf(request, report, version, name, "projects", actions)}
		}, page)
	})
}

// waitingProposal is a proposal waiting in a clone, as the Projects page names
// it, with the link to its review.
type waitingProposal struct {
	Candidates  int
	DistilledAt string
	Link        string
}

// waitingIn are the proposals waiting in the clone at clonePath.
func waitingIn(pending []orchestration.PendingProposal, clonePath string) []waitingProposal {
	var rows []waitingProposal
	for _, entry := range pending {
		if strings.HasPrefix(entry.Path, clonePath+string(filepath.Separator)) {
			rows = append(rows, waitingProposal{Candidates: entry.Candidates, DistilledAt: entry.DistilledAt.Local().Format(timeLayout), Link: "/actions/propose?proposal=" + url.QueryEscape(entry.Path)})
		}
	}
	return rows
}
