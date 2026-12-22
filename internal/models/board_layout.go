package models

type BoardLayout struct {
	ColumnField string
	DoneField   string
	columns     []BoardLayoutColumn
	byName      map[string]int
	types       map[string]bool
}

type BoardLayoutColumn struct {
	Name          string
	StateMappings map[string]string
	IsSplit       bool
}

type ColumnMove struct {
	Column string
	State  string
}

func NewBoardLayout(columnField, doneField string, columns []BoardLayoutColumn) *BoardLayout {
	l := &BoardLayout{
		ColumnField: columnField,
		DoneField:   doneField,
		columns:     columns,
		byName:      make(map[string]int, len(columns)),
		types:       map[string]bool{},
	}
	for i, c := range columns {
		l.byName[c.Name] = i
		for workItemType := range c.StateMappings {
			l.types[workItemType] = true
		}
	}
	return l
}

func (l *BoardLayout) Columns() []BoardLayoutColumn {
	return l.columns
}

func (l *BoardLayout) Column(name string) (BoardLayoutColumn, bool) {
	i, ok := l.byName[name]
	if !ok {
		return BoardLayoutColumn{}, false
	}
	return l.columns[i], true
}

func (l *BoardLayout) MapsType(workItemType WorkItemType) bool {
	return l.types[string(workItemType)]
}

func (l *BoardLayout) ColumnFor(item WorkItem) string {
	state := string(item.State)
	if StateCategory(state) == "Removed" {
		return state
	}
	if _, ok := l.byName[item.BoardColumn]; ok {
		return item.BoardColumn
	}
	for _, c := range l.columns {
		if c.StateMappings[string(item.Type)] == state {
			return c.Name
		}
	}
	return state
}

func (l *BoardLayout) StateFor(column string, workItemType WorkItemType) (string, bool) {
	c, ok := l.Column(column)
	if !ok {
		return "", false
	}
	state, mapped := c.StateMappings[string(workItemType)]
	return state, mapped
}

func (l *BoardLayout) ColumnNames(present []string) []string {
	names := make([]string, 0, len(l.columns)+len(present))
	seen := make(map[string]bool, len(l.columns))
	for _, c := range l.columns {
		seen[c.Name] = true
		names = append(names, c.Name)
	}
	for _, p := range present {
		if !seen[p] && StateCategory(p) != "Removed" {
			seen[p] = true
			names = append(names, p)
		}
	}
	return names
}
