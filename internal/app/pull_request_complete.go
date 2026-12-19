package ui

import (
	"errors"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charlintosh/lazyado/internal/api"
	"github.com/charlintosh/lazyado/internal/components/modals"
	"github.com/charlintosh/lazyado/internal/config"
	"github.com/charlintosh/lazyado/internal/models"
)

const (
	completionPolls     = 8
	completionPollDelay = 1500 * time.Millisecond
)

var failedMergeStatuses = []string{"conflicts", "failure", "rejectedByPolicy"}

type pullRequestCompletedMsg struct {
	pr models.PullRequest
}

type sourceBranchMovedMsg struct {
	pr models.PullRequest
}

func mergeFailed(pr models.PullRequest) bool {
	for _, s := range failedMergeStatuses {
		if strings.EqualFold(pr.MergeStatus, s) {
			return true
		}
	}
	return false
}

func completeCmd(client *api.Client, pr models.PullRequest, options models.CompletionOptions) tea.Cmd {
	return func() tea.Msg {
		done, err := client.CompletePullRequest(pr, options)
		if errors.Is(err, api.ErrSourceBranchMoved) {
			return sourceBranchMovedMsg{pr: done}
		}
		if err != nil {
			return errMsg{err: err}
		}
		for i := 0; i < completionPolls && done.Status == models.PullRequestActive && !mergeFailed(done); i++ {
			time.Sleep(completionPollDelay)
			if next, err := client.GetPullRequest(pr.ID); err == nil {
				done = next
			}
		}
		return pullRequestCompletedMsg{pr: done}
	}
}

func (a *App) openComplete(pr models.PullRequest, checks []models.PullRequestCheck, loaded bool) tea.Cmd {
	if !loaded {
		return a.info("Policies are still loading. Try again in a moment.")
	}
	completion := models.CompletionFor(pr, checks)
	switch completion {
	case models.CompletionInactive:
		return a.info("Only active pull requests can be completed.")
	case models.CompletionDraft:
		return a.openModal(modals.NewPublishDraftModal(a.env(), pr))
	case models.CompletionConflicts:
		return a.info(fmt.Sprintf("!%d conflicts with %s. Resolve the conflicts, push, and try again.", pr.ID, pr.TargetBranch))
	}
	ready := completion == models.CompletionReady
	if pr.AutoComplete() {
		a.pr.completeChecks = checks
		return a.openModal(modals.NewAutoCompleteMenu(a.env(), pr, ready))
	}
	if !ready && a.me.ID == "" {
		return a.info("Required policies are still pending, and auto-complete needs your Azure DevOps identity, which the PAT didn't confirm. Press " +
			a.keys.Refresh.Help().Key + " to retry.")
	}
	return a.openCompleteForm(pr, checks, !ready)
}

func (a *App) openCompleteForm(pr models.PullRequest, checks []models.PullRequestCheck, auto bool) tea.Cmd {
	return a.openModal(modals.NewCompleteForm(a.env(), modals.CompleteSpec{
		PullRequest: pr,
		Auto:        auto,
		Allowed:     models.AllowedMergeStrategies(checks),
		Pending:     models.PendingChecks(checks),
		Optional:    models.OptionalPolicies(checks),
		Defaults:    a.completionDefaults(pr),
	}))
}

func (a *App) completionDefaults(pr models.PullRequest) models.CompletionOptions {
	if pr.AutoComplete() && pr.CompletionOptions.MergeStrategy != "" {
		return pr.CompletionOptions
	}
	pref, ok := a.pr.mergePrefs[pr.RepositoryID]
	if !ok {
		return models.CompletionOptions{TransitionWorkItems: true}
	}
	return models.CompletionOptions{
		MergeStrategy:       models.MergeStrategy(pref.Strategy),
		DeleteSourceBranch:  pref.DeleteSourceBranch,
		TransitionWorkItems: pref.TransitionWorkItems,
	}
}

func (a *App) rememberMergeOptions(repositoryID string, o models.CompletionOptions) tea.Cmd {
	prefs := make(map[string]config.MergePreference, len(a.pr.mergePrefs)+1)
	for k, v := range a.pr.mergePrefs {
		prefs[k] = v
	}
	prefs[repositoryID] = config.MergePreference{
		Strategy:            string(o.MergeStrategy),
		DeleteSourceBranch:  o.DeleteSourceBranch,
		TransitionWorkItems: o.TransitionWorkItems,
	}
	a.pr.mergePrefs = prefs
	return saveFiltersCmd(a.savedState())
}

func (a App) handleCompletionResult(msg tea.Msg) (App, tea.Cmd) {
	c := a.client
	switch msg := msg.(type) {
	case modals.PullRequestCompleteRequestMsg:
		a.closeModal()
		pr, options := msg.PullRequest, msg.Options
		save := a.rememberMergeOptions(pr.RepositoryID, options)
		if !msg.Auto {
			return a, tea.Batch(save, a.info(fmt.Sprintf("Completing !%d with %s…", pr.ID, strings.ToLower(options.MergeStrategy.Short()))), a.mutate(completeCmd(c, pr, options)))
		}
		me := a.me.ID
		notice := fmt.Sprintf("Auto-complete set: !%d completes when its required policies pass", pr.ID)
		return a, tea.Batch(save, a.mutate(reviewCmd(pr, notice, func() error {
			return c.SetPullRequestAutoComplete(pr, me, options)
		})))
	case modals.PullRequestPublishRequestMsg:
		a.closeModal()
		pr := msg.PullRequest
		return a, a.mutate(reviewCmd(pr, fmt.Sprintf("Published !%d", pr.ID), func() error {
			return c.PublishPullRequest(pr)
		}))
	case modals.AutoCompleteActionMsg:
		a.closeModal()
		pr, checks := msg.PullRequest, a.pr.completeChecks
		switch msg.Action {
		case modals.AutoCompleteCancel:
			return a, a.mutate(reviewCmd(pr, "Auto-complete cancelled", func() error {
				return c.CancelPullRequestAutoComplete(pr)
			}))
		case modals.AutoCompleteNow:
			return a, a.openCompleteForm(pr, checks, false)
		}
		return a, a.openCompleteForm(pr, checks, true)
	case sourceBranchMovedMsg:
		a.loading = false
		a.replacePullRequest(msg.pr)
		return a, tea.Batch(
			a.info(fmt.Sprintf("New commits were pushed to %s since you opened !%d. Policies were reloaded: review them and press %s again.",
				msg.pr.SourceBranch, msg.pr.ID, a.keys.Complete.Help().Key)),
			loadChecksCmd(c, msg.pr),
		)
	case pullRequestCompletedMsg:
		a.loading = false
		a.pr.lists.Clear()
		pr := msg.pr
		a.replacePullRequest(pr)
		refresh := tea.Batch(a.fetchPullRequests(true), loadChecksCmd(c, pr))
		switch {
		case pr.Status == models.PullRequestCompleted:
			return a, tea.Batch(a.notify(fmt.Sprintf("Completed !%d into %s", pr.ID, pr.TargetBranch)), refresh)
		case mergeFailed(pr):
			err := fmt.Errorf("Azure DevOps couldn't complete !%d: the merge reported %q. Check it in the browser", pr.ID, pr.MergeStatus)
			return a, tea.Batch(a.openModal(modals.NewErrorModal(a.env(), err)), refresh)
		}
		return a, tea.Batch(a.info(fmt.Sprintf("!%d is still completing on the server. Press %s to check again.", pr.ID, a.keys.Refresh.Help().Key)), refresh)
	}
	return a, nil
}
