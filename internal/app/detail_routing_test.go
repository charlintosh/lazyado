package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charlintosh/lazyado/internal/components/panels"
	"github.com/charlintosh/lazyado/internal/models"
	"github.com/charmbracelet/x/ansi"
)

func TestWorkItemFormNumberKeysFocusItsAreas(t *testing.T) {
	a := openDetailOf(t, 1043)
	a, _ = step(t, a, commentsLoadedMsg{workItemID: 1043, comments: []models.Comment{{ID: 9, Text: "Looks right", CreatedBy: "Ben Okafor"}}})
	a, _ = step(t, a, press("3"))
	if !a.detailView.CommentFocused() {
		t.Fatal("3 must focus Discussion")
	}
	a, _ = step(t, a, press("2"))
	if !a.detailView.RelatedFocused() {
		t.Fatal("2 must focus Related Work")
	}
	a, _ = step(t, a, press("1"))
	if a.detailView.CommentFocused() || a.detailView.RelatedFocused() {
		t.Fatal("1 must focus Details")
	}
	if a.viewMode != ViewDetail {
		t.Fatal("number keys must not leave the form")
	}
}

func TestWorkItemFormOpensRelatedItemsAndGoesBack(t *testing.T) {
	a := openDetailOf(t, 1043)
	a, _ = step(t, a, press("2"))
	a, _ = step(t, a, press("j"))
	a, msgs := step(t, a, special(tea.KeyEnter))
	open, ok := find[panels.OpenRelatedWorkItemMsg](msgs)
	if !ok || open.ID != 1051 {
		t.Fatalf("enter on the first child must open 1051, got %v", msgs)
	}
	a = feed(t, a, open)
	if item := a.detailView.Item(); item == nil || item.ID != 1051 {
		t.Fatalf("the form must show 1051, got %+v", item)
	}
	if out := ansi.Strip(a.render()); !strings.Contains(out, "← PBI 1043") {
		t.Fatalf("the header must say where esc goes back to:\n%s", out)
	}
	a, msgs = step(t, a, special(tea.KeyEscape))
	a = feed(t, a, msgs...)
	if item := a.detailView.Item(); a.viewMode != ViewDetail || item == nil || item.ID != 1043 {
		t.Fatalf("esc must go back to 1043, got %+v in mode %v", item, a.viewMode)
	}
	a, msgs = step(t, a, special(tea.KeyEscape))
	a = feed(t, a, msgs...)
	if a.viewMode != ViewMain {
		t.Fatal("with no trail left, esc must close the form")
	}
}
