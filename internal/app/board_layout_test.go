package ui

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/charlintosh/lazyado/internal/api"
	"github.com/charlintosh/lazyado/internal/components/panels"
	"github.com/charlintosh/lazyado/internal/config"
	"github.com/charlintosh/lazyado/internal/models"
	"github.com/charmbracelet/x/ansi"
)

type boardTransport struct {
	mu      sync.Mutex
	paths   []string
	patched map[string]any
}

func (bt *boardTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	bt.mu.Lock()
	defer bt.mu.Unlock()
	bt.paths = append(bt.paths, r.URL.Path)
	body := `{"count":0,"value":[]}`
	if r.Method == http.MethodPatch {
		var ops []struct {
			Path  string `json:"path"`
			Value any    `json:"value"`
		}
		if err := json.NewDecoder(r.Body).Decode(&ops); err != nil {
			return nil, err
		}
		bt.patched = map[string]any{}
		for _, op := range ops {
			bt.patched[strings.TrimPrefix(op.Path, "/fields/")] = op.Value
		}
		body = `{"id":7,"fields":{}}`
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func (bt *boardTransport) asked(path string) bool {
	bt.mu.Lock()
	defer bt.mu.Unlock()
	for _, p := range bt.paths {
		if strings.HasSuffix(p, path) {
			return true
		}
	}
	return false
}

func boardClient(bt *boardTransport) *api.Client {
	return api.NewClient(&config.Config{Organization: "acme", Project: "storefront", Team: "Storefront Team"}).WithTransport(bt)
}

func appLayout() *models.BoardLayout {
	return models.NewBoardLayout("WEF_S_Kanban.Column", "", []models.BoardLayoutColumn{
		{Name: "Doing", StateMappings: map[string]string{"User Story": "Active"}},
		{Name: "Develop", StateMappings: map[string]string{"User Story": "Active"}},
	})
}

func TestMovedNoticeNamesTheColumnOrTheState(t *testing.T) {
	if got := movedNotice(workItemMovedMsg{state: "Active", column: "Develop"}); got != "Moved to Develop" {
		t.Fatalf("notice %q", got)
	}
	if got := movedNotice(workItemMovedMsg{state: "Done"}); got != "State changed to Done" {
		t.Fatalf("notice %q", got)
	}
}

func TestAColumnMoveWritesTheBoardColumnField(t *testing.T) {
	a := newTestApp(t, 120, 40)
	bt := &boardTransport{}
	a.client = boardClient(bt)
	a.boardLayout = appLayout()

	msg := a.moveWorkItem(panels.MoveWorkItemMsg{Item: models.WorkItem{ID: 7}, Column: "Develop"})()
	moved, ok := msg.(workItemMovedMsg)
	if !ok || moved.column != "Develop" {
		t.Fatalf("got %#v, want a move to Develop", msg)
	}
	if bt.patched["WEF_S_Kanban.Column"] != "Develop" {
		t.Fatalf("patched %v", bt.patched)
	}
	if _, ok := bt.patched["System.State"]; ok {
		t.Fatalf("the state did not change, patched %v", bt.patched)
	}
}

func TestAMoveWithoutABoardLayoutWritesTheState(t *testing.T) {
	a := newTestApp(t, 120, 40)
	bt := &boardTransport{}
	a.client = boardClient(bt)

	a.moveWorkItem(panels.MoveWorkItemMsg{Item: models.WorkItem{ID: 7}, NewState: "Done", Column: "Develop"})()
	if len(bt.patched) != 1 || bt.patched["System.State"] != "Done" {
		t.Fatalf("patched %v, want only the state", bt.patched)
	}
}

func TestDataLoadedAppliesTheBoardLayout(t *testing.T) {
	a := newTestApp(t, 120, 40)
	layout := appLayout()
	a, _ = step(t, a, dataLoadedMsg{board: layout})
	if a.boardLayout != layout {
		t.Fatal("the loaded board layout must be kept")
	}
}

func TestABoardFailureKeepsTheLastLayoutAndSaysSo(t *testing.T) {
	a := newTestApp(t, 120, 40)
	layout := appLayout()
	a, _ = step(t, a, boardLoadedMsg{board: layout})
	a, _ = step(t, a, boardLoadedMsg{err: errors.New("API error 503: unavailable")})
	if a.boardLayout != layout {
		t.Fatal("a failed refresh must keep the last layout")
	}
	if text := ansi.Strip(a.notification.View()); !strings.Contains(text, "Board columns unavailable") || !strings.Contains(text, "503") {
		t.Fatalf("notification %q", text)
	}
}

func TestRefreshReloadsTheBoardLayout(t *testing.T) {
	a := newTestApp(t, 120, 40)
	bt := &boardTransport{}
	a.client = boardClient(bt)
	a.me = models.Identity{ID: "11111111-0000-0000-0000-000000000000", DisplayName: "Dana Reyes"}

	_, msgs := step(t, a, ctrl('r'))
	found := false
	for _, m := range msgs {
		if _, ok := m.(boardLoadedMsg); ok {
			found = true
		}
	}
	if !found || !bt.asked("/work/boards") {
		t.Fatalf("refresh must ask for the board again, messages %T", msgs)
	}
}
