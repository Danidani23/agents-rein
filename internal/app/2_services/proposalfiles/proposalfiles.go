// Package proposalfiles is the service that owns proposal files on disk:
// the pending ones, under .rein/proposals/ in a project clone or under
// <home>/proposals/pending/ for a home distillation, and the history under
// <home>/proposals/<org>/ once they were proposed.
package proposalfiles

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Danidani23/agents-rein/internal/app/2_services/proposal"
	"github.com/Danidani23/agents-rein/internal/app/2_services/refusal"
)

// CloneFolder is the folder a project clone keeps rein's own files in; the
// rein block of .gitignore covers it.
const CloneFolder = ".rein"

// Service writes, lists and moves proposals: folders, and the files of
// before folders, which it still reads. Clock names the history entries
// (D20); nil means the wall clock.
type Service struct {
	Home  string
	Clock func() time.Time
}

// Pending is a pending proposal with the folder, or the older file, it is in.
type Pending struct {
	Path     string
	Proposal proposal.Proposal
}

// Folder is where the history and the home's pending proposals live.
func (service Service) Folder() string {
	return filepath.Join(service.Home, "proposals")
}

// HomePendingFolder holds the pending proposals distilled from the agents'
// homes, which belong to no clone.
func (service Service) HomePendingFolder() string {
	return filepath.Join(service.Folder(), "pending")
}

// PendingFolderOf is where a clone keeps its pending proposals.
func PendingFolderOf(cloneRoot string) string {
	return filepath.Join(cloneRoot, CloneFolder, "proposals")
}

func (service Service) now() time.Time {
	if service.Clock == nil {
		return time.Now().UTC()
	}
	return service.Clock()
}

// RefusePending refuses a pending proposal of the id already in folder, a
// folder or an older file, unless force, since it may hold edits.
func (Service) RefusePending(folder string, id string, force bool) error {
	for _, existing := range []string{filepath.Join(folder, proposal.FolderName(id)), filepath.Join(folder, proposal.FileName(id))} {
		_, err := os.Stat(existing)
		if err == nil && !force {
			return fmt.Errorf("a proposal of this snapshot is pending at %s; edit and propose it, or distill with --force to replace it", existing)
		}
	}
	return nil
}

// WritePending writes a proposal into folder as its own folder. A pending
// proposal of the same id already there is refused unless force, which
// replaces both a folder and an older file.
func (service Service) WritePending(folder string, document proposal.Proposal, force bool) (string, error) {
	err := service.RefusePending(folder, document.ID, force)
	if err != nil {
		return "", err
	}
	proposalPath := filepath.Join(folder, proposal.FolderName(document.ID))
	legacyPath := filepath.Join(folder, proposal.FileName(document.ID))
	err = os.Remove(legacyPath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	return proposalPath, document.WriteFolder(proposalPath)
}

// ListPending reads the pending proposals in folder, oldest first by their
// distillation time; a folder that does not exist holds none.
func (Service) ListPending(folder string) ([]Pending, error) {
	entries, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var pending []Pending
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "proposal-") || !isProposal(folder, entry) {
			continue
		}
		proposalPath := filepath.Join(folder, entry.Name())
		document, err := proposal.Load(proposalPath)
		if err != nil {
			return nil, err
		}
		if document.Status == proposal.StatusPending {
			pending = append(pending, Pending{Path: proposalPath, Proposal: document})
		}
	}
	sort.Slice(pending, func(left, right int) bool {
		return pending[left].Proposal.DistilledAt.Before(pending[right].Proposal.DistilledAt)
	})
	return pending, nil
}

// isProposal says whether an entry of a proposals folder is a proposal: a
// folder holding proposal.yaml, or a YAML file from before folders.
func isProposal(folder string, entry fs.DirEntry) bool {
	if !entry.IsDir() {
		return strings.HasSuffix(entry.Name(), ".yaml")
	}
	_, err := os.Stat(filepath.Join(folder, entry.Name(), proposal.IndexFile))
	return err == nil
}

// Read reads one proposal, a folder or an older file.
func (Service) Read(proposalPath string) (proposal.Proposal, error) {
	return proposal.Load(proposalPath)
}

// SaveChoices writes the page's choices into the pending proposal folder
// at proposalPath (P4.9), each candidate's file rewritten with them; a
// comment a person added to a candidate's file goes, its fields and text
// stay. A proposal of before folders, or one proposed, is refused.
func (Service) SaveChoices(proposalPath string, choices []proposal.Choice) error {
	info, err := os.Stat(proposalPath)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return refusal.New(proposalPath + " is a proposal of before folders; edit its file, then rein propose")
	}
	document, err := proposal.Load(proposalPath)
	if err != nil {
		return err
	}
	if document.Status != proposal.StatusPending {
		return refusal.New(proposalPath + " was proposed already; distill again for a new one")
	}
	err = document.Choose(choices)
	if err != nil {
		return err
	}
	return document.WriteFolder(proposalPath)
}

// MoveToHistory writes the proposed document under the organisation's
// history folder and removes the pending one.
func (service Service) MoveToHistory(pendingPath string, document proposal.Proposal) (string, error) {
	historyPath := filepath.Join(service.Folder(), document.Organization, proposal.HistoryName(document.ID, document.ProposedAt))
	err := document.WriteFolder(historyPath)
	if err != nil {
		return "", err
	}
	err = os.RemoveAll(pendingPath)
	if err != nil {
		return "", err
	}
	return historyPath, nil
}

// History lists the proposed proposals of an organisation, newest first.
func (service Service) History(organizationSlug string) ([]Pending, error) {
	folder := filepath.Join(service.Folder(), organizationSlug)
	entries, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var proposed []Pending
	for index := len(entries) - 1; index >= 0; index-- {
		entry := entries[index]
		if !isProposal(folder, entry) {
			continue
		}
		proposalPath := filepath.Join(folder, entry.Name())
		document, err := proposal.Load(proposalPath)
		if err != nil {
			return nil, err
		}
		proposed = append(proposed, Pending{Path: proposalPath, Proposal: document})
	}
	return proposed, nil
}

// Remove deletes one proposal: the compensation of a failed workflow.
func (Service) Remove(proposalPath string) error {
	if proposalPath == "" {
		return nil
	}
	return os.RemoveAll(proposalPath)
}

// RemoveCloneFolder deletes a clone's .rein/ folder: the end of a restore.
func (Service) RemoveCloneFolder(cloneRoot string) error {
	return os.RemoveAll(filepath.Join(cloneRoot, CloneFolder))
}

// RemoveAll deletes the history and the home's pending proposals: the end
// of a reset.
func (service Service) RemoveAll() error {
	return os.RemoveAll(service.Folder())
}
