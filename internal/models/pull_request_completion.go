package models

import "strings"

type MergeStrategy string

const (
	MergeNoFastForward MergeStrategy = "noFastForward"
	MergeSquash        MergeStrategy = "squash"
	MergeRebase        MergeStrategy = "rebase"
	MergeRebaseMerge   MergeStrategy = "rebaseMerge"
)

var MergeStrategies = []MergeStrategy{MergeNoFastForward, MergeSquash, MergeRebase, MergeRebaseMerge}

func (s MergeStrategy) Label() string {
	switch s {
	case MergeSquash:
		return "Squash commit"
	case MergeRebase:
		return "Rebase and fast-forward"
	case MergeRebaseMerge:
		return "Semi-linear merge"
	default:
		return "Merge (no fast-forward)"
	}
}

func (s MergeStrategy) Short() string {
	switch s {
	case MergeSquash:
		return "Squash"
	case MergeRebase:
		return "Rebase"
	case MergeRebaseMerge:
		return "Semi-linear"
	default:
		return "Merge"
	}
}

func (s MergeStrategy) HasMergeCommit() bool {
	return s != MergeRebase
}

type CompletionOptions struct {
	MergeStrategy       MergeStrategy
	DeleteSourceBranch  bool
	TransitionWorkItems bool
	MergeCommitMessage  string
	IgnoreConfigIDs     []int
}

type Completion int

const (
	CompletionReady Completion = iota
	CompletionPending
	CompletionConflicts
	CompletionDraft
	CompletionInactive
)

func CompletionFor(pr PullRequest, checks []PullRequestCheck) Completion {
	switch {
	case pr.Status != PullRequestActive:
		return CompletionInactive
	case pr.IsDraft:
		return CompletionDraft
	case pr.HasConflicts():
		return CompletionConflicts
	case BlockingChecks(checks) > 0:
		return CompletionPending
	}
	return CompletionReady
}

func AllowedMergeStrategies(checks []PullRequestCheck) []MergeStrategy {
	allowed := MergeStrategies
	for _, c := range checks {
		if c.State != CheckPick {
			continue
		}
		var keep []MergeStrategy
		for _, s := range allowed {
			if containsStrategy(c.Strategies, s) {
				keep = append(keep, s)
			}
		}
		allowed = keep
	}
	return allowed
}

func containsStrategy(list []MergeStrategy, s MergeStrategy) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func StrategyList(strategies []MergeStrategy) string {
	names := make([]string, len(strategies))
	for i, s := range strategies {
		names[i] = s.Short()
	}
	switch len(names) {
	case 0:
		return "none allowed"
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

func PendingChecks(checks []PullRequestCheck) []PullRequestCheck {
	var out []PullRequestCheck
	for _, c := range checks {
		if c.blocks() {
			out = append(out, c)
		}
	}
	return out
}

func OptionalPolicies(checks []PullRequestCheck) []PullRequestCheck {
	var out []PullRequestCheck
	for _, c := range checks {
		if !c.Required && c.ConfigID > 0 && c.State != CheckPassed && c.State != CheckPick {
			out = append(out, c)
		}
	}
	return out
}

func AuthorVoteIgnored(checks []PullRequestCheck) bool {
	for _, c := range checks {
		if c.AuthorVoteIgnored {
			return true
		}
	}
	return false
}

func (p PullRequest) AutoComplete() bool {
	return p.AutoCompleteSetBy.ID != ""
}
