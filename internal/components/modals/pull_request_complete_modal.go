package modals

import (
	"fmt"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charlintosh/lazyado/internal/components/widgets"
	"github.com/charlintosh/lazyado/internal/keys"
	"github.com/charlintosh/lazyado/internal/models"
	"github.com/charlintosh/lazyado/internal/styles"
	"github.com/charmbracelet/x/ansi"
)

const (
	radioOn          = "(•) "
	radioOff         = "( ) "
	notAllowedNote   = "not allowed by branch policy"
	mergeMessageRows = 5
	deleteBranchItem = "delete"
	workItemsItem    = "workitems"
)

type PullRequestCompleteRequestMsg struct {
	PullRequest models.PullRequest
	Options     models.CompletionOptions
	Auto        bool
}

type CompleteSpec struct {
	PullRequest models.PullRequest
	Auto        bool
	Allowed     []models.MergeStrategy
	Pending     []models.PullRequestCheck
	Optional    []models.PullRequestCheck
	Defaults    models.CompletionOptions
}

type radioOption struct {
	label    string
	value    string
	disabled bool
}

type radioField struct {
	name     string
	options  []radioOption
	selected int
	focused  bool
	keys     keys.KeyMap
}

func newRadioField(k keys.KeyMap, name string, options []radioOption, initial string) radioField {
	f := radioField{name: name, options: options, keys: k, selected: -1}
	for i, o := range options {
		if !o.disabled && (f.selected < 0 || o.value == initial) {
			f.selected = i
		}
	}
	return f
}

func (f radioField) label() string   { return f.name }
func (f radioField) multiline() bool { return false }
func (f radioField) compact() bool   { return false }
func (f radioField) choice() bool    { return true }

func (f radioField) value() string {
	if f.selected < 0 {
		return ""
	}
	return f.options[f.selected].value
}

func (f radioField) focus() (field, tea.Cmd) {
	f.focused = true
	return f, nil
}

func (f radioField) blur() field {
	f.focused = false
	return f
}

func (f radioField) step(delta int) radioField {
	for i := f.selected + delta; i >= 0 && i < len(f.options); i += delta {
		if !f.options[i].disabled {
			f.selected = i
			return f
		}
	}
	return f
}

func (f radioField) update(msg tea.Msg) (field, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return f, nil
	}
	switch {
	case key.Matches(press, f.keys.PickerUp), key.Matches(press, f.keys.Up):
		return f.step(-1), nil
	case key.Matches(press, f.keys.PickerDown), key.Matches(press, f.keys.Down):
		return f.step(1), nil
	}
	return f, nil
}

func (f radioField) resize(int) field { return f }

func (f radioField) view() string {
	lines := make([]string, len(f.options))
	for i, o := range f.options {
		mark, style := radioOff, lipgloss.NewStyle().Foreground(styles.ColorLight)
		switch {
		case o.disabled:
			style = style.Foreground(styles.ColorBorder)
		case i == f.selected && f.focused:
			mark, style = radioOn, style.Foreground(styles.ColorPrimary).Bold(true)
		case i == f.selected:
			mark, style = radioOn, style.Foreground(styles.ColorText)
		}
		line := style.Render(mark + o.label)
		if o.disabled {
			line += lipgloss.NewStyle().Foreground(styles.ColorTextMuted).Render(" · " + notAllowedNote)
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

type CompleteForm struct {
	env      Env
	spec     CompleteSpec
	fields   []field
	strategy int
	waitFor  int
	after    int
	message  int
	initial  string
	focus    int
	body     viewport.Model
}

func NewCompleteForm(env Env, spec CompleteSpec) CompleteForm {
	m := CompleteForm{env: env, spec: spec, waitFor: -1, body: viewport.New()}
	m.body.KeyMap = viewport.KeyMap{}
	m.initial = spec.Defaults.MergeCommitMessage
	if m.initial == "" {
		m.initial = defaultMergeMessage(spec.PullRequest)
	}
	m.fields = append(m.fields, newRadioField(env.Keys, "Merge type", strategyOptions(spec.Allowed), string(spec.Defaults.MergeStrategy)))
	if spec.Auto && len(spec.Optional) > 0 {
		m.waitFor = len(m.fields)
		m.fields = append(m.fields, newChecklistField(env.Keys, "Also wait for (optional policies)", optionalItems(spec)))
	}
	m.after = len(m.fields)
	m.fields = append(m.fields, newChecklistField(env.Keys, "After completing", []checkItem{
		{label: "Delete " + spec.PullRequest.SourceBranch, value: deleteBranchItem, on: spec.Defaults.DeleteSourceBranch},
		{label: "Complete linked work items", value: workItemsItem, on: spec.Defaults.TransitionWorkItems},
	}))
	m.message = len(m.fields)
	m.fields = append(m.fields, newAreaField("Merge commit message", "", m.initial, 0, mergeMessageRows))
	m.fields[0], _ = m.fields[0].focus()
	m.layout()
	return m
}

func strategyOptions(allowed []models.MergeStrategy) []radioOption {
	options := make([]radioOption, len(models.MergeStrategies))
	for i, s := range models.MergeStrategies {
		options[i] = radioOption{label: s.Label(), value: string(s), disabled: !slices.Contains(allowed, s)}
	}
	return options
}

func optionalItems(spec CompleteSpec) []checkItem {
	items := make([]checkItem, len(spec.Optional))
	for i, c := range spec.Optional {
		items[i] = checkItem{label: c.Name, value: strconv.Itoa(c.ConfigID), on: !slices.Contains(spec.Defaults.IgnoreConfigIDs, c.ConfigID) && spec.PullRequest.AutoComplete()}
	}
	return items
}

func defaultMergeMessage(pr models.PullRequest) string {
	msg := fmt.Sprintf("Merged PR %d: %s", pr.ID, pr.Title)
	if d := strings.TrimSpace(pr.Description); d != "" {
		msg += "\n\n" + d
	}
	return msg
}

func (m CompleteForm) Init() tea.Cmd { return nil }

func (m CompleteForm) selectedStrategy() models.MergeStrategy {
	return models.MergeStrategy(m.fields[m.strategy].value())
}

func (m CompleteForm) skipped(i int) bool {
	return i == m.message && !m.selectedStrategy().HasMergeCommit()
}

func (m CompleteForm) Update(msg tea.Msg) (Modal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.env = m.env.resized(msg)
		m.layout()
		return m, nil
	case tea.KeyPressMsg:
		k := m.env.Keys
		switch {
		case key.Matches(msg, k.Back):
			return m, closeModal
		case key.Matches(msg, k.Save):
			return m, m.submit()
		case key.Matches(msg, k.NextPanel):
			return m.moveFocus(1)
		case key.Matches(msg, k.PrevPanel):
			return m.moveFocus(-1)
		case key.Matches(msg, k.Select) && !m.fields[m.focus].multiline():
			return m, m.submit()
		}
	}
	f, cmd := m.fields[m.focus].update(msg)
	m.fields = slices.Clone(m.fields)
	m.fields[m.focus] = f
	m.refresh()
	return m, cmd
}

func (m CompleteForm) moveFocus(delta int) (Modal, tea.Cmd) {
	m.fields = slices.Clone(m.fields)
	m.fields[m.focus] = m.fields[m.focus].blur()
	next := m.focus
	for range m.fields {
		next = (next + delta + len(m.fields)) % len(m.fields)
		if !m.skipped(next) {
			break
		}
	}
	m.focus = next
	var cmd tea.Cmd
	m.fields[m.focus], cmd = m.fields[m.focus].focus()
	m.refresh()
	return m, cmd
}

func (m CompleteForm) options() models.CompletionOptions {
	after := m.fields[m.after].(checklistField)
	o := models.CompletionOptions{
		MergeStrategy:       m.selectedStrategy(),
		DeleteSourceBranch:  slices.Contains(after.values(true), deleteBranchItem),
		TransitionWorkItems: slices.Contains(after.values(true), workItemsItem),
	}
	if msg := m.fields[m.message].value(); o.MergeStrategy.HasMergeCommit() && m.messageChosen(msg) {
		o.MergeCommitMessage = msg
	}
	if m.waitFor >= 0 {
		for _, v := range m.fields[m.waitFor].(checklistField).values(false) {
			if id, err := strconv.Atoi(v); err == nil {
				o.IgnoreConfigIDs = append(o.IgnoreConfigIDs, id)
			}
		}
	}
	return o
}

func (m CompleteForm) messageChosen(msg string) bool {
	return m.spec.Defaults.MergeCommitMessage != "" || msg != strings.TrimSpace(m.initial)
}

func (m CompleteForm) submit() tea.Cmd {
	if m.selectedStrategy() == "" {
		return nil
	}
	return send(PullRequestCompleteRequestMsg{PullRequest: m.spec.PullRequest, Options: m.options(), Auto: m.spec.Auto})
}

func (m *CompleteForm) width() int { return widgets.DialogWidth(styles.ModalWidthXL, m.env.Width) }

func (m *CompleteForm) layout() {
	inner := widgets.DialogInnerWidth(m.width())
	m.fields = slices.Clone(m.fields)
	for i, f := range m.fields {
		m.fields[i] = f.resize(inner)
	}
	m.body.SetWidth(inner)
	m.refresh()
}

func (m CompleteForm) intro(inner int) string {
	muted := lipgloss.NewStyle().Foreground(styles.ColorTextMuted).Width(inner)
	if len(m.spec.Allowed) == 0 {
		return lipgloss.NewStyle().Foreground(styles.ColorError).Width(inner).
			Render("The branch policies on " + m.spec.PullRequest.TargetBranch + " allow no merge type that lazyado knows. Complete it in the browser.")
	}
	if !m.spec.Auto {
		return muted.Render(fmt.Sprintf("%s into %s. All required policies pass.", m.spec.PullRequest.SourceBranch, m.spec.PullRequest.TargetBranch))
	}
	lines := []string{muted.Render("Not ready yet. Azure DevOps completes it by itself once these pass:")}
	for _, c := range m.spec.Pending {
		state := lipgloss.NewStyle().Foreground(pendingColor(c.State)).Bold(true).Width(styles.PullRequestCheckLabel).Render(c.State.Label())
		line := state + " " + ansi.Truncate(c.Name, max(inner-styles.PullRequestCheckLabel-1, 1), "…")
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func pendingColor(s models.CheckState) color.Color {
	switch s {
	case models.CheckFailed:
		return styles.ColorError
	case models.CheckRunning:
		return styles.ColorPrimary
	}
	return styles.ColorOrange
}

func (m *CompleteForm) refresh() {
	inner := widgets.DialogInnerWidth(m.width())
	blocks := []string{m.intro(inner)}
	line := lipgloss.Height(blocks[0]) + 1
	top, bottom := 0, 0
	for i, f := range m.fields {
		label := lipgloss.NewStyle().Foreground(styles.ColorTextMuted)
		if i == m.focus {
			label = label.Foreground(styles.ColorPrimary).Bold(true)
		}
		view := f.view()
		if m.skipped(i) {
			view = lipgloss.NewStyle().Foreground(styles.ColorTextMuted).Width(inner).
				Render(m.selectedStrategy().Label() + " keeps your commits as they are, so there is no merge commit.")
		}
		block := lipgloss.JoinVertical(lipgloss.Left, label.Render(f.label()), view)
		h := lipgloss.Height(block)
		if i == m.focus {
			top, bottom = line, line+h-1
		}
		blocks = append(blocks, block)
		line += h + 1
	}
	content := strings.Join(blocks, "\n\n")
	budget := widgets.DialogBodyHeight(m.env.Height, true)
	m.body.SetHeight(max(min(lipgloss.Height(content), budget), 1))
	m.body.SetContent(content)
	widgets.Reveal(&m.body, top, bottom)
}

func (m CompleteForm) View() string {
	inner := widgets.DialogInnerWidth(m.width())
	k := m.env.Keys
	title, action, accent := "Complete pull request", "complete", styles.ColorSuccess
	if m.spec.Auto {
		title, action, accent = "Set auto-complete", "set auto-complete", styles.ColorWarning
	}
	hints := []key.Binding{widgets.Relabel(k.NextPanel, "next")}
	switch m.fields[m.focus].(type) {
	case radioField:
		hints = append([]key.Binding{widgets.Combine("merge type", k.PickerUp, k.PickerDown)}, hints...)
	case checklistField:
		hints = append([]key.Binding{widgets.Combine("move", k.PickerUp, k.PickerDown), widgets.Relabel(k.ToggleTask, "toggle")}, hints...)
	}
	if m.fields[m.focus].multiline() {
		hints = append(hints, widgets.Relabel(k.Save, action))
	} else {
		hints = append(hints, widgets.Relabel(k.Select, action))
	}
	hints = append(hints, widgets.Relabel(k.Back, "cancel"))
	return widgets.Dialog{
		Title:    title,
		Subtitle: pullRequestLabel(m.spec.PullRequest),
		Body:     m.body.View(),
		Footer:   widgets.Hints(inner, hints...),
		Width:    m.width(),
		Accent:   accent,
	}.View()
}

type PullRequestPublishRequestMsg struct {
	PullRequest models.PullRequest
}

type AutoCompleteAction int

const (
	AutoCompleteChange AutoCompleteAction = iota
	AutoCompleteCancel
	AutoCompleteNow
)

type AutoCompleteActionMsg struct {
	PullRequest models.PullRequest
	Action      AutoCompleteAction
}

func NewPublishDraftModal(env Env, pr models.PullRequest) ConfirmModal {
	return ConfirmModal{
		env:     env,
		title:   "Publish draft",
		message: fmt.Sprintf("!%d is a draft, and drafts can't be completed.\nPublish it so reviewers are notified?", pr.ID),
		warning: "Once published, it can be completed when its required policies pass.",
		action:  "publish",
		accent:  styles.ColorViolet,
		confirm: PullRequestPublishRequestMsg{PullRequest: pr},
	}
}

func NewAutoCompleteMenu(env Env, pr models.PullRequest, ready bool) ChoiceModal {
	options := []widgets.Option{
		{Label: "Change merge options", Value: strconv.Itoa(int(AutoCompleteChange))},
		{Label: "Cancel auto-complete", Value: strconv.Itoa(int(AutoCompleteCancel))},
	}
	if ready {
		options = append(options, widgets.Option{Label: "Complete now", Value: strconv.Itoa(int(AutoCompleteNow))})
	}
	note := "Set by " + pr.AutoCompleteSetBy.DisplayName
	if s := pr.CompletionOptions.MergeStrategy; s != "" {
		note += " · " + s.Label()
	}
	return newChoiceModal(env, choiceSpec{
		title:    "Auto-complete is on",
		subtitle: pullRequestLabel(pr),
		note:     note,
		action:   "choose",
		options:  options,
		noun:     "action",
		nouns:    "actions",
		width:    styles.ModalWidthLG,
		rows:     len(options),
		choose: func(o widgets.Option) tea.Msg {
			action, _ := strconv.Atoi(o.Value)
			return AutoCompleteActionMsg{PullRequest: pr, Action: AutoCompleteAction(action)}
		},
	})
}
