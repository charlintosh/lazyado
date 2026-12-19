package keys

import "charm.land/bubbles/v2/key"

// KeyMap defines all keyboard shortcuts
type KeyMap struct {
	Up        key.Binding
	Down      key.Binding
	Left      key.Binding
	Right     key.Binding
	Top       key.Binding
	Bottom    key.Binding
	NextPanel key.Binding
	PrevPanel key.Binding

	Select              key.Binding
	View                key.Binding
	Search              key.Binding
	Refresh             key.Binding
	Help                key.Binding
	Back                key.Binding
	DismissNotification key.Binding
	Quit                key.Binding
	ChangeState         key.Binding
	Assign              key.Binding
	CreateTask          key.Binding
	CreateParent        key.Binding
	EditTask            key.Binding
	DeleteTask          key.Binding
	AddComment          key.Binding
	EditComment         key.Binding
	DeleteComment       key.Binding
	Save                key.Binding
	Confirm             key.Binding
	QuickSearch         key.Binding

	SortByID    key.Binding
	SortByState key.Binding
	SortByType  key.Binding
	Panel1      key.Binding
	Panel2      key.Binding
	Panel3      key.Binding
	Panel4      key.Binding
	Panel5      key.Binding
	Panel6      key.Binding
	Panel7      key.Binding

	FocusDetails    key.Binding
	FocusRelated    key.Binding
	FocusDiscussion key.Binding

	PickerUp   key.Binding
	PickerDown key.Binding

	HubBacklog    key.Binding
	HubBoard      key.Binding
	HubSprint     key.Binding
	PrevView      key.Binding
	NextView      key.Binding
	FilterBar     key.Binding
	ClearFilters  key.Binding
	Fullscreen    key.Binding
	ToggleRows    key.Binding
	DragTask      key.Binding
	DropTask      key.Binding
	MoveItemLeft  key.Binding
	MoveItemRight key.Binding
	HalfPageUp    key.Binding
	HalfPageDown  key.Binding

	HubPullRequests key.Binding
	OpenBrowser     key.Binding
	Vote            key.Binding
	Complete        key.Binding
	Reply           key.Binding
	NewPullRequest  key.Binding
	LikeComment     key.Binding
	ResolveThread   key.Binding
	NextFile        key.Binding
	PrevFile        key.Binding
	NextChange      key.Binding
	PrevChange      key.Binding
	Repository      key.Binding
	ToggleFavorite  key.Binding
	SelectLines     key.Binding
	Yank            key.Binding
	ShareLines      key.Binding
	LinkedWorkItems key.Binding

	HubBuilds   key.Binding
	RunPipeline key.Binding
	FollowLog   key.Binding
	NextIssue   key.Binding
	PrevIssue   key.Binding

	HubReleases   key.Binding
	CreateRelease key.Binding
	Approve       key.Binding
	DeployStage   key.Binding
	CancelDeploy  key.Binding
	PrevStage     key.Binding
	NextStage     key.Binding
	AllApprovals  key.Binding
	OpenBuild     key.Binding
	EditPipeline  key.Binding
	ToggleTask    key.Binding
	UndoField     key.Binding
	ReapplyEdits  key.Binding
	RetryList     key.Binding
	UseVariable   key.Binding

	HubFiles        key.Binding
	FindFile        key.Binding
	HubCommits      key.Binding
	Version         key.Binding
	Clone           key.Binding
	NewRef          key.Binding
	DeleteRef       key.Binding
	HubBranches     key.Binding
	PullRequestFrom key.Binding
	HubTags         key.Binding

	Share                key.Binding
	ShareLink            key.Binding
	ShareFormatLink      key.Binding
	ShareFormatPermalink key.Binding
	ShareFormatID        key.Binding
	ShareFormatName      key.Binding
	ShareFormatPath      key.Binding
	ShareFormatSnippet   key.Binding
	ShareFormatMarkdown  key.Binding
	ShareFormatTitle     key.Binding
	ShareFormatMention   key.Binding
	ShareFormatGitHub    key.Binding
	ShareFormatRunID     key.Binding
	ShareFormatLogs      key.Binding
	ShareFormatPipeline  key.Binding
	ShareFormatBody      key.Binding
	ShareFormatCriteria  key.Binding
	ShareFormatRepro     key.Binding
	ShareFormatQuote     key.Binding
}

// DefaultKeyMap returns the default key bindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		Left: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "left"),
		),
		Right: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "right"),
		),
		PickerUp: key.NewBinding(
			key.WithKeys("up", "ctrl+p"),
			key.WithHelp("↑", "up"),
		),
		PickerDown: key.NewBinding(
			key.WithKeys("down", "ctrl+n"),
			key.WithHelp("↓", "down"),
		),
		Top: key.NewBinding(
			key.WithKeys("g"),
			key.WithHelp("g", "top"),
		),
		Bottom: key.NewBinding(
			key.WithKeys("G"),
			key.WithHelp("G", "bottom"),
		),
		NextPanel: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("Tab", "next"),
		),
		PrevPanel: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("Shift+Tab", "prev"),
		),
		Select: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("Enter", "select"),
		),
		View: key.NewBinding(
			key.WithKeys("v"),
			key.WithHelp("v", "view details"),
		),
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "keyword filter"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("ctrl+r"),
			key.WithHelp("Ctrl+r", "refresh"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		Back: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("Esc", "back"),
		),
		DismissNotification: key.NewBinding(
			key.WithKeys(","),
			key.WithHelp(",", "dismiss notification"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		ChangeState: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "change state"),
		),
		Assign: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "assign"),
		),
		CreateTask: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "new child task"),
		),
		CreateParent: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "new parent item"),
		),
		EditTask: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "edit"),
		),
		DeleteTask: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "delete"),
		),
		AddComment: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "add comment"),
		),
		EditComment: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "edit comment"),
		),
		DeleteComment: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "delete comment"),
		),
		Save: key.NewBinding(
			key.WithKeys("ctrl+s"),
			key.WithHelp("Ctrl+s", "save"),
		),
		Confirm: key.NewBinding(
			key.WithKeys("y", "Y"),
			key.WithHelp("y", "confirm"),
		),
		QuickSearch: key.NewBinding(
			key.WithKeys("ctrl+f"),
			key.WithHelp("Ctrl+f", "quick search"),
		),
		SortByID: key.NewBinding(
			key.WithKeys("1"),
			key.WithHelp("1", "sort by ID"),
		),
		Panel1: key.NewBinding(
			key.WithKeys("1"),
			key.WithHelp("1", "iteration filter"),
		),
		SortByType: key.NewBinding(
			key.WithKeys("2"),
			key.WithHelp("2", "sort by type"),
		),
		Panel2: key.NewBinding(
			key.WithKeys("2"),
			key.WithHelp("2", "person filter"),
		),
		SortByState: key.NewBinding(
			key.WithKeys("3"),
			key.WithHelp("3", "sort by state"),
		),
		Panel3: key.NewBinding(
			key.WithKeys("3"),
			key.WithHelp("3", "state filter"),
		),
		Panel4: key.NewBinding(
			key.WithKeys("4"),
			key.WithHelp("4", "area filter"),
		),
		Panel5: key.NewBinding(
			key.WithKeys("5"),
			key.WithHelp("5", "main view"),
		),
		Panel6: key.NewBinding(
			key.WithKeys("6"),
			key.WithHelp("6", "details tab"),
		),
		Panel7: key.NewBinding(
			key.WithKeys("7"),
			key.WithHelp("7", "discussion tab"),
		),
		FocusDetails: key.NewBinding(
			key.WithKeys("1"),
			key.WithHelp("1", "work item form: details"),
		),
		FocusRelated: key.NewBinding(
			key.WithKeys("2"),
			key.WithHelp("2", "work item form: related work"),
		),
		FocusDiscussion: key.NewBinding(
			key.WithKeys("3"),
			key.WithHelp("3", "work item form: discussion"),
		),
		HubBacklog: key.NewBinding(
			key.WithKeys("L"),
			key.WithHelp("L", "backlog"),
		),
		HubBoard: key.NewBinding(
			key.WithKeys("B"),
			key.WithHelp("B", "board"),
		),
		HubSprint: key.NewBinding(
			key.WithKeys("S"),
			key.WithHelp("S", "sprint taskboard"),
		),
		PrevView: key.NewBinding(
			key.WithKeys("["),
			key.WithHelp("[", "previous view"),
		),
		NextView: key.NewBinding(
			key.WithKeys("]"),
			key.WithHelp("]", "next view"),
		),
		FilterBar: key.NewBinding(
			key.WithKeys("f"),
			key.WithHelp("f", "filter bar"),
		),
		ClearFilters: key.NewBinding(
			key.WithKeys("x"),
			key.WithHelp("x", "clear filters"),
		),
		Fullscreen: key.NewBinding(
			key.WithKeys("z"),
			key.WithHelp("z", "full screen"),
		),
		ToggleRows: key.NewBinding(
			key.WithKeys("C"),
			key.WithHelp("C", "collapse / expand all rows"),
		),
		DragTask: key.NewBinding(
			key.WithKeys("drag"),
			key.WithHelp("drag", "move a task (Sprints)"),
		),
		DropTask: key.NewBinding(
			key.WithKeys("release"),
			key.WithHelp("release", "drop on a state column"),
		),
		MoveItemLeft: key.NewBinding(
			key.WithKeys("<"),
			key.WithHelp("<", "move left"),
		),
		MoveItemRight: key.NewBinding(
			key.WithKeys(">"),
			key.WithHelp(">", "move right"),
		),
		HalfPageUp: key.NewBinding(
			key.WithKeys("ctrl+u", "pgup"),
			key.WithHelp("Ctrl+u", "page up"),
		),
		HalfPageDown: key.NewBinding(
			key.WithKeys("ctrl+d", "pgdown"),
			key.WithHelp("Ctrl+d", "page down"),
		),
		HubPullRequests: key.NewBinding(
			key.WithKeys("P"),
			key.WithHelp("P", "pull requests"),
		),
		OpenBrowser: key.NewBinding(
			key.WithKeys("o"),
			key.WithHelp("o", "open in browser"),
		),
		Vote: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "vote"),
		),
		Complete: key.NewBinding(
			key.WithKeys("m"),
			key.WithHelp("m", "complete"),
		),
		Reply: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "reply"),
		),
		NewPullRequest: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "new pull request"),
		),
		LikeComment: key.NewBinding(
			key.WithKeys("+"),
			key.WithHelp("+", "like/unlike"),
		),
		ResolveThread: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "resolve/reopen"),
		),
		NextFile: key.NewBinding(
			key.WithKeys("J"),
			key.WithHelp("J", "next file"),
		),
		PrevFile: key.NewBinding(
			key.WithKeys("K"),
			key.WithHelp("K", "previous file"),
		),
		NextChange: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "next change"),
		),
		LinkedWorkItems: key.NewBinding(
			key.WithKeys("w"),
			key.WithHelp("w", "work items"),
		),
		SelectLines: key.NewBinding(
			key.WithKeys("v"),
			key.WithHelp("v", "select lines"),
		),
		Yank: key.NewBinding(
			key.WithKeys("y"),
			key.WithHelp("y", "copy selected lines"),
		),
		ShareLines: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "share selected lines"),
		),
		ToggleFavorite: key.NewBinding(
			key.WithKeys("ctrl+t"),
			key.WithHelp("Ctrl+t", "favorite"),
		),
		Repository: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "repository"),
		),
		PrevChange: key.NewBinding(
			key.WithKeys("N"),
			key.WithHelp("N", "previous change"),
		),
		HubBuilds: key.NewBinding(
			key.WithKeys("D"),
			key.WithHelp("D", "builds"),
		),
		RunPipeline: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "run pipeline"),
		),
		FollowLog: key.NewBinding(
			key.WithKeys("F"),
			key.WithHelp("F", "follow log"),
		),
		NextIssue: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "next error"),
		),
		PrevIssue: key.NewBinding(
			key.WithKeys("E"),
			key.WithHelp("E", "previous error"),
		),
		HubReleases: key.NewBinding(
			key.WithKeys("R"),
			key.WithHelp("R", "releases"),
		),
		CreateRelease: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "create release"),
		),
		Approve: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "approve / reject"),
		),
		DeployStage: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "deploy stage"),
		),
		CancelDeploy: key.NewBinding(
			key.WithKeys("x"),
			key.WithHelp("x", "cancel deployment"),
		),
		PrevStage: key.NewBinding(
			key.WithKeys("<"),
			key.WithHelp("<", "previous stage (release logs)"),
		),
		NextStage: key.NewBinding(
			key.WithKeys(">"),
			key.WithHelp(">", "next stage (release logs)"),
		),
		AllApprovals: key.NewBinding(
			key.WithKeys("A"),
			key.WithHelp("A", "approvals: this pipeline / all"),
		),
		EditPipeline: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "edit release pipeline or release"),
		),
		ToggleTask: key.NewBinding(
			key.WithKeys("space"),
			key.WithHelp("space", "turn a task on or off (editing)"),
		),
		UndoField: key.NewBinding(
			key.WithKeys("u"),
			key.WithHelp("u", "undo a field or task change (editing)"),
		),
		ReapplyEdits: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "reload and reapply your changes"),
		),
		RetryList: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "ask Azure again for a list"),
		),
		UseVariable: key.NewBinding(
			key.WithKeys("v"),
			key.WithHelp("v", "use a pipeline variable instead"),
		),
		OpenBuild: key.NewBinding(
			key.WithKeys("b"),
			key.WithHelp("b", "open build"),
		),
		FindFile: key.NewBinding(
			key.WithKeys("ctrl+p"),
			key.WithHelp("Ctrl+p", "go to file"),
		),
		HubFiles: key.NewBinding(
			key.WithKeys("E"),
			key.WithHelp("E", "files"),
		),
		HubCommits: key.NewBinding(
			key.WithKeys("H"),
			key.WithHelp("H", "commits"),
		),
		Version: key.NewBinding(
			key.WithKeys("b"),
			key.WithHelp("b", "branch or tag"),
		),
		HubBranches: key.NewBinding(
			key.WithKeys("V"),
			key.WithHelp("V", "branches"),
		),
		HubTags: key.NewBinding(
			key.WithKeys("T"),
			key.WithHelp("T", "tags"),
		),
		PullRequestFrom: key.NewBinding(
			key.WithKeys("p"),
			key.WithHelp("p", "new pull request"),
		),
		NewRef: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "new"),
		),
		DeleteRef: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "delete"),
		),
		Clone: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "clone"),
		),
		Share: key.NewBinding(
			key.WithKeys("y"),
			key.WithHelp("y", "share"),
		),
		ShareLink: key.NewBinding(
			key.WithKeys("Y"),
			key.WithHelp("Y", "copy link"),
		),
		ShareFormatLink:      shareFormat("u", "link"),
		ShareFormatPermalink: shareFormat("p", "permalink"),
		ShareFormatID:        shareFormat("i", "ID or number"),
		ShareFormatName:      shareFormat("n", "name"),
		ShareFormatPath:      shareFormat("f", "path and lines"),
		ShareFormatSnippet:   shareFormat("c", "code snippet"),
		ShareFormatMarkdown:  shareFormat("m", "Markdown link"),
		ShareFormatTitle:     shareFormat("t", "title and link"),
		ShareFormatMention:   shareFormat("h", "#mention"),
		ShareFormatGitHub:    shareFormat("g", "AB# GitHub link"),
		ShareFormatRunID:     shareFormat("r", "run ID"),
		ShareFormatLogs:      shareFormat("l", "job logs link"),
		ShareFormatPipeline:  shareFormat("d", "pipeline link"),
		ShareFormatBody:      shareFormat("b", "description or comment text"),
		ShareFormatCriteria:  shareFormat("a", "acceptance criteria"),
		ShareFormatRepro:     shareFormat("s", "steps to reproduce"),
		ShareFormatQuote:     shareFormat("q", "comment as a quote"),
	}
}

func shareFormat(k, desc string) key.Binding {
	return key.NewBinding(key.WithKeys(k), key.WithHelp(k, "share: "+desc))
}

func (k KeyMap) ShareFormats() []key.Binding {
	return []key.Binding{
		k.ShareFormatLink, k.ShareFormatPermalink, k.ShareFormatID, k.ShareFormatName, k.ShareFormatPath,
		k.ShareFormatSnippet, k.ShareFormatMarkdown, k.ShareFormatTitle, k.ShareFormatMention,
		k.ShareFormatGitHub, k.ShareFormatRunID, k.ShareFormatLogs, k.ShareFormatPipeline,
		k.ShareFormatBody, k.ShareFormatCriteria, k.ShareFormatRepro, k.ShareFormatQuote,
	}
}

// FullHelp returns all key bindings for the help panel
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.HubBoard, k.HubBacklog, k.HubSprint, k.HubPullRequests, k.HubBuilds, k.HubReleases, k.PrevView, k.NextView, k.Panel1, k.Panel2, k.Panel3, k.Panel4, k.Search, k.FilterBar, k.ClearFilters, k.Fullscreen},
		{k.Panel5, k.Panel6, k.Panel7, k.FocusDetails, k.FocusRelated, k.FocusDiscussion},
		{k.Up, k.Down, k.Left, k.Right, k.Top, k.Bottom, k.HalfPageUp, k.HalfPageDown, k.NextPanel, k.PrevPanel},
		{k.Share, k.ShareLink, k.OpenBrowser},
		k.ShareFormats(),
		{k.View, k.Select, k.ChangeState, k.Assign, k.AddComment, k.CreateParent, k.CreateTask, k.EditTask, k.DeleteTask},
		{k.MoveItemLeft, k.MoveItemRight, k.ToggleRows, k.DragTask, k.DropTask, k.EditComment, k.DeleteComment, k.QuickSearch, k.PickerUp, k.PickerDown, k.Refresh, k.Save, k.Confirm, k.Help, k.Back, k.Quit},
		{k.NewPullRequest, k.Repository, k.ToggleFavorite, k.Vote, k.Complete, k.AddComment, k.Reply, k.LikeComment, k.ResolveThread, k.SelectLines, k.Yank, k.ShareLines, k.LinkedWorkItems, k.OpenBuild, k.NextFile, k.PrevFile, k.NextChange, k.PrevChange},
		{k.RunPipeline, k.FollowLog, k.NextIssue, k.PrevIssue, k.CreateRelease, k.Approve, k.DeployStage, k.CancelDeploy, k.PrevStage, k.NextStage, k.AllApprovals, k.EditPipeline, k.ToggleTask, k.UndoField, k.ReapplyEdits, k.RetryList, k.UseVariable},
		{k.HubFiles, k.FindFile, k.HubCommits, k.HubBranches, k.HubTags, k.Version, k.Clone, k.NewRef, k.DeleteRef, k.PullRequestFrom},
	}
}
