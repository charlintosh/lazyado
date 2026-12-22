package api

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/charlintosh/lazyado/internal/debug"
	"github.com/charlintosh/lazyado/internal/models"
)

var boardsLogger = debug.Scope("boards")

var requirementTypes = []string{
	string(models.WorkItemTypeStory),
	string(models.WorkItemTypePBI),
	"Requirement",
	"Issue",
}

type boardsResponse struct {
	Value []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"value"`
}

type boardFieldRef struct {
	ReferenceName string `json:"referenceName"`
}

type boardAPIItem struct {
	Name    string `json:"name"`
	Columns []struct {
		Name          string            `json:"name"`
		StateMappings map[string]string `json:"stateMappings"`
		IsSplit       bool              `json:"isSplit"`
	} `json:"columns"`
	Fields struct {
		ColumnField boardFieldRef `json:"columnField"`
		DoneField   boardFieldRef `json:"doneField"`
	} `json:"fields"`
}

func (b boardAPIItem) mapsRequirements() bool {
	for _, c := range b.Columns {
		for _, t := range requirementTypes {
			if _, ok := c.StateMappings[t]; ok {
				return true
			}
		}
	}
	return false
}

func (b boardAPIItem) layout() *models.BoardLayout {
	columns := make([]models.BoardLayoutColumn, 0, len(b.Columns))
	for _, c := range b.Columns {
		columns = append(columns, models.BoardLayoutColumn{Name: c.Name, StateMappings: c.StateMappings, IsSplit: c.IsSplit})
	}
	return models.NewBoardLayout(b.Fields.ColumnField.ReferenceName, b.Fields.DoneField.ReferenceName, columns)
}

func (c *Client) GetBacklogBoard() (*models.BoardLayout, error) {
	resp, err := c.getTeam("/work/boards")
	if err != nil {
		return nil, err
	}
	var list boardsResponse
	if err := decode(resp, &list); err != nil {
		return nil, err
	}
	var failed error
	for _, ref := range list.Value {
		board, err := c.board(ref.ID)
		if err != nil {
			boardsLogger.Debugf("skipping board %q: %v", ref.Name, err)
			failed = err
			continue
		}
		if board.mapsRequirements() && board.Fields.ColumnField.ReferenceName != "" {
			boardsLogger.Debugf("backlog board %q with %d columns", board.Name, len(board.Columns))
			return board.layout(), nil
		}
	}
	if failed != nil {
		return nil, fmt.Errorf("reading team boards: %w", failed)
	}
	boardsLogger.Debugf("none of the %d team boards maps requirements, board falls back to states", len(list.Value))
	return nil, nil
}

func (c *Client) board(id string) (boardAPIItem, error) {
	var board boardAPIItem
	resp, err := c.getTeam("/work/boards/" + url.PathEscape(id))
	if err != nil {
		return board, err
	}
	err = decode(resp, &board)
	return board, err
}

func (c *Client) MoveWorkItemToColumn(id int, layout *models.BoardLayout, move models.ColumnMove) (*models.WorkItem, error) {
	var patchDoc []map[string]any
	if move.State != "" {
		patchDoc = append(patchDoc, map[string]any{"op": "add", "path": "/fields/System.State", "value": move.State})
	}
	patchDoc = append(patchDoc, map[string]any{"op": "add", "path": "/fields/" + layout.ColumnField, "value": move.Column})
	if layout.DoneField != "" {
		patchDoc = append(patchDoc, map[string]any{"op": "add", "path": "/fields/" + layout.DoneField, "value": false})
	}
	bodyBytes, err := json.Marshal(patchDoc)
	if err != nil {
		return nil, fmt.Errorf("marshaling patch document: %w", err)
	}
	return c.patchWorkItem(id, bodyBytes)
}
