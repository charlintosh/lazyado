package api

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/charlintosh/lazyado/internal/models"
)

func checksFrom(t *testing.T, evaluations string) []models.PullRequestCheck {
	t.Helper()
	var seen []recorded
	c := clientRouting(t, map[string]string{"/policy/evaluations": evaluations}, &seen)
	checks, err := c.GetPullRequestChecks(models.PullRequest{ID: 7, ProjectID: "p1", RepositoryID: "r1"})
	if err != nil {
		t.Fatal(err)
	}
	return checks
}

func TestMergeStrategyPolicyIsPickedAtCompletionNotBlocking(t *testing.T) {
	checks := checksFrom(t, `{"value":[`+
		`{"status":"queued","configuration":{"id":11,"isBlocking":true,"isEnabled":true,"type":{"id":"fa4e907d-c16b-4a4c-9dfa-4916e5d171ab","displayName":"Require a merge strategy"},"settings":{"allowSquash":true,"allowRebase":true}}},`+
		`{"status":"approved","configuration":{"id":12,"isBlocking":true,"isEnabled":true,"type":{"displayName":"Build"},"settings":{"displayName":"ci"}}}]}`)
	if len(checks) != 2 {
		t.Fatalf("got %+v", checks)
	}
	pick := checks[0]
	if pick.State != models.CheckPick || pick.Name != "Merge type" || !slices.Equal(pick.Strategies, []models.MergeStrategy{models.MergeSquash, models.MergeRebase}) {
		t.Fatalf("got %+v", pick)
	}
	if pick.Detail != "at completion: Squash or Rebase" {
		t.Fatalf("detail %q", pick.Detail)
	}
	if n := models.BlockingChecks(checks); n != 0 {
		t.Fatalf("the merge strategy policy must not block: %d blocking", n)
	}
	if !models.ChecksSettled(checks) {
		t.Fatal("a policy picked at completion must not keep the checks revalidating")
	}
}

func TestMergeStrategySettings(t *testing.T) {
	yes, no := true, false
	cases := []struct {
		name     string
		settings mergeStrategySettings
		want     []models.MergeStrategy
	}{
		{"all four", mergeStrategySettings{AllowNoFastForward: true, AllowSquash: true, AllowRebase: true, AllowRebaseMerge: true}, models.MergeStrategies},
		{"semi-linear only", mergeStrategySettings{AllowRebaseMerge: true}, []models.MergeStrategy{models.MergeRebaseMerge}},
		{"legacy squash", mergeStrategySettings{UseSquashMerge: &yes}, []models.MergeStrategy{models.MergeSquash}},
		{"legacy basic merge", mergeStrategySettings{UseSquashMerge: &no}, []models.MergeStrategy{models.MergeNoFastForward}},
		{"nothing set", mergeStrategySettings{}, models.MergeStrategies},
	}
	for _, tc := range cases {
		if got := tc.settings.strategies(); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestMergeStrategyPolicyPassesOnceCompleted(t *testing.T) {
	checks := checksFrom(t, `{"value":[{"status":"approved","configuration":{"isBlocking":true,"isEnabled":true,"type":{"id":"fa4e907d-c16b-4a4c-9dfa-4916e5d171ab"},"settings":{"allowSquash":true}}}]}`)
	if len(checks) != 1 || checks[0].State != models.CheckPassed || checks[0].Detail != "" {
		t.Fatalf("got %+v", checks)
	}
}

func TestMinimumReviewersSaysWhenTheAuthorsVoteDoesNotCount(t *testing.T) {
	checks := checksFrom(t, `{"value":[`+
		`{"status":"queued","configuration":{"isBlocking":true,"isEnabled":true,"type":{"id":"fa4e907d-c16b-4a4c-9dfa-4906e5d171dd","displayName":"Minimum number of reviewers"},"settings":{"minimumApproverCount":1,"creatorVoteCounts":false}}}]}`)
	if !checks[0].AuthorVoteIgnored || checks[0].Detail != "1 required, the author's vote doesn't count" {
		t.Fatalf("got %+v", checks[0])
	}
	counted := checksFrom(t, `{"value":[`+
		`{"status":"queued","configuration":{"isBlocking":true,"isEnabled":true,"type":{"id":"fa4e907d-c16b-4a4c-9dfa-4906e5d171dd","displayName":"Minimum number of reviewers"},"settings":{"minimumApproverCount":1,"creatorVoteCounts":true}}}]}`)
	if counted[0].AuthorVoteIgnored || counted[0].Detail != "1 required" {
		t.Fatalf("got %+v", counted[0])
	}
}

const loadedPullRequest = `{"pullRequestId":7,"status":"active","lastMergeSourceCommit":{"commitId":"abc123"},"repository":{"id":"r1","name":"web"}}`

func TestCompletePullRequestSendsTheLoadedCommitAndOptions(t *testing.T) {
	var seen []recorded
	c := clientRouting(t, map[string]string{"/pullrequests/7": loadedPullRequest, "/pullRequests/7": loadedPullRequest}, &seen)
	pr := models.PullRequest{ID: 7, RepositoryID: "r1", LastMergeSourceCommit: "abc123"}
	options := models.CompletionOptions{MergeStrategy: models.MergeSquash, DeleteSourceBranch: true, TransitionWorkItems: true}
	if _, err := c.CompletePullRequest(pr, options); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[1].method != "PATCH" || !strings.Contains(seen[1].url, "/git/repositories/r1/pullRequests/7?api-version=7.1") {
		t.Fatalf("requests %+v", seen)
	}
	for _, want := range []string{`"status":"completed"`, `"lastMergeSourceCommit":{"commitId":"abc123"}`, `"mergeStrategy":"squash"`, `"deleteSourceBranch":true`, `"transitionWorkItems":true`} {
		if !strings.Contains(seen[1].body, want) {
			t.Errorf("body %s lacks %s", seen[1].body, want)
		}
	}
	if strings.Contains(seen[1].body, "mergeCommitMessage") {
		t.Errorf("an unchanged message must be left to Azure DevOps: %s", seen[1].body)
	}
}

func TestCompletePullRequestRefusesAMovedSourceBranch(t *testing.T) {
	var seen []recorded
	c := clientRouting(t, map[string]string{"/pullrequests/7": loadedPullRequest}, &seen)
	pr := models.PullRequest{ID: 7, RepositoryID: "r1", LastMergeSourceCommit: "old999"}
	current, err := c.CompletePullRequest(pr, models.CompletionOptions{MergeStrategy: models.MergeSquash})
	if !errors.Is(err, ErrSourceBranchMoved) {
		t.Fatalf("got %v", err)
	}
	if current.LastMergeSourceCommit != "abc123" || len(seen) != 1 {
		t.Fatalf("must only reload: %+v %+v", current, seen)
	}
}

func TestAutoCompleteAndPublishBodies(t *testing.T) {
	var seen []recorded
	c := clientRouting(t, nil, &seen)
	pr := models.PullRequest{ID: 7, RepositoryID: "r1"}
	options := models.CompletionOptions{MergeStrategy: models.MergeRebase, IgnoreConfigIDs: []int{5}}
	if err := c.SetPullRequestAutoComplete(pr, "me-id", options); err != nil {
		t.Fatal(err)
	}
	if err := c.CancelPullRequestAutoComplete(pr); err != nil {
		t.Fatal(err)
	}
	if err := c.PublishPullRequest(pr); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`{"autoCompleteSetBy":{"id":"me-id"},"completionOptions":{"mergeStrategy":"rebase","deleteSourceBranch":false,"transitionWorkItems":false,"autoCompleteIgnoreConfigIds":[5]}}`,
		`{"autoCompleteSetBy":{"id":"00000000-0000-0000-0000-000000000000"}}`,
		`{"isDraft":false}`,
	}
	for i, w := range want {
		if seen[i].method != "PATCH" || seen[i].body != w {
			t.Errorf("request %d: %s %s, want %s", i, seen[i].method, seen[i].body, w)
		}
	}
}

func TestPullRequestReadsAutoCompleteAndCompletionOptions(t *testing.T) {
	var seen []recorded
	reply := `{"pullRequestId":7,"status":"active","autoCompleteSetBy":{"id":"u1","displayName":"Dana Example"},` +
		`"completionOptions":{"mergeStrategy":"squash","deleteSourceBranch":true},"lastMergeSourceCommit":{"commitId":"abc123"},"repository":{"id":"r1","name":"web"}}`
	c := clientRouting(t, map[string]string{"/pullrequests/7": reply}, &seen)
	pr, err := c.GetPullRequest(7)
	if err != nil {
		t.Fatal(err)
	}
	if !pr.AutoComplete() || pr.AutoCompleteSetBy.DisplayName != "Dana Example" || pr.CompletionOptions.MergeStrategy != models.MergeSquash ||
		!pr.CompletionOptions.DeleteSourceBranch || pr.LastMergeSourceCommit != "abc123" {
		t.Fatalf("got %+v", pr)
	}
}
