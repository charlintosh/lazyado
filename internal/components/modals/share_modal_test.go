package modals

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charlintosh/lazyado/internal/models"
	"github.com/charlintosh/lazyado/internal/share"
	"github.com/charmbracelet/x/ansi"
)

const shareURL = "https://dev.azure.com/contoso/Storefront/_workitems/edit/1043"

func shareTarget() share.Target {
	return share.WorkItem(models.WorkItem{ID: 1043, Title: "Guest checkout", Type: models.WorkItemTypePBI, WebURL: shareURL})
}

func copied(t *testing.T, msg tea.Msg) CopyRequestMsg {
	t.Helper()
	c, ok := msg.(CopyRequestMsg)
	if !ok {
		t.Fatalf("got %#v, want a copy request", msg)
	}
	return c
}

func TestShareModalListsEveryFormatWithItsLetter(t *testing.T) {
	out := ansi.Strip(NewShareModal(testEnv(), shareTarget()).View())
	for _, want := range []string{"Share", "Product Backlog Item 1043 · Guest checkout", "u  Link", "i  ID", "h  Mention", "g  GitHub commit link", "m  Markdown link", "t  Title and link", "#1043", "AB#1043"} {
		if !strings.Contains(out, want) {
			t.Errorf("share menu is missing %q:\n%s", want, out)
		}
	}
}

func TestShareModalLettersCopyTheirFormat(t *testing.T) {
	cases := map[rune]string{
		'u': shareURL,
		'i': "1043",
		'h': "#1043",
		'g': "AB#1043",
		'm': "[1043 Guest checkout](" + shareURL + ")",
		'Y': shareURL,
	}
	for letter, want := range cases {
		_, msg := keyPress(NewShareModal(testEnv(), shareTarget()), letter, 0)
		if c := copied(t, msg); c.Text != want {
			t.Errorf("%c copied %q, want %q", letter, c.Text, want)
		}
	}
}

func TestShareModalLetterForAMissingFormatDoesNothing(t *testing.T) {
	_, msg := keyPress(NewShareModal(testEnv(), shareTarget()), 'p', 0)
	if msg != nil {
		t.Fatalf("a work item has no permalink, got %#v", msg)
	}
}

func TestShareModalEnterCopiesTheHighlightedFormat(t *testing.T) {
	var m Modal = NewShareModal(testEnv(), shareTarget())
	m, _ = keyPress(m, tea.KeyDown, 0)
	_, msg := keyPress(m, tea.KeyEnter, 0)
	c := copied(t, msg)
	if c.Text != "1043" || c.Notice != "ID copied for work item 1043" {
		t.Fatalf("got %+v", c)
	}
}

func TestShareModalOpensTheLinkInTheBrowser(t *testing.T) {
	_, msg := keyPress(NewShareModal(testEnv(), shareTarget()), 'o', 0)
	open, ok := msg.(OpenURLRequestMsg)
	if !ok || open.URL != shareURL {
		t.Fatalf("got %#v", msg)
	}
}

func TestShareModalPreviewsMultiLineSnippets(t *testing.T) {
	code := share.Code{RepoURL: "https://dev.azure.com/contoso/Storefront/_git/api", RepoName: "api", Path: "/a.go", Version: models.BranchVersion("main")}
	target := share.FileLines(code, share.Lines{From: 1, To: 2, Code: []string{"package a", "var x = 1"}})
	out := ansi.Strip(NewShareModal(testEnv(), target).View())
	if !strings.Contains(out, "```go … (5 lines)") {
		t.Fatalf("the snippet must preview its first line and size:\n%s", out)
	}
}

func TestShareModalContentLettersCopyTheField(t *testing.T) {
	item := models.WorkItem{
		ID: 1060, Title: "Address form", Type: models.WorkItemTypeBug, WebURL: shareURL,
		Description: "Apartment number is lost", ReproSteps: "1. Open checkout", AcceptanceCriteria: "- Keep it",
	}
	cases := map[rune]string{'b': "Apartment number is lost", 's': "1. Open checkout", 'a': "- Keep it"}
	for letter, want := range cases {
		_, msg := keyPress(NewShareModal(testEnv(), share.WorkItem(item)), letter, 0)
		if c := copied(t, msg); c.Text != want {
			t.Errorf("%c copied %q, want %q", letter, c.Text, want)
		}
	}
	out := ansi.Strip(NewShareModal(testEnv(), share.WorkItem(item)).View())
	for _, want := range []string{"b  Description", "s  Steps to reproduce", "a  Acceptance criteria"} {
		if !strings.Contains(out, want) {
			t.Errorf("share menu is missing %q:\n%s", want, out)
		}
	}
}

func TestShareModalQuotesAComment(t *testing.T) {
	target := share.Comment(models.WorkItem{ID: 1060, WebURL: shareURL}, models.Comment{Format: "markdown", Text: "Looks right", CreatedBy: "Ben Okafor"})
	_, msg := keyPress(NewShareModal(testEnv(), target), 'q', 0)
	if c := copied(t, msg); !strings.HasPrefix(c.Text, "> **Ben Okafor**") || !strings.HasSuffix(c.Text, "> Looks right") {
		t.Errorf("q copied %q", c.Text)
	}
	if _, msg := keyPress(NewShareModal(testEnv(), target), 'Y', 0); copied(t, msg).Text != shareURL {
		t.Error("Y must still copy the work item link")
	}
}

func TestShareModalGroupsOnlyShowWhenTheyHaveRows(t *testing.T) {
	if out := ansi.Strip(NewShareModal(testEnv(), shareTarget()).View()); strings.Contains(out, "Content ─") {
		t.Fatalf("a work item without text must not show the Content group:\n%s", out)
	}
	item := models.WorkItem{ID: 1060, Title: "Address form", Type: models.WorkItemTypeBug, WebURL: shareURL, Description: "Lost"}
	out := ansi.Strip(NewShareModal(testEnv(), share.WorkItem(item)).View())
	if !strings.Contains(out, "Content ─") || strings.Index(out, "t  Title and link") > strings.Index(out, "Content ─") {
		t.Fatalf("the description must sit under a Content heading after the links:\n%s", out)
	}
	comment := share.Comment(item, models.Comment{Format: "markdown", Text: "Looks right", CreatedBy: "Ben Okafor"})
	out = ansi.Strip(NewShareModal(testEnv(), comment).View())
	if !strings.Contains(out, "Comment ─") || !strings.Contains(out, "Bug 1060 ─") {
		t.Fatalf("a comment's menu must group the comment and its work item:\n%s", out)
	}
}

func TestShareModalCursorSkipsGroupHeadings(t *testing.T) {
	item := models.WorkItem{ID: 1060, Title: "Address form", Type: models.WorkItemTypeBug, WebURL: shareURL, Description: "Lost"}
	var m Modal = NewShareModal(testEnv(), share.WorkItem(item))
	for range 6 {
		m, _ = keyPress(m, tea.KeyDown, 0)
	}
	_, msg := keyPress(m, tea.KeyEnter, 0)
	if c := copied(t, msg); c.Text != "Lost" {
		t.Fatalf("the row after the links must be the description, got %+v", c)
	}
}
