package models

import (
	"slices"
	"testing"
)

func storyLayout() *BoardLayout {
	return NewBoardLayout("WEF_X_Kanban.Column", "WEF_X_Kanban.Column.Done", []BoardLayoutColumn{
		{Name: "To Do", StateMappings: map[string]string{"User Story": "New", "Bug": "New"}},
		{Name: "Doing", StateMappings: map[string]string{"User Story": "Active", "Bug": "Active"}},
		{Name: "Review", StateMappings: map[string]string{"User Story": "Active", "Bug": "Active"}, IsSplit: true},
		{Name: "Develop", StateMappings: map[string]string{"User Story": "Active"}},
		{Name: "Validate", StateMappings: map[string]string{"User Story": "Resolved", "Bug": "Resolved"}},
		{Name: "Closed", StateMappings: map[string]string{"User Story": "Closed", "Bug": "Closed"}},
	})
}

func TestBoardLayoutPlacesACardInItsBoardColumn(t *testing.T) {
	item := WorkItem{Type: WorkItemTypeStory, State: "Active", BoardColumn: "Develop"}
	if got := storyLayout().ColumnFor(item); got != "Develop" {
		t.Fatalf("column = %q, want Develop", got)
	}
}

func TestBoardLayoutFallsBackToTheFirstColumnOfTheState(t *testing.T) {
	cases := map[string]WorkItem{
		"no board column":      {Type: WorkItemTypeStory, State: "Active"},
		"unknown board column": {Type: WorkItemTypeStory, State: "Active", BoardColumn: "Gone"},
	}
	for name, item := range cases {
		t.Run(name, func(t *testing.T) {
			if got := storyLayout().ColumnFor(item); got != "Doing" {
				t.Fatalf("column = %q, want Doing", got)
			}
		})
	}
}

func TestBoardLayoutKeepsAStateWithoutAColumn(t *testing.T) {
	item := WorkItem{Type: WorkItemTypeStory, State: "Removed", BoardColumn: "Closed"}
	RegisterStateCategories(map[string][]WorkItemStateInfo{"User Story": {{Name: "Removed", Category: "Removed"}}})
	if got := storyLayout().ColumnFor(item); got != "Removed" {
		t.Fatalf("column = %q, want the Removed state so the board hides it", got)
	}
}

func TestBoardLayoutColumnNamesFollowTheBoardAndKeepStrays(t *testing.T) {
	RegisterStateCategories(map[string][]WorkItemStateInfo{"User Story": {{Name: "Removed", Category: "Removed"}}})
	got := storyLayout().ColumnNames([]string{"Develop", "Stray", "Removed"})
	want := []string{"To Do", "Doing", "Review", "Develop", "Validate", "Closed", "Stray"}
	if !slices.Equal(got, want) {
		t.Fatalf("columns = %v, want %v", got, want)
	}
}

func TestBoardLayoutStateForAColumn(t *testing.T) {
	l := storyLayout()
	if state, ok := l.StateFor("Validate", WorkItemTypeStory); !ok || state != "Resolved" {
		t.Fatalf("Validate maps a story to %q (%v), want Resolved", state, ok)
	}
	if _, ok := l.StateFor("Develop", WorkItemTypeBug); ok {
		t.Fatal("Develop has no mapping for bugs, so a bug must not go there")
	}
	if _, ok := l.StateFor("Gone", WorkItemTypeStory); ok {
		t.Fatal("an unknown column must not accept cards")
	}
}

func TestBoardLayoutKnowsWhichTypesItMaps(t *testing.T) {
	l := storyLayout()
	if !l.MapsType(WorkItemTypeStory) || !l.MapsType(WorkItemTypeBug) {
		t.Fatal("stories and bugs are on this board")
	}
	if l.MapsType(WorkItemTypeFeature) {
		t.Fatal("features are not on this board")
	}
}
