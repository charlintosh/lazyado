package models

import (
	"slices"
	"testing"
)

func TestCompletionFor(t *testing.T) {
	pick := PullRequestCheck{Name: "Merge type", State: CheckPick, Required: true}
	running := PullRequestCheck{Name: "Build", State: CheckRunning, Required: true}
	optional := PullRequestCheck{Name: "Sonar", State: CheckPending}
	active := PullRequest{Status: PullRequestActive}
	cases := []struct {
		name   string
		pr     PullRequest
		checks []PullRequestCheck
		want   Completion
	}{
		{"merge type alone is ready", active, []PullRequestCheck{pick, optional}, CompletionReady},
		{"a running build is pending", active, []PullRequestCheck{pick, running}, CompletionPending},
		{"conflicts", PullRequest{Status: PullRequestActive, MergeStatus: "conflicts"}, nil, CompletionConflicts},
		{"draft", PullRequest{Status: PullRequestActive, IsDraft: true}, nil, CompletionDraft},
		{"completed", PullRequest{Status: PullRequestCompleted}, nil, CompletionInactive},
	}
	for _, tc := range cases {
		if got := CompletionFor(tc.pr, tc.checks); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestAllowedMergeStrategiesIntersectsEveryPolicy(t *testing.T) {
	if got := AllowedMergeStrategies(nil); !slices.Equal(got, MergeStrategies) {
		t.Fatalf("no policy allows all: %v", got)
	}
	checks := []PullRequestCheck{
		{State: CheckPick, Strategies: []MergeStrategy{MergeSquash, MergeRebase, MergeNoFastForward}},
		{State: CheckPick, Strategies: []MergeStrategy{MergeRebase, MergeSquash}},
		{State: CheckPassed, Strategies: []MergeStrategy{MergeRebaseMerge}},
	}
	if got := AllowedMergeStrategies(checks); !slices.Equal(got, []MergeStrategy{MergeSquash, MergeRebase}) {
		t.Fatalf("got %v", got)
	}
}

func TestStrategyList(t *testing.T) {
	cases := map[string][]MergeStrategy{
		"none allowed":            nil,
		"Squash":                  {MergeSquash},
		"Merge, Squash or Rebase": {MergeNoFastForward, MergeSquash, MergeRebase},
	}
	for want, in := range cases {
		if got := StrategyList(in); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestOptionalPoliciesNeedAConfigurationToBeIgnored(t *testing.T) {
	checks := []PullRequestCheck{
		{Name: "Sonar", ConfigID: 3},
		{Name: "status only"},
		{Name: "passed", ConfigID: 4, State: CheckPassed},
		{Name: "required", ConfigID: 5, Required: true},
	}
	got := OptionalPolicies(checks)
	if len(got) != 1 || got[0].Name != "Sonar" {
		t.Fatalf("got %+v", got)
	}
}
