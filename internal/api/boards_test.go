package api

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/charlintosh/lazyado/internal/config"
	"github.com/charlintosh/lazyado/internal/models"
)

func teamRoutedClient(routes map[string]string) *Client {
	c := NewClient(&config.Config{Organization: "contoso", Project: "web", Team: "core", PAT: "test-pat-not-real"})
	c.httpClient.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		body, ok := routes[r.URL.Path]
		if !ok {
			return &http.Response{StatusCode: http.StatusNotFound, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"message":"no route"}`))}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	return c
}

func TestBacklogBoardIsTheOneThatMapsRequirements(t *testing.T) {
	c := teamRoutedClient(map[string]string{
		"/contoso/web/core/_apis/work/boards": `{"count":2,"value":[{"id":"b-epics","name":"Epics"},{"id":"b-stories","name":"Stories"}]}`,
		"/contoso/web/core/_apis/work/boards/b-epics": `{"name":"Epics",
			"columns":[{"name":"New","stateMappings":{"Epic":"New"}}],
			"fields":{"columnField":{"referenceName":"WEF_E_Kanban.Column"},"doneField":{"referenceName":"WEF_E_Kanban.Column.Done"}}}`,
		"/contoso/web/core/_apis/work/boards/b-stories": `{"name":"Stories",
			"columns":[
				{"name":"To Do","stateMappings":{"User Story":"New","Bug":"New"}},
				{"name":"Review","stateMappings":{"User Story":"Active","Bug":"Active"},"isSplit":true},
				{"name":"Develop","stateMappings":{"User Story":"Active","Bug":"Active"}}],
			"fields":{"columnField":{"referenceName":"WEF_S_Kanban.Column"},"doneField":{"referenceName":"WEF_S_Kanban.Column.Done"}}}`,
	})
	got, err := c.GetBacklogBoard()
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ColumnField != "WEF_S_Kanban.Column" || got.DoneField != "WEF_S_Kanban.Column.Done" {
		t.Fatalf("board %+v, want the Stories board fields", got)
	}
	if len(got.Columns()) != 3 || got.Columns()[2].Name != "Develop" || !got.Columns()[1].IsSplit || got.Columns()[0].StateMappings["User Story"] != "New" {
		t.Fatalf("columns %+v", got.Columns())
	}
}

func TestBacklogBoardIsNilWhenNoBoardMapsRequirements(t *testing.T) {
	c := teamRoutedClient(map[string]string{
		"/contoso/web/core/_apis/work/boards": `{"count":1,"value":[{"id":"b-epics","name":"Epics"}]}`,
		"/contoso/web/core/_apis/work/boards/b-epics": `{"name":"Epics","columns":[{"name":"New","stateMappings":{"Epic":"New"}}],
			"fields":{"columnField":{"referenceName":"WEF_E_Kanban.Column"}}}`,
	})
	got, err := c.GetBacklogBoard()
	if err != nil || got != nil {
		t.Fatalf("got %+v, %v; want nil, nil", got, err)
	}
}

func boardMoveLayout() *models.BoardLayout {
	return models.NewBoardLayout("WEF_S_Kanban.Column", "WEF_S_Kanban.Column.Done", []models.BoardLayoutColumn{
		{Name: "Doing", StateMappings: map[string]string{"User Story": "Active"}},
		{Name: "Review", StateMappings: map[string]string{"User Story": "Active"}, IsSplit: true},
		{Name: "Validate", StateMappings: map[string]string{"User Story": "Resolved"}},
	})
}

func TestMoveToColumnWritesTheColumnAndTheMappedState(t *testing.T) {
	fields := patchedFields(t, func(c *Client) error {
		_, err := c.MoveWorkItemToColumn(7, boardMoveLayout(), models.ColumnMove{Column: "Validate", State: "Resolved"})
		return err
	})
	if fields["System.State"] != "Resolved" || fields["WEF_S_Kanban.Column"] != "Validate" {
		t.Fatalf("patched %v", fields)
	}
	if fields["WEF_S_Kanban.Column.Done"] != false {
		t.Fatalf("a move always lands in the Doing half, so the done flag is cleared, patched %v", fields)
	}
}

func TestMoveWithinTheSameStateOnlyWritesTheColumn(t *testing.T) {
	fields := patchedFields(t, func(c *Client) error {
		_, err := c.MoveWorkItemToColumn(7, boardMoveLayout(), models.ColumnMove{Column: "Review"})
		return err
	})
	if _, ok := fields["System.State"]; ok {
		t.Fatalf("the state did not change, so it must not be written, patched %v", fields)
	}
	if fields["WEF_S_Kanban.Column"] != "Review" || fields["WEF_S_Kanban.Column.Done"] != false {
		t.Fatalf("a split column starts in Doing, patched %v", fields)
	}
}

func TestWorkItemsCarryTheirBoardColumn(t *testing.T) {
	if !strings.Contains(workItemListFields, "System.BoardColumn") {
		t.Fatal("the work item list must ask for System.BoardColumn")
	}
	c := NewClient(&config.Config{Organization: "contoso", Project: "web", PAT: "test-pat-not-real"})
	var item workItemAPIItem
	item.Fields.BoardColumn = "Develop"
	if got := c.convertWorkItem(item).BoardColumn; got != "Develop" {
		t.Fatalf("board column = %q, want Develop", got)
	}
}

func TestMoveWithoutADoneFieldOnlyWritesTheColumn(t *testing.T) {
	layout := models.NewBoardLayout("WEF_S_Kanban.Column", "", []models.BoardLayoutColumn{
		{Name: "Review", StateMappings: map[string]string{"User Story": "Active"}, IsSplit: true},
	})
	fields := patchedFields(t, func(c *Client) error {
		_, err := c.MoveWorkItemToColumn(7, layout, models.ColumnMove{Column: "Review"})
		return err
	})
	if len(fields) != 1 || fields["WEF_S_Kanban.Column"] != "Review" {
		t.Fatalf("patched %v, want only the column", fields)
	}
}

func TestBacklogBoardSkipsABoardThatFailsToLoad(t *testing.T) {
	c := teamRoutedClient(map[string]string{
		"/contoso/web/core/_apis/work/boards": `{"count":2,"value":[{"id":"b-broken","name":"Epics"},{"id":"b-items","name":"Backlog items"}]}`,
		"/contoso/web/core/_apis/work/boards/b-items": `{"name":"Backlog items",
			"columns":[{"name":"New","stateMappings":{"Product Backlog Item":"New"}}],
			"fields":{"columnField":{"referenceName":"WEF_P_Kanban.Column"}}}`,
	})
	got, err := c.GetBacklogBoard()
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ColumnField != "WEF_P_Kanban.Column" || !got.MapsType(models.WorkItemTypePBI) {
		t.Fatalf("board %+v, want the Backlog items board", got)
	}
}

func TestBacklogBoardReportsTheFailureWhenNoBoardLoads(t *testing.T) {
	c := teamRoutedClient(map[string]string{
		"/contoso/web/core/_apis/work/boards": `{"count":1,"value":[{"id":"b-broken","name":"Stories"}]}`,
	})
	got, err := c.GetBacklogBoard()
	if err == nil || got != nil {
		t.Fatalf("got %+v, %v; want the board error so the caller can retry", got, err)
	}
}
