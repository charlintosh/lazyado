package modals

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charlintosh/lazyado/internal/models"
	"github.com/charmbracelet/x/ansi"
)

func completeSpec() CompleteSpec {
	return CompleteSpec{
		PullRequest: models.PullRequest{ID: 4826, Title: "Guest checkout", SourceBranch: "feature/guest", TargetBranch: "main", Status: models.PullRequestActive},
		Allowed:     []models.MergeStrategy{models.MergeSquash, models.MergeRebase},
		Defaults:    models.CompletionOptions{TransitionWorkItems: true},
	}
}

func completeRequest(t *testing.T, msg tea.Msg) PullRequestCompleteRequestMsg {
	t.Helper()
	req, ok := msg.(PullRequestCompleteRequestMsg)
	if !ok {
		t.Fatalf("got %#v, want a complete request", msg)
	}
	return req
}

func TestCompleteFormStartsOnTheFirstAllowedStrategy(t *testing.T) {
	var m Modal = NewCompleteForm(testEnv(), completeSpec())
	_, msg := keyPress(m, tea.KeyEnter, 0)
	req := completeRequest(t, msg)
	o := req.Options
	if req.Auto || o.MergeStrategy != models.MergeSquash || o.DeleteSourceBranch || !o.TransitionWorkItems || o.MergeCommitMessage != "" {
		t.Fatalf("got %+v", req)
	}
}

func TestCompleteFormSkipsStrategiesThePolicyDisallows(t *testing.T) {
	var m Modal = NewCompleteForm(testEnv(), completeSpec())
	m, _ = keyPress(m, tea.KeyDown, 0)
	m, _ = keyPress(m, tea.KeyDown, 0)
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Merge (no fast-forward) · not allowed by branch policy") {
		t.Fatalf("disallowed strategies must be shown as such:\n%s", view)
	}
	if !strings.Contains(view, "no merge commit") {
		t.Fatalf("rebase has no merge commit to write:\n%s", view)
	}
	_, msg := keyPress(m, tea.KeyEnter, 0)
	if got := completeRequest(t, msg).Options.MergeStrategy; got != models.MergeRebase {
		t.Fatalf("got %s, want rebase (semi-linear is not allowed)", got)
	}
}

func TestCompleteFormTogglesAndSendsAnEditedMessage(t *testing.T) {
	var m Modal = NewCompleteForm(testEnv(), completeSpec())
	m, _ = keyPress(m, tea.KeyTab, 0)
	m = typeInto(m, " ")
	m, _ = keyPress(m, tea.KeyTab, 0)
	m = typeInto(m, " extra")
	_, msg := keyPress(m, 's', tea.ModCtrl)
	o := completeRequest(t, msg).Options
	if !o.DeleteSourceBranch || !strings.HasPrefix(o.MergeCommitMessage, "Merged PR 4826: Guest checkout") || !strings.HasSuffix(o.MergeCommitMessage, "extra") {
		t.Fatalf("got %+v", o)
	}
}

func TestAutoCompleteFormListsPendingAndIgnoresUncheckedOptionalPolicies(t *testing.T) {
	spec := completeSpec()
	spec.Auto = true
	spec.Pending = []models.PullRequestCheck{{Name: "Build: ci", State: models.CheckRunning, Required: true}}
	spec.Optional = []models.PullRequestCheck{{Name: "SonarCloud/quality gate", ConfigID: 31}, {Name: "Docs", ConfigID: 32}}
	var m Modal = NewCompleteForm(testEnv(), spec)
	view := ansi.Strip(m.View())
	for _, want := range []string{"Set auto-complete", "RUN   Build: ci", "Also wait for"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view lacks %q:\n%s", want, view)
		}
	}
	m, _ = keyPress(m, tea.KeyTab, 0)
	m = typeInto(m, " ")
	_, msg := keyPress(m, tea.KeyEnter, 0)
	req := completeRequest(t, msg)
	if !req.Auto || !slices.Equal(req.Options.IgnoreConfigIDs, []int{32}) {
		t.Fatalf("got %+v", req)
	}
}

func TestCompleteFormWithNoAllowedStrategyCannotSubmit(t *testing.T) {
	spec := completeSpec()
	spec.Allowed = nil
	var m Modal = NewCompleteForm(testEnv(), spec)
	if _, msg := keyPress(m, tea.KeyEnter, 0); msg != nil {
		t.Fatalf("got %#v", msg)
	}
}
