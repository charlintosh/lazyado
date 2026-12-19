package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charlintosh/lazyado/internal/components/modals"
	"github.com/charlintosh/lazyado/internal/components/panels"
	"github.com/charlintosh/lazyado/internal/models"
	"github.com/charmbracelet/x/ansi"
)

func readyChecks() []models.PullRequestCheck {
	return []models.PullRequestCheck{
		{Name: "Build: storefront-ci", State: models.CheckPassed, Required: true},
		{Name: "Merge type", Detail: "at completion: Squash or Rebase", State: models.CheckPick, Required: true,
			Strategies: []models.MergeStrategy{models.MergeSquash, models.MergeRebase}},
	}
}

func openReadyHub(t *testing.T) App {
	t.Helper()
	a := openPullRequestHub(t, 160, 45)
	return feed(t, a, checksLoadedMsg{id: a.pr.checksFor, checks: readyChecks()})
}

func TestCompleteFromTheListSendsTheChosenOptionsAndRemembersThem(t *testing.T) {
	a := openReadyHub(t)
	a, _ = step(t, a, press("m"))
	form := topModal[modals.CompleteForm](t, a)
	if out := ansi.Strip(form.View()); !strings.Contains(out, "Complete pull request") || !strings.Contains(out, "Semi-linear merge · not allowed") {
		t.Fatalf("dialog:\n%s", out)
	}
	assertFits(t, a.render(), 160, 45)
	a, _ = step(t, a, special(tea.KeyDown))
	a, msgs := step(t, a, special(tea.KeyEnter))
	request, ok := find[modals.PullRequestCompleteRequestMsg](msgs)
	if !ok || request.Auto || request.PullRequest.ID != 4821 || request.Options.MergeStrategy != models.MergeRebase {
		t.Fatalf("got %+v", request)
	}
	a = feed(t, a, request)
	if a.modals.open() || !a.loading {
		t.Fatal("completing must close the dialog and start working")
	}
	if pref := a.pr.mergePrefs["repo-1"]; pref.Strategy != string(models.MergeRebase) || !pref.TransitionWorkItems {
		t.Fatalf("the choice must be remembered per repository: %+v", a.pr.mergePrefs)
	}
	a, _ = step(t, a, press("m"))
	a, msgs = step(t, topModalApp(t, a), special(tea.KeyEnter))
	if again, _ := find[modals.PullRequestCompleteRequestMsg](msgs); again.Options.MergeStrategy != models.MergeRebase {
		t.Fatalf("the remembered strategy must be preselected: %+v", again)
	}
}

func topModalApp(t *testing.T, a App) App {
	t.Helper()
	topModal[modals.CompleteForm](t, a)
	return a
}

func TestCompleteWithPendingPoliciesOffersAutoComplete(t *testing.T) {
	a := openPullRequestHub(t, 160, 45)
	a, _ = step(t, a, press("m"))
	form := topModal[modals.CompleteForm](t, a)
	out := ansi.Strip(form.View())
	for _, want := range []string{"Set auto-complete", "Minimum number of reviewers"} {
		if !strings.Contains(out, want) {
			t.Fatalf("dialog lacks %q:\n%s", want, out)
		}
	}
	_, msgs := step(t, a, special(tea.KeyEnter))
	if request, ok := find[modals.PullRequestCompleteRequestMsg](msgs); !ok || !request.Auto {
		t.Fatalf("got %+v", request)
	}
}

func TestCompleteADraftOffersToPublishIt(t *testing.T) {
	a := openPullRequestHub(t, 160, 45)
	a = feed(t, a, press("j"), press("j"))
	a = feed(t, a, checksLoadedMsg{id: a.pr.checksFor, checks: readyChecks()})
	a, _ = step(t, a, press("m"))
	confirm := topModal[modals.ConfirmModal](t, a)
	if !strings.Contains(ansi.Strip(confirm.View()), "Publish draft") {
		t.Fatalf("dialog:\n%s", ansi.Strip(confirm.View()))
	}
	_, msgs := step(t, a, press("y"))
	if publish, ok := find[modals.PullRequestPublishRequestMsg](msgs); !ok || publish.PullRequest.ID != 4809 {
		t.Fatalf("got %+v", publish)
	}
}

func TestCompleteWaitsForPolicies(t *testing.T) {
	a := openPullRequestHub(t, 160, 45)
	a.pr.checksLoaded = false
	a, _ = step(t, a, press("m"))
	if a.modals.open() || !a.notification.IsVisible() {
		t.Fatal("completing before the policies load must explain itself")
	}
}

func TestReviewSaysHowToCompleteAndShowsAutoComplete(t *testing.T) {
	a := openReview(t, 160, 45)
	a = feed(t, a, checksLoadedMsg{id: 4821, checks: readyChecks()})
	out := ansi.Strip(a.render())
	for _, want := range []string{"READY press m to complete", "PICK  Merge type", "at completion: Squash or Rebase", "m complete"} {
		if !strings.Contains(out, want) {
			t.Errorf("review is missing %q", want)
		}
	}
	pr := *a.pr.view.PullRequest()
	pr.AutoCompleteSetBy = models.Identity{ID: "me-id", DisplayName: "Dana Reyes"}
	pr.CompletionOptions = models.CompletionOptions{MergeStrategy: models.MergeSquash}
	a = feed(t, a, pullRequestLoadedMsg{pr: pr})
	if !strings.Contains(ansi.Strip(a.render()), "AUTO") {
		t.Fatal("the header must show auto-complete")
	}
	a, msgs := step(t, a, press("m"))
	complete, ok := find[panels.CompletePullRequestMsg](msgs)
	if !ok {
		t.Fatal("m must ask to complete")
	}
	a = feed(t, a, complete)
	topModal[modals.ChoiceModal](t, a)
	a, _ = step(t, a, special(tea.KeyDown))
	_, msgs = step(t, a, special(tea.KeyEnter))
	if action, _ := find[modals.AutoCompleteActionMsg](msgs); action.Action != modals.AutoCompleteCancel {
		t.Fatalf("got %+v", action)
	}
}

func TestCompletedPullRequestIsAnnounced(t *testing.T) {
	a := openReadyHub(t)
	pr := *a.pr.panel.Selected()
	pr.Status = models.PullRequestCompleted
	a, _ = step(t, a, pullRequestCompletedMsg{pr: pr})
	if a.loading || !a.notification.IsVisible() {
		t.Fatal("completion must stop the spinner and say so")
	}
	if !strings.Contains(ansi.Strip(a.render()), "COMPLETED") {
		t.Fatal("the pull request must show as completed")
	}
}

func TestMovedSourceBranchReloadsInsteadOfCompleting(t *testing.T) {
	a := openReadyHub(t)
	pr := *a.pr.panel.Selected()
	pr.LastMergeSourceCommit = "new"
	a, _ = step(t, a, sourceBranchMovedMsg{pr: pr})
	if a.loading || !a.notification.IsVisible() || a.modals.open() {
		t.Fatal("a moved branch must be explained, with the policies reloading")
	}
}
