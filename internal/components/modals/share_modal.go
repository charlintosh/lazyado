package modals

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charlintosh/lazyado/internal/components/widgets"
	"github.com/charlintosh/lazyado/internal/keys"
	"github.com/charlintosh/lazyado/internal/share"
	"github.com/charlintosh/lazyado/internal/styles"
	"github.com/charmbracelet/x/ansi"
)

type CopyRequestMsg struct {
	Text   string
	Notice string
}

const shareCursor = "› "

type OpenURLRequestMsg struct {
	URL string
}

func ShareCopy(t share.Target, o share.Option) CopyRequestMsg {
	return CopyRequestMsg{Text: o.Text, Notice: t.Notice(o)}
}

func ShareFormatKey(k keys.KeyMap, kind share.Kind) key.Binding {
	switch kind {
	case share.Permalink:
		return k.ShareFormatPermalink
	case share.ID:
		return k.ShareFormatID
	case share.Name:
		return k.ShareFormatName
	case share.Path:
		return k.ShareFormatPath
	case share.Snippet:
		return k.ShareFormatSnippet
	case share.Markdown:
		return k.ShareFormatMarkdown
	case share.Title:
		return k.ShareFormatTitle
	case share.Mention:
		return k.ShareFormatMention
	case share.GitHub:
		return k.ShareFormatGitHub
	case share.RunID:
		return k.ShareFormatRunID
	case share.Logs:
		return k.ShareFormatLogs
	case share.PipelineLink:
		return k.ShareFormatPipeline
	case share.Body:
		return k.ShareFormatBody
	case share.Criteria:
		return k.ShareFormatCriteria
	case share.ReproSteps:
		return k.ShareFormatRepro
	case share.Quote:
		return k.ShareFormatQuote
	}
	return k.ShareFormatLink
}

type ShareModal struct {
	env        Env
	target     share.Target
	keys       keys.KeyMap
	cursor     int
	offset     int
	labelWidth int
}

type shareLine struct {
	heading string
	option  int
}

func NewShareModal(env Env, t share.Target) ShareModal {
	labelWidth := 0
	for _, o := range t.Options {
		labelWidth = max(labelWidth, lipgloss.Width(o.Label))
	}
	return ShareModal{env: env, target: t, keys: env.Keys, labelWidth: labelWidth}
}

func preview(text string) string {
	first, rest, multi := strings.Cut(text, "\n")
	if multi {
		return first + fmt.Sprintf(" … (%d lines)", strings.Count(rest, "\n")+2)
	}
	return first
}

func (m ShareModal) Init() tea.Cmd { return nil }

func (m ShareModal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.env = m.env.resized(msg)
		m.reveal()
	case tea.KeyPressMsg:
		if cmd, handled := m.handleKey(msg); handled {
			return m, cmd
		}
		if m.move(msg) {
			m.reveal()
		}
	}
	return m, nil
}

func (m ShareModal) handleKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	switch {
	case key.Matches(msg, m.keys.Back):
		return closeModal, true
	case key.Matches(msg, m.keys.Select):
		if m.cursor < len(m.target.Options) {
			return send(ShareCopy(m.target, m.target.Options[m.cursor])), true
		}
		return nil, true
	case key.Matches(msg, m.keys.ShareLink):
		if o, ok := m.target.Default(); ok {
			return send(ShareCopy(m.target, o)), true
		}
		return nil, true
	case key.Matches(msg, m.keys.OpenBrowser):
		if o, ok := m.target.Find(share.Link); ok {
			return send(OpenURLRequestMsg{URL: o.Text}), true
		}
		return nil, true
	}
	for _, o := range m.target.Options {
		if key.Matches(msg, ShareFormatKey(m.keys, o.Kind)) {
			return send(ShareCopy(m.target, o)), true
		}
	}
	return nil, false
}

func (m *ShareModal) move(msg tea.KeyPressMsg) bool {
	last := len(m.target.Options) - 1
	switch {
	case key.Matches(msg, m.keys.PickerUp), key.Matches(msg, m.keys.Up):
		m.cursor = max(m.cursor-1, 0)
	case key.Matches(msg, m.keys.PickerDown), key.Matches(msg, m.keys.Down):
		m.cursor = max(min(m.cursor+1, last), 0)
	case key.Matches(msg, m.keys.Top):
		m.cursor = 0
	case key.Matches(msg, m.keys.Bottom):
		m.cursor = max(last, 0)
	default:
		return false
	}
	return true
}

func (m ShareModal) lines() []shareLine {
	var out []shareLine
	group := ""
	for i, o := range m.target.Options {
		if o.Group != group && o.Group != "" {
			if len(out) > 0 {
				out = append(out, shareLine{option: -1})
			}
			out = append(out, shareLine{heading: o.Group, option: -1})
		}
		group = o.Group
		out = append(out, shareLine{option: i})
	}
	return out
}

func (m ShareModal) cursorLine(lines []shareLine) int {
	for i, l := range lines {
		if l.option == m.cursor {
			return i
		}
	}
	return 0
}

func (m ShareModal) visibleRows() int {
	return max(widgets.DialogBodyHeight(m.env.Height, true), 1)
}

func (m *ShareModal) reveal() {
	lines := m.lines()
	at, rows := m.cursorLine(lines), m.visibleRows()
	top := at
	for top > 0 && lines[top-1].option < 0 {
		top--
	}
	if top < m.offset {
		m.offset = top
	}
	if at >= m.offset+rows {
		m.offset = at - rows + 1
	}
	m.offset = max(min(m.offset, len(lines)-rows), 0)
}

func (m ShareModal) width() int {
	return widgets.DialogWidth(styles.ModalWidthPR, m.env.Width)
}

func (m ShareModal) View() string {
	inner := widgets.DialogInnerWidth(m.width())
	lines := m.lines()
	end := min(m.offset+m.visibleRows(), len(lines))
	rendered := make([]string, 0, end-m.offset)
	for _, l := range lines[m.offset:end] {
		switch {
		case l.heading != "":
			rendered = append(rendered, shareHeading(l.heading, inner))
			continue
		case l.option < 0:
			rendered = append(rendered, "")
			continue
		}
		rendered = append(rendered, m.optionRow(l.option, inner))
	}
	k := m.keys
	footer := widgets.Hints(inner,
		widgets.Combine("move", k.PickerUp, k.PickerDown),
		widgets.Relabel(k.Select, "copy"),
		widgets.Relabel(k.ShareLink, "copy link"),
		k.OpenBrowser,
		widgets.Relabel(k.Back, "close"),
	)
	return widgets.Dialog{
		Title:    "Share",
		Subtitle: m.target.Subject,
		Body:     strings.Join(rendered, "\n"),
		Footer:   footer,
		Width:    m.width(),
	}.View()
}

func shareHeading(name string, width int) string {
	label := lipgloss.NewStyle().Foreground(styles.ColorTextMuted).Render(name + " ")
	rule := lipgloss.NewStyle().Foreground(styles.ColorBorder).Render(strings.Repeat("─", max(width-lipgloss.Width(label), 0)))
	return label + rule
}

func (m ShareModal) optionRow(i, width int) string {
	o := m.target.Options[i]
	base := lipgloss.NewStyle().Foreground(styles.ColorLight)
	cursor := "  "
	if i == m.cursor {
		base = base.Background(styles.ColorHighlight).Foreground(styles.ColorText).Bold(true)
		cursor = shareCursor
	}
	letter := base.Foreground(styles.ColorPrimary).Render(ShareFormatKey(m.keys, o.Kind).Help().Key)
	label := base.Render(fmt.Sprintf("  %-*s ", m.labelWidth, o.Label))
	line := base.Render(cursor) + letter + label
	if detail := preview(o.Text); detail != "" {
		line += base.Foreground(styles.ColorTextMuted).Bold(false).Render(" " + detail)
	}
	return base.Inline(true).Width(width).MaxWidth(width).Render(ansi.Truncate(line, width, "…"))
}

type ClipboardModal struct {
	env      Env
	notice   string
	text     string
	viewport viewport.Model
}

func NewClipboardModal(env Env, text, notice string) ClipboardModal {
	m := ClipboardModal{env: env, notice: notice, text: text, viewport: widgets.NewViewport(env.Keys)}
	m.layout()
	return m
}

func (m ClipboardModal) Init() tea.Cmd { return nil }

func (m ClipboardModal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.env = m.env.resized(msg)
		m.layout()
		return m, nil
	case tea.KeyPressMsg:
		k := m.env.Keys
		if key.Matches(msg, k.Back) || key.Matches(msg, k.Select) {
			return m, closeModal
		}
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m ClipboardModal) width() int {
	return widgets.DialogWidth(styles.ModalWidthPR, m.env.Width)
}

func (m *ClipboardModal) layout() {
	inner := widgets.DialogInnerWidth(m.width())
	intro := lipgloss.NewStyle().Foreground(styles.ColorTextMuted).Width(inner).
		Render("No system clipboard was found, so lazyado asked your terminal to copy it. If it didn't arrive, select the text below and copy it from your terminal.")
	text := lipgloss.NewStyle().Foreground(styles.ColorText).Width(inner).Render(m.text)
	content := intro + "\n\n" + text
	m.viewport.SetWidth(inner)
	m.viewport.SetHeight(min(lipgloss.Height(content), widgets.DialogBodyHeight(m.env.Height, true)))
	m.viewport.SetContent(content)
}

func (m ClipboardModal) View() string {
	k := m.env.Keys
	bindings := []key.Binding{widgets.Combine("close", k.Select, k.Back)}
	if m.viewport.TotalLineCount() > m.viewport.VisibleLineCount() {
		bindings = append([]key.Binding{widgets.Relabel(k.Down, "scroll")}, bindings...)
	}
	return widgets.Dialog{
		Title:    "Copy from here",
		Subtitle: m.notice,
		Body:     m.viewport.View(),
		Footer:   widgets.Hints(widgets.DialogInnerWidth(m.width()), bindings...),
		Width:    m.width(),
		Accent:   styles.ColorWarning,
	}.View()
}
