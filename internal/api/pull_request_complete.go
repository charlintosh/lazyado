package api

import (
	"errors"
	"fmt"

	"github.com/charlintosh/lazyado/internal/models"
)

const (
	mergeTypeCheckName = "Merge type"
	emptyIdentityID    = "00000000-0000-0000-0000-000000000000"
)

var ErrSourceBranchMoved = errors.New("new commits were pushed to the source branch since it was loaded")

type completionOptions struct {
	MergeStrategy               string `json:"mergeStrategy,omitempty"`
	DeleteSourceBranch          bool   `json:"deleteSourceBranch"`
	TransitionWorkItems         bool   `json:"transitionWorkItems"`
	MergeCommitMessage          string `json:"mergeCommitMessage,omitempty"`
	AutoCompleteIgnoreConfigIDs []int  `json:"autoCompleteIgnoreConfigIds,omitempty"`
}

func newCompletionOptions(o models.CompletionOptions) completionOptions {
	return completionOptions{
		MergeStrategy:               string(o.MergeStrategy),
		DeleteSourceBranch:          o.DeleteSourceBranch,
		TransitionWorkItems:         o.TransitionWorkItems,
		MergeCommitMessage:          o.MergeCommitMessage,
		AutoCompleteIgnoreConfigIDs: o.IgnoreConfigIDs,
	}
}

func (o completionOptions) model() models.CompletionOptions {
	return models.CompletionOptions{
		MergeStrategy:       models.MergeStrategy(o.MergeStrategy),
		DeleteSourceBranch:  o.DeleteSourceBranch,
		TransitionWorkItems: o.TransitionWorkItems,
		MergeCommitMessage:  o.MergeCommitMessage,
		IgnoreConfigIDs:     o.AutoCompleteIgnoreConfigIDs,
	}
}

type idRef struct {
	ID string `json:"id"`
}

func (c *Client) CompletePullRequest(pr models.PullRequest, options models.CompletionOptions) (models.PullRequest, error) {
	current, err := c.GetPullRequest(pr.ID)
	if err != nil {
		return models.PullRequest{}, err
	}
	if pr.LastMergeSourceCommit != "" && current.LastMergeSourceCommit != pr.LastMergeSourceCommit {
		return current, ErrSourceBranchMoved
	}
	payload := struct {
		Status                string            `json:"status"`
		LastMergeSourceCommit commitRef         `json:"lastMergeSourceCommit"`
		CompletionOptions     completionOptions `json:"completionOptions"`
	}{
		Status:                string(models.PullRequestCompleted),
		LastMergeSourceCommit: commitRef{CommitID: current.LastMergeSourceCommit},
		CompletionOptions:     newCompletionOptions(options),
	}
	var reply pullRequestResponse
	if err := c.exchangeJSON("PATCH", pullRequestPath(pr.RepositoryID, pr.ID), payload, &reply); err != nil {
		return models.PullRequest{}, fmt.Errorf("completing pull request %d: %w", pr.ID, err)
	}
	return c.pullRequest(reply), nil
}

func (c *Client) SetPullRequestAutoComplete(pr models.PullRequest, setBy string, options models.CompletionOptions) error {
	payload := struct {
		AutoCompleteSetBy idRef             `json:"autoCompleteSetBy"`
		CompletionOptions completionOptions `json:"completionOptions"`
	}{AutoCompleteSetBy: idRef{ID: setBy}, CompletionOptions: newCompletionOptions(options)}
	if err := c.sendJSON("PATCH", pullRequestPath(pr.RepositoryID, pr.ID), payload); err != nil {
		return fmt.Errorf("setting auto-complete: %w", err)
	}
	return nil
}

func (c *Client) CancelPullRequestAutoComplete(pr models.PullRequest) error {
	payload := struct {
		AutoCompleteSetBy idRef `json:"autoCompleteSetBy"`
	}{AutoCompleteSetBy: idRef{ID: emptyIdentityID}}
	if err := c.sendJSON("PATCH", pullRequestPath(pr.RepositoryID, pr.ID), payload); err != nil {
		return fmt.Errorf("cancelling auto-complete: %w", err)
	}
	return nil
}

func (c *Client) PublishPullRequest(pr models.PullRequest) error {
	payload := struct {
		IsDraft bool `json:"isDraft"`
	}{IsDraft: false}
	if err := c.sendJSON("PATCH", pullRequestPath(pr.RepositoryID, pr.ID), payload); err != nil {
		return fmt.Errorf("publishing pull request %d: %w", pr.ID, err)
	}
	return nil
}
